package config

import (
	"os"
	"path/filepath"
	"testing"
)

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestThePackageStartsWithACopyOfTheInstalledSettings(t *testing.T) {
	from, to := filepath.Join(t.TempDir(), "installed"), filepath.Join(t.TempDir(), "package")
	if err := adopt(from, to); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(to); err == nil {
		t.Fatal("a folder appeared with nothing to copy")
	}
	put(t, filepath.Join(from, "jaywalk.yaml"), "role: server\n")
	put(t, filepath.Join(from, "secret"), "first")
	put(t, filepath.Join(from, "jaywalk.log"), "a long story")
	put(t, filepath.Join(to+".new", "jaywalk.yaml"), "half")
	for _, now := range []string{"first", "second"} {
		put(t, filepath.Join(from, "secret"), now)
		if err := adopt(from, to); err != nil {
			t.Fatal(err)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(to, "secret")); string(b) != "first" {
		t.Errorf("the secret is %q: it is copied once, and then each one goes its own way", b)
	}
	if b, _ := os.ReadFile(filepath.Join(to, "jaywalk.yaml")); string(b) != "role: server\n" {
		t.Errorf("the settings are %q", b)
	}
	if _, err := os.Stat(filepath.Join(to, "jaywalk.log")); err == nil {
		t.Error("the log came too")
	}
	if _, err := os.Stat(to + ".new"); err == nil {
		t.Error("what was left by a copy that stopped is still there")
	}
}

func TestThePackageKeepsItsSettingsOutOfAppData(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	if got, want := folder(true), filepath.Join(home, ".jaywalk"); got != want {
		t.Errorf("got %s, want %s: Windows deletes what a package writes in AppData", got, want)
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		t.Skip(err)
	}
	if got, want := folder(false), filepath.Join(dir, "jaywalk"); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
