package config

import (
	"os"
	"path/filepath"
	"testing"

	"flit/internal/geom"
	"flit/internal/hid"
)

const sample = `
name: mba
secret_file: ~/.config/flit/secret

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
	path := filepath.Join(t.TempDir(), "flit.yaml")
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

func TestLayoutIsMirroredAndChecked(t *testing.T) {
	cfg, err := Load(write(t, sample))
	if err != nil {
		t.Fatal(err)
	}
	l, err := cfg.Layout("mba")
	if err != nil {
		t.Fatal(err)
	}
	if to, _ := l.Neighbor("dell", geom.Left); to != "mba" {
		t.Errorf("the way back from dell is %q", to)
	}
	if to, _ := l.Neighbor("studio", geom.Up); to != "dell" {
		t.Errorf("the way back from studio is %q", to)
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
	t.Setenv("FLIT_SECRET", "  from-the-environment  ")
	cfg := &Config{Secret: "from-the-file"}
	got, err := cfg.ResolveSecret()
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "from-the-environment" {
		t.Errorf("secret = %q", got)
	}
}

func TestMissingSecretSaysWhatToDo(t *testing.T) {
	t.Setenv("FLIT_SECRET", "")
	falta := filepath.Join(t.TempDir(), "nope")
	cfg := &Config{SecretFile: falta}
	_, err := cfg.ResolveSecret()
	if err == nil {
		t.Fatal("want an error")
	}
	// O erro tem que dizer onde o segredo foi procurado: e a unica coisa que
	// resolve o problema de quem esta lendo.
	if got := err.Error(); !contains(got, falta) {
		t.Errorf("o erro devia nomear %q, veio %q", falta, got)
	}
}

func TestSegredoAoLadoDaConfiguracao(t *testing.T) {
	t.Setenv("FLIT_SECRET", "")
	pasta := t.TempDir()
	if err := os.WriteFile(filepath.Join(pasta, "secret"), []byte("do-lado\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(pasta, "flit.yaml")
	if err := os.WriteFile(path, []byte("secret_file: secret\n\nclient:\n  connect: auto\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	// Um nome sem caminho se resolve contra a pasta de onde veio a
	// configuracao, para uma pasta inteira poder ser copiada ou aberta pela
	// rede sem reescrever nada.
	got, err := cfg.ResolveSecret()
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "do-lado" {
		t.Errorf("segredo = %q", got)
	}
	// O log leva o nome da maquina: a mesma pasta pode ser aberta por varias.
	if quero := filepath.Join(pasta, "flit-"+cfg.ScreenName()+".log"); cfg.LogPath() != quero {
		t.Errorf("log em %q, esperava %q", cfg.LogPath(), quero)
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
