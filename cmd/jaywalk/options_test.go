package main

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/server"
)

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func write(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "jaywalk.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "secret"), []byte("shared\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func load(t *testing.T, body string) *config.Config {
	t.Helper()
	cfg, err := config.Load(write(t, body))
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

const serverYAML = `name: srv
secret_file: secret
server:
  listen: 0.0.0.0:9000
  edge_delay: 250ms
  switch_while_held: true
  home_hotkey: ctrl+alt+f9
  screens:
    srv:
      right: cli
`

func TestServerOptionsComeFromTheFile(t *testing.T) {
	opts, err := serverOptions(load(t, serverYAML), quiet())
	if err != nil {
		t.Fatal(err)
	}
	if opts.Name != "srv" {
		t.Errorf("name is %q", opts.Name)
	}
	if opts.Listen != "0.0.0.0:9000" {
		t.Errorf("listen is %q", opts.Listen)
	}
	if opts.EdgeDelay != 250*time.Millisecond {
		t.Errorf("edge delay is %v", opts.EdgeDelay)
	}
	if !opts.SwitchWhileHeld {
		t.Error("switch_while_held should have been carried over")
	}
	if string(opts.Secret) != "shared" {
		t.Errorf("secret is %q", opts.Secret)
	}
}

func TestHomeHotkeyFallsBackToTheDefault(t *testing.T) {
	withOut := load(t, "name: srv\nsecret_file: secret\nserver:\n  screens:\n    srv: {}\n")
	_, home, err := serverHotkeys(withOut)
	if err != nil {
		t.Fatal(err)
	}
	want, err := config.ParseHotkey(defaultHomeHotkey)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(home, want) {
		t.Errorf("home hotkey is %v, wanted the default %v", home, want)
	}
}

func TestAnExplicitHomeHotkeyWins(t *testing.T) {
	_, home, err := serverHotkeys(load(t, serverYAML))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(home, hid.F9) {
		t.Errorf("home hotkey is %v, wanted one on F9", home)
	}
}

func TestABrokenHotkeyIsReported(t *testing.T) {
	cfg := load(t, "name: srv\nsecret_file: secret\nserver:\n  lock_hotkey: ctrl+nonsense\n")
	if _, _, err := serverHotkeys(cfg); err == nil {
		t.Fatal("a hotkey nobody can press should be an error")
	}
}

func TestServerFlagsOverrideTheFile(t *testing.T) {
	cfg := load(t, serverYAML)
	opts, err := serverOptions(cfg, quiet())
	if err != nil {
		t.Fatal(err)
	}
	applyServerFlags(&opts, cfg, serverFlags{listen: "127.0.0.1:1", edge: 5 * time.Second})

	if opts.Listen != "127.0.0.1:1" {
		t.Errorf("listen is %q", opts.Listen)
	}
	if opts.EdgeDelay != 5*time.Second {
		t.Errorf("edge delay is %v", opts.EdgeDelay)
	}
}

func TestUnsetEdgeFlagLeavesTheFileAlone(t *testing.T) {
	cfg := load(t, serverYAML)
	opts, err := serverOptions(cfg, quiet())
	if err != nil {
		t.Fatal(err)
	}
	applyServerFlags(&opts, cfg, parseServerFlags(nil))

	if opts.EdgeDelay != 250*time.Millisecond {
		t.Errorf("edge delay is %v, the file said 250ms", opts.EdgeDelay)
	}
}

func TestALayoutOfOneMachineIsRefused(t *testing.T) {
	cfg := load(t, "name: srv\nsecret_file: secret\nserver:\n  screens:\n    srv: {}\n")
	if _, err := serverLayout(cfg, "srv"); err == nil {
		t.Fatal("a layout with nobody to cross to should be refused")
	}
}

func TestALayoutWithANeighbourIsAccepted(t *testing.T) {
	l, err := serverLayout(load(t, serverYAML), "srv")
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Names()) != 2 {
		t.Errorf("wanted two screens, got %v", l.Names())
	}
}

const clientYAML = `name: cli
secret_file: secret
client:
  connect: 10.0.0.1
  server: srv
  reconnect: 5s
  swap_keys:
    meta: ctrl
`

func TestClientOptionsComeFromTheFile(t *testing.T) {
	opts, err := clientOptions(load(t, clientYAML), quiet())
	if err != nil {
		t.Fatal(err)
	}
	if opts.Connect != "10.0.0.1:24801" {
		t.Errorf("connect is %q, the port should have been filled in", opts.Connect)
	}
	if opts.Server != "srv" {
		t.Errorf("server is %q", opts.Server)
	}
	if opts.Reconnect != 5*time.Second {
		t.Errorf("reconnect is %v", opts.Reconnect)
	}
	if opts.Swaps[hid.LeftMeta] != hid.LeftCtrl {
		t.Errorf("meta should map to ctrl, swaps are %v", opts.Swaps)
	}
}

func TestReconnectFallsBackToTheDefault(t *testing.T) {
	opts, err := clientOptions(load(t, "name: cli\nsecret_file: secret\nclient:\n  connect: auto\n"), quiet())
	if err != nil {
		t.Fatal(err)
	}
	if opts.Reconnect != defaultReconnect {
		t.Errorf("reconnect is %v, wanted the default %v", opts.Reconnect, defaultReconnect)
	}
}

func TestAutoSurvivesIntoTheOptions(t *testing.T) {
	opts, err := clientOptions(load(t, "name: cli\nsecret_file: secret\nclient:\n  connect: auto\n"), quiet())
	if err != nil {
		t.Fatal(err)
	}
	if opts.Connect != "auto" {
		t.Errorf("connect is %q, auto must reach the client untouched", opts.Connect)
	}
}

func TestClientFlagsOverrideTheFile(t *testing.T) {
	opts, err := clientOptions(load(t, clientYAML), quiet())
	if err != nil {
		t.Fatal(err)
	}
	applyClientFlags(&opts, clientFlags{connect: "192.168.0.9", from: "other"})

	if opts.Connect != "192.168.0.9:24801" {
		t.Errorf("connect is %q", opts.Connect)
	}
	if opts.Server != "other" {
		t.Errorf("server is %q", opts.Server)
	}
}

func TestEmptyClientFlagsChangeNothing(t *testing.T) {
	opts, err := clientOptions(load(t, clientYAML), quiet())
	if err != nil {
		t.Fatal(err)
	}
	applyClientFlags(&opts, parseClientFlags(nil))

	if opts.Connect != "10.0.0.1:24801" || opts.Server != "srv" {
		t.Errorf("the file should still stand, got %q and %q", opts.Connect, opts.Server)
	}
}

func TestAMissingSecretStopsTheOptions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "jaywalk.yaml")
	if err := os.WriteFile(path, []byte("name: cli\nsecret_file: secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := clientOptions(cfg, quiet()); err == nil {
		t.Fatal("without a secret there is nothing to connect with")
	}
}

func TestOnlyANewArrangementReachesTheRunningServer(t *testing.T) {
	path := write(t, serverYAML)
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	log := quiet()
	opts, err := serverOptions(cfg, log)
	if err != nil {
		t.Fatal(err)
	}
	a := &app{path: path, log: log, srv: &server.Server{}, running: opts}

	change := func(from, to string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(strings.Replace(serverYAML, from, to, 1)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	change("right: cli", "left: cli")
	if _, l := a.rearranged(); l == nil {
		t.Error("a new arrangement should not restart the server")
	} else if to, _ := l.Neighbor("srv", geom.Left); to != "cli" {
		t.Errorf("the left of the server is %q", to)
	}
	change("listen: 0.0.0.0:9000", "listen: 0.0.0.0:9001")
	if srv, _ := a.rearranged(); srv != nil {
		t.Error("a new port needs a restart")
	}
	change("server:\n  listen: 0.0.0.0:9000", "client:\n  connect: other:9000\nserver:\n  edge_delay: 1ms")
	if srv, _ := a.rearranged(); srv != nil {
		t.Error("a new role needs a restart")
	}
}
