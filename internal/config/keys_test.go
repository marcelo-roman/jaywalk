package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestEachMachineHasItsOwnKey(t *testing.T) {
	cfg, err := Load(write(t, "role: server\nsecret_file: secret\nserver:\n  removed: [note, old]\n"))
	if err != nil {
		t.Fatal(err)
	}
	note, err := cfg.Welcome("note")
	if err != nil {
		t.Fatal(err)
	}
	mac, err := cfg.Welcome("mac")
	if err != nil || note == mac || len(note) < 32 {
		t.Fatalf("got %q and %q, %v", note, mac, err)
	}
	if keys, err := cfg.Keys(); err != nil || keys["note"] != note || keys["mac"] != mac {
		t.Errorf("got %v %v", keys, err)
	}
	if got := strings.Join(cfg.Server.Removed, " "); got != "old" {
		t.Errorf("removed is %q", got)
	}
	info, err := os.Stat(cfg.keysPath())
	if err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("%v %v", info, err)
	}
	for range 2 {
		if err := cfg.Forget("note"); err != nil {
			t.Fatal(err)
		}
	}
	if keys, _ := cfg.Keys(); len(keys) != 1 || strings.Join(cfg.Server.Removed, " ") != "old note" {
		t.Errorf("keys %v, removed %v", keys, cfg.Server.Removed)
	}
}

func TestAClientFollowsTheServerThatAddedIt(t *testing.T) {
	path := write(t, "name: note\nrole: server\nsecret_file: secret\n")
	os.Remove(filepath.Join(filepath.Dir(path), "secret"))
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.ClientSecret(); err == nil {
		t.Fatal("there is no key and no secret yet")
	}
	if err := cfg.Follow("desk", "the key of note", "192.168.0.10:24801"); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Save(path); err != nil {
		t.Fatal(err)
	}
	if cfg, err = Load(path); err != nil {
		t.Fatal(err)
	}
	secret, err := cfg.ClientSecret()
	if err != nil || string(secret) != "the key of note" || cfg.IsServer() || cfg.Client.Connect != "auto" || cfg.Client.Server != "desk" || cfg.Client.Last != "192.168.0.10:24801" {
		t.Errorf("got %q %v %+v", secret, err, cfg.Client)
	}
	if err := cfg.Leave(); err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.ClientSecret(); err == nil || cfg.Client.Paired != "" {
		t.Error("the key should be gone")
	}
}
