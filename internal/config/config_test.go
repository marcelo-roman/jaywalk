package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
)

const sample = `
name: mba
secret_file: ~/.config/jaywalk/secret

server:
  listen: 0.0.0.0:24801
  edge_delay: 150ms
  switch_while_held: true
  lock_hotkey: ctrl+shift+f11
  screens:
    mba:
      right: dell
    dell:
      down: studio

client:
  connect: 192.168.0.10
  reconnect: 5s
  swap_keys:
    meta: ctrl
    ctrl: meta
`

func write(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "jaywalk.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoad(t *testing.T) {
	cfg, err := Load(write(t, sample))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ScreenName() != "mba" {
		t.Errorf("name = %q", cfg.ScreenName())
	}
	if got := cfg.Server.EdgeDelay.Or(0); got.Milliseconds() != 150 {
		t.Errorf("edge_delay = %v", got)
	}
	if !cfg.Server.SwitchWhileHeld {
		t.Error("switch_while_held did not stick")
	}
	if cfg.Client.Connect != "192.168.0.10" {
		t.Errorf("connect = %q", cfg.Client.Connect)
	}
}

func TestLoadRejectsAMisspelledField(t *testing.T) {
	if _, err := Load(write(t, "nmae: mba\n")); err == nil {
		t.Fatal("a typo in a field name should not be ignored")
	}
}

func TestLinksWrittenByHandBecomeTheDesk(t *testing.T) {
	cfg, err := Load(write(t, sample))
	if err != nil {
		t.Fatal(err)
	}
	l, err := cfg.Layout("mba")
	if err != nil {
		t.Fatal(err)
	}
	all := func(string) bool { return true }
	from, _ := l.Place("dell")
	if to, _, _ := l.Next("dell", geom.Left, from.Center(), all); to != "mba" {
		t.Errorf("the way back from dell is %q", to)
	}
	from, _ = l.Place("studio")
	if to, _, _ := l.Next("studio", geom.Up, from.Center(), all); to != "dell" {
		t.Errorf("the way back from studio is %q", to)
	}
}

func TestTheDeskIsKept(t *testing.T) {
	path := write(t, "server:\n  screens:\n    mba:\n      right: dell\n")
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	before, err := cfg.Layout("mba")
	if err != nil {
		t.Fatal(err)
	}
	before.Move("dell", geom.Rect{X: -1280, Y: 400, W: 1280, H: 800}, "mba")
	cfg.Draw(before)
	if err := cfg.Save(path); err != nil {
		t.Fatal(err)
	}
	if cfg, err = Load(path); err != nil {
		t.Fatal(err)
	}
	after, err := cfg.Layout("mba")
	if err != nil {
		t.Fatal(err)
	}
	if !after.Same(before) {
		t.Errorf("saved %v, got %v", before.Places(), after.Places())
	}
	if !cfg.IsServer() || len(cfg.Server.Screens) != 0 {
		t.Error("the desk should take the place of the links")
	}
}

