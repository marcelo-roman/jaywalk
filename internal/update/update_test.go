package update

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/marcelo-roman/jaywalk/internal/config"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		offered, running string
		want             bool
	}{
		{"v1.0.1", "v1.0.0", true}, {"v1.10.0", "v1.9.9", true}, {"v2.0.0", "1.9.9", true},
		{"v1.0.0", "v1.0.0", false}, {"v1.0.0", "v1.0.1", false},
		{"v1.0.0", "v1.0.0-rc.1", true}, {"v1.0.0-rc.1", "v1.0.0", false},
		{"v1.0.1", "dev", false}, {"latest", "v1.0.0", false}, {"v1.0", "v0.1.0", false},
	} {
		if got := newer(c.offered, c.running); got != c.want {
			t.Errorf("newer(%q, %q) = %v", c.offered, c.running, got)
		}
	}
}

func site(t *testing.T, tag string, body []byte, sum string) {
	t.Helper()
	name := (&release{Tag: tag}).installer()
	var s *httptest.Server
	s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			if tag == "" {
				http.NotFound(w, r)
				return
			}
			fmt.Fprintf(w, `{"tag_name":%q,"html_url":"page","assets":[{"name":%q,"browser_download_url":"%s/setup"},{"name":"SHA256SUMS.txt","browser_download_url":"%s/sums"}]}`, tag, name, s.URL, s.URL)
		case "/setup":
			w.Write(body)
		case "/sums":
			fmt.Fprintf(w, "%s  another.zip\n%s  %s\n", strings.Repeat("0", 64), sum, name)
		}
	}))
	t.Cleanup(s.Close)
	before := source
	source = s.URL + "/latest"
	t.Cleanup(func() { source = before })
}

func updater(t *testing.T, mode string) *Updater {
	t.Helper()
	return New(Options{Version: "v1.0.0", Folder: t.TempDir(), Mode: mode, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
}

func hash(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestANewVersionIsDownloadedAndChecked(t *testing.T) {
	body := []byte(strings.Repeat("installer", 9999))
	site(t, "v1.1.0", body, hash(body))
	u := updater(t, config.UpdatesAuto)
	u.look(t.Context())
	s := u.State()
	if s.Phase != Ready || s.Version != "1.1.0" {
		t.Fatalf("got %+v", s)
	}
	if got, err := os.ReadFile(u.file); err != nil || hash(got) != hash(body) {
		t.Errorf("the file is another one, err %v", err)
	}
	u.look(t.Context())
	if u.State().Phase != Ready {
		t.Errorf("looking again forgot the download: %+v", u.State())
	}
	u.clean()
	if left, _ := filepath.Glob(filepath.Join(u.opts.Folder, "download-*")); len(left) != 0 {
		t.Errorf("left %v", left)
	}
}

func TestAnInstallerThatIsNotThePublishedOneIsThrownAway(t *testing.T) {
	site(t, "v1.1.0", []byte("something else"), hash([]byte("installer")))
	u := updater(t, config.UpdatesAuto)
	u.look(t.Context())
	if s := u.State(); s.Phase != Failed || !strings.Contains(s.Err, "SHA-256") {
		t.Fatalf("got %+v", s)
	}
	if left, _ := filepath.Glob(filepath.Join(u.opts.Folder, "download-*")); len(left) != 0 || u.file != "" {
		t.Errorf("left %v, file %q", left, u.file)
	}
}

func TestNotifyOnlyTells(t *testing.T) {
	site(t, "v1.1.0", nil, hash(nil))
	u := updater(t, config.UpdatesNotify)
	u.look(t.Context())
	if s := u.State(); s.Phase != Found || s.Version != "1.1.0" || u.file != "" {
		t.Errorf("got %+v", s)
	}
}

func TestAVersionThatAlreadyFailedWaitsForThePerson(t *testing.T) {
	site(t, "v1.1.0", nil, hash(nil))
	u := updater(t, config.UpdatesAuto)
	u.note("1.1.0")
	u.look(t.Context())
	if s := u.State(); s.Phase != Found {
		t.Errorf("got %+v", s)
	}
}

func TestNothingNewAndNothingPublished(t *testing.T) {
	site(t, "v1.0.0", nil, "")
	u := updater(t, config.UpdatesAuto)
	if u.look(t.Context()); u.State().Phase != Newest {
		t.Errorf("got %+v", u.State())
	}
	site(t, "", nil, "")
	if u.look(t.Context()); u.State().Phase != Unpublished {
		t.Errorf("got %+v", u.State())
	}
}

func TestTheInstallerIsRun(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("scripts/test-installer.ps1 does it with the real one")
	}
	out := filepath.Join(t.TempDir(), "args")
	body := []byte("#!/bin/sh\necho \"$@\" > " + out + "\n")
	site(t, "v1.1.0", body, hash(body))
	u := updater(t, config.UpdatesAuto)
	u.opts.Args = func() []string { return []string{"/MERGETASKS=!firewall"} }
	u.look(t.Context())
	os.Chmod(u.file, 0o700)
	u.fetchAndRun(t.Context())
	if u.State().Phase != Installing || u.tried() != "1.1.0" {
		t.Errorf("got %+v, tried %q", u.State(), u.tried())
	}
}

func TestTheNewVersionIsToldOnce(t *testing.T) {
	folder := t.TempDir()
	old := New(Options{Version: "v1.0.0", Folder: folder, Mode: config.UpdatesAuto})
	if old.JustInstalled() {
		t.Error("nothing was installed")
	}
	os.WriteFile(filepath.Join(folder, "tried"), []byte("1.1.0"), 0o600)
	if old.JustInstalled() || old.tried() != "1.1.0" {
		t.Error("the installation failed, and must not be tried again")
	}
	fresh := New(Options{Version: "v1.1.0", Folder: folder, Mode: config.UpdatesAuto})
	if !fresh.JustInstalled() || fresh.JustInstalled() {
		t.Error("the new version is told once")
	}
}
