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
	"github.com/marcelo-roman/jaywalk/internal/platform/fake"
	"github.com/marcelo-roman/jaywalk/internal/server"
	"github.com/marcelo-roman/jaywalk/internal/share"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func write(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "jaywalk.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "secret"), []byte("shared by every machine\n"), 0o600); err != nil {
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
	if opts.Rules.EdgeDelay != 250*time.Millisecond {
		t.Errorf("edge delay is %v", opts.Rules.EdgeDelay)
	}
	if !opts.Rules.SwitchWhileHeld {
		t.Error("switch_while_held should have been carried over")
	}
	if string(opts.Door.Secret) != "shared by every machine" {
		t.Errorf("secret is %q", opts.Door.Secret)
	}
}

func hotkeys(t *testing.T, body string) server.Rules {
	t.Helper()
	r, err := serverRules(load(t, body))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestTheHotkeysHaveDefaults(t *testing.T) {
	r := hotkeys(t, "name: srv\nsecret_file: secret\nserver:\n  screens:\n    srv: {}\n")
	if !slices.Contains(r.HomeHotkey, hid.F12) || !slices.Contains(r.PauseHotkey, hid.F11) || r.LockHotkey != nil {
		t.Errorf("got %+v", r)
	}
	if r = hotkeys(t, serverYAML); !slices.Contains(r.HomeHotkey, hid.F9) {
		t.Errorf("home hotkey is %v, wanted one on F9", r.HomeHotkey)
	}
	if r = hotkeys(t, "secret_file: secret\nserver:\n  home_hotkey: \"off\"\n  pause_hotkey: \"off\"\n"); r.HomeHotkey != nil || r.PauseHotkey != nil {
		t.Errorf("they are off, got %+v", r)
	}
}

func TestABrokenHotkeyIsReported(t *testing.T) {
	cfg := load(t, "name: srv\nsecret_file: secret\nserver:\n  lock_hotkey: ctrl+nonsense\n")
	if _, err := serverRules(cfg); err == nil {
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
	if opts.Rules.EdgeDelay != 5*time.Second {
		t.Errorf("edge delay is %v", opts.Rules.EdgeDelay)
	}
}

func TestUnsetEdgeFlagLeavesTheFileAlone(t *testing.T) {
	cfg := load(t, serverYAML)
	opts, err := serverOptions(cfg, quiet())
	if err != nil {
		t.Fatal(err)
	}
	applyServerFlags(&opts, cfg, parseServerFlags(nil))

	if opts.Rules.EdgeDelay != 250*time.Millisecond {
		t.Errorf("edge delay is %v, the file said 250ms", opts.Rules.EdgeDelay)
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

func TestTheServerThatRunsTakesWhatItCan(t *testing.T) {
	log := quiet()
	cfg := load(t, serverYAML)
	opts, err := serverOptions(cfg, log)
	if err != nil {
		t.Fatal(err)
	}
	l, err := cfg.Layout("srv")
	if err != nil {
		t.Fatal(err)
	}
	live := opts
	live.Listen, live.Capture = "127.0.0.1:0", fake.NewCapture(geom.Rect{W: 1920, H: 1080})
	srv, err := server.New(l, live)
	if err != nil {
		t.Fatal(err)
	}
	go srv.Run(t.Context())
	node := share.NewNode(share.Options{Name: "srv", Server: true, Temp: t.TempDir(), Log: log})
	defer node.Close()
	a := &app{log: log, now: &running{name: "srv", opts: opts, srv: srv, node: node}}

	changed := func(from, to string) *config.Config {
		t.Helper()
		body := strings.Replace(serverYAML, from, to, 1)
		if body == serverYAML {
			t.Fatalf("%q is not in the file", from)
		}
		next := load(t, body)
		next.SecretFile = cfg.SecretFile
		return next
	}
	if !a.adopt(changed("right: cli", "left: cli")) {
		t.Fatal("a new arrangement does not need a restart")
	}
	for end := time.Now().Add(2 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		d, _ := deskOf(srv.Arrangement())
		if r, _ := d.Place("cli"); r.X < 0 {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("the server still has\n%s", srv.Arrangement())
		}
	}
	if !a.adopt(changed("edge_delay: 250ms", "edge_delay: 1ms")) {
		t.Error("a new delay does not need a restart")
	}
	if a.adopt(changed("0.0.0.0:9000", "0.0.0.0:9001")) {
		t.Error("a new port needs a restart")
	}
	if a.adopt(changed("name: srv", "name: srv\nrole: client")) {
		t.Error("a new role needs a restart")
	}
}

func TestAnAnswerDoesNotDropTheConnection(t *testing.T) {
	yes := true
	before := &config.Config{Role: config.RoleClient, Client: config.Client{Connect: "auto", Paired: "desk"}}
	quiet, louder := *before, *before
	quiet.Statistics, quiet.Language, quiet.Updates, quiet.Share.Clipboard = &yes, "es", config.UpdatesOff, &yes
	louder.Client.Connect = "192.168.0.10"
	if !sameWork(before, &quiet) {
		t.Error("the language and the statistics need no new connection")
	}
	if sameWork(before, &louder) || sameWork(nil, before) {
		t.Error("another address needs a new connection")
	}
}

func TestAKeyGivenLaterOpensTheDoor(t *testing.T) {
	log := quiet()
	cfg := load(t, serverYAML)
	opts, err := serverOptions(cfg, log)
	if err != nil {
		t.Fatal(err)
	}
	l, err := cfg.Layout("srv")
	if err != nil {
		t.Fatal(err)
	}
	live := opts
	live.Listen, live.Capture = "127.0.0.1:0", fake.NewCapture(geom.Rect{W: 1920, H: 1080})
	srv, err := server.New(l, live)
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.Listen(); err != nil {
		t.Fatal(err)
	}
	go srv.Serve(t.Context())
	node := share.NewNode(share.Options{Name: "srv", Server: true, Temp: t.TempDir(), Log: log})
	defer node.Close()
	r := &running{name: "srv", opts: opts, srv: srv, node: node}
	r.cfg.Store(cfg)
	a := &app{log: log, now: r}

	greeted := func(key string) error {
		conn, err := wire.Dial(srv.Addr(), []byte(key), time.Second)
		if err != nil {
			return err
		}
		defer conn.Close()
		if err := conn.Write(wire.Hello{Name: "cli", W: 1280, H: 800}); err != nil {
			return err
		}
		_, err = conn.Read()
		return err
	}
	later := *cfg
	key, err := later.Welcome("cli")
	if err != nil {
		t.Fatal(err)
	}
	if greeted(key) == nil {
		t.Fatal("the server that runs has not heard of the key yet")
	}
	if !a.adopt(&later) {
		t.Fatal("a new key needs no restart of the server")
	}
	if err := greeted(key); err != nil {
		t.Errorf("the machine that was just added is turned away: %v", err)
	}
}

func TestAClientStartsAgainWithANewKey(t *testing.T) {
	cfg := load(t, "name: cli\nsecret_file: secret\nrole: client\nclient:\n  connect: auto\n  server: srv\n  paired: srv\n")
	if err := cfg.Follow("srv", config.NewSecret(), "10.0.0.1:24801"); err != nil {
		t.Fatal(err)
	}
	node := share.NewNode(share.Options{Name: "cli", Temp: t.TempDir(), Log: quiet()})
	defer node.Close()
	r := &running{name: "cli", node: node}
	r.secret, _ = cfg.ClientSecret()
	r.cfg.Store(cfg)
	a := &app{log: quiet(), now: r}
	same := *cfg
	if !a.adopt(&same) {
		t.Error("nothing changed, the connection stays")
	}
	if err := same.Follow("srv", config.NewSecret(), "10.0.0.1:24801"); err != nil {
		t.Fatal(err)
	}
	if a.adopt(&same) {
		t.Error("with another key the client has to connect again")
	}
}