func TestTheRoleBeatsWhatIsWritten(t *testing.T) {
	cfg, err := Load(write(t, "role: client\nserver:\n  listen: 0.0.0.0:24801\n"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.IsServer() {
		t.Error("it is a client that used to be a server")
	}
	cfg.Role = "boss"
	if _, err := cfg.Layout("mba"); err == nil {
		t.Error("want an error for a role that does not exist")
	}
}

func TestLayoutRejectsANonsenseSide(t *testing.T) {
	cfg, err := Load(write(t, "server:\n  screens:\n    mba:\n      sideways: dell\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.Layout("mba"); err == nil {
		t.Fatal("want an error for a side that is not a side")
	}
}

func TestSwapsCoverBothSidesOfTheKeyboard(t *testing.T) {
	cfg, err := Load(write(t, sample))
	if err != nil {
		t.Fatal(err)
	}
	swaps, err := cfg.Client.Swaps()
	if err != nil {
		t.Fatal(err)
	}
	for from, want := range map[hid.Usage]hid.Usage{
		hid.LeftMeta:  hid.LeftCtrl,
		hid.RightMeta: hid.RightCtrl,
		hid.LeftCtrl:  hid.LeftMeta,
		hid.RightCtrl: hid.RightMeta,
	} {
		if got := swaps[from]; got != want {
			t.Errorf("swap of %#x = %#x, want %#x", from, got, want)
		}
	}
}

func TestParseHotkey(t *testing.T) {
	h, err := ParseHotkey("ctrl+shift+f11")
	if err != nil {
		t.Fatal(err)
	}
	want := Hotkey{hid.LeftCtrl, hid.LeftShift, hid.F11}
	if len(h) != len(want) {
		t.Fatalf("got %v", h)
	}
	for i := range want {
		if h[i] != want[i] {
			t.Fatalf("got %v, want %v", h, want)
		}
	}
	if _, err := ParseHotkey("ctrl+banana"); err == nil {
		t.Error("want an error for a key that does not exist")
	}
	if h, err := ParseHotkey(""); err != nil || h != nil {
		t.Error("an empty hotkey is simply off")
	}
}

func TestSecretComesFromTheEnvironmentFirst(t *testing.T) {
	t.Setenv("JAYWALK_SECRET", "  from-the-environment  ")
	cfg := &Config{Secret: "from-the-file"}
	got, err := cfg.ResolveSecret()
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "from-the-environment" {
		t.Errorf("secret = %q", got)
	}
}

func TestAShortSecretIsRefused(t *testing.T) {
	t.Setenv("JAYWALK_SECRET", "")
	pasta := t.TempDir()
	path := filepath.Join(pasta, "jaywalk.yaml")
	if err := os.WriteFile(path, []byte("secret_file: secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.SaveSecret("1234"); !errors.Is(err, ErrWeakSecret) {
		t.Errorf("a secret of four characters was saved: %v", err)
	}
	for _, short := range []string{"password", "               fifteen chars.               "} {
		if err := os.WriteFile(filepath.Join(pasta, "secret"), []byte(short+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if got, err := cfg.ResolveSecret(); !errors.Is(err, ErrWeakSecret) {
			t.Errorf("%q was taken as %q: %v", short, got, err)
		}
	}
	t.Setenv("JAYWALK_SECRET", "short")
	if _, err := cfg.ResolveSecret(); !errors.Is(err, ErrWeakSecret) {
		t.Errorf("a short secret came in by the environment: %v", err)
	}
	if err := cfg.SaveSecret(NewSecret()); err != nil {
		t.Errorf("a secret made here was refused: %v", err)
	}
}

func TestMissingSecretSaysWhatToDo(t *testing.T) {
	t.Setenv("JAYWALK_SECRET", "")
	missing := filepath.Join(t.TempDir(), "nope")
	cfg := &Config{SecretFile: missing}
	_, err := cfg.ResolveSecret()
	if err == nil {
		t.Fatal("want an error")
	}

	if got := err.Error(); !contains(got, missing) {
		t.Errorf("the error should name %q, got %q", missing, got)
	}
}

func TestSecretBesideTheConfig(t *testing.T) {
	t.Setenv("JAYWALK_SECRET", "")
	pasta := t.TempDir()
	if err := os.WriteFile(filepath.Join(pasta, "secret"), []byte("beside the config\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(pasta, "jaywalk.yaml")
	if err := os.WriteFile(path, []byte("secret_file: secret\n\nclient:\n  connect: auto\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	got, err := cfg.ResolveSecret()
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "beside the config" {
		t.Errorf("secret = %q", got)
	}

	if want := filepath.Join(pasta, "jaywalk-"+cfg.ScreenName()+".log"); cfg.LogPath() != want {
		t.Errorf("log at %q, wanted %q", cfg.LogPath(), want)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestAFileInTheFolderOfTheMomentIsNotRead(t *testing.T) {
	here := t.TempDir()
	t.Chdir(here)
	if err := os.WriteFile(filepath.Join(here, "jaywalk.yaml"), []byte("role: client\nclient:\n  connect: 203.0.113.9\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, p := range searchPaths() {
		if !filepath.IsAbs(p) {
			t.Errorf("%q depends on where the program was started", p)
		}
	}
	if found, _ := filepath.Abs(Find()); filepath.Dir(found) == here {
		t.Errorf("the file left in %s was chosen", here)
	}
}

func TestAFileInUseForAMomentIsStillReplaced(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jaywalk.yaml")
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	reader, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(150*time.Millisecond, func() { reader.Close() })
	if err := replace(path, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if body, _ := os.ReadFile(path); string(body) != "new" {
		t.Errorf("the file has %q", body)
	}
}
