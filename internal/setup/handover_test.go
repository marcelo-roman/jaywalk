package setup

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/geom"
)

func load(t *testing.T, path string) (*config.Config, config.Keys) {
	t.Helper()
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	keys, err := cfg.Keys()
	if err != nil {
		t.Fatal(err)
	}
	return cfg, keys
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func added(t *testing.T, server, machine string) (path, key string) {
	t.Helper()
	path = file(t, "name: "+machine+"\nsecret_file: secret\n")
	name := state(t, server).Name
	must(t, Change(server, func(c *config.Config) (err error) {
		key, err = c.Welcome(machine)
		return err
	}))
	must(t, Change(path, func(c *config.Config) error { return c.Follow(name, key, "10.0.0.1:24801") }))
	return path, key
}

const sharedSecret = "shared by every machine"

const threeMachines = `name: mesa
role: server
secret_file: secret
server:
  home_hotkey: ctrl+f1
  removed: [velha]
  machines:
    note: {label: Notebook da sala}
  desk:
    mesa: {x: 0, y: 0, w: 4480, h: 1440}
    note: {x: 4480, y: 0, w: 1920, h: 1080}
    note-2: {x: 4480, y: 1080, w: 1920, h: 1080}
    sala: {x: -1920, y: 0, w: 1920, h: 1080}
`

func TestTheMouseAndKeyboardGoToAnotherMachine(t *testing.T) {
	mesa := file(t, threeMachines)
	note, noteKey := added(t, mesa, "note")
	sala, salaKey := added(t, mesa, "sala")

	monitors := []geom.Rect{{W: 2560, H: 1440}, {X: -1920, Y: 360, W: 1920, H: 1080}}
	plan, err := HandOver(mesa, "note", monitors)
	must(t, err)
	listen, err := Lead(note, "mesa", plan)
	must(t, err)
	if listen != "0.0.0.0:24801" {
		t.Errorf("it listens at %s", listen)
	}
	must(t, Moved(sala, "note", "10.0.0.2:24801"))
	must(t, Yield(mesa, "note", "10.0.0.2:24801"))

	cfg, keys := load(t, note)
	if !cfg.IsServer() || cfg.Client.Paired != "" || cfg.Server.HomeHotkey != "ctrl+f1" || cfg.Server.Machines["note"].Label != "Notebook da sala" || !slices.Equal(cfg.Server.Removed, []string{"velha"}) {
		t.Errorf("the notebook has %+v", cfg)
	}
	if want := (config.Keys{"mesa": noteKey, "sala": salaKey}); !reflect.DeepEqual(keys, want) {
		t.Error("the notebook does not have the keys of the others")
	}
	d := state(t, note).Desk
	if names := d.Names(); !slices.Equal(names, []string{"mesa", "mesa-2", "note", "sala"}) {
		t.Errorf("on the desk: %v", names)
	}
	if r, _ := d.Place("note"); r.W != 1920 || r.H != 2160 {
		t.Errorf("the notebook is %v", r)
	}
	if next, _, ok := d.Next("note", geom.Left, geom.Point{X: 4480, Y: 500}, func(string) bool { return true }); !ok || next != "mesa" {
		t.Errorf("at the left of the notebook is %q", next)
	}

	for path, key := range map[string]string{mesa: noteKey, sala: salaKey} {
		cfg, _ := load(t, path)
		secret, err := cfg.ClientSecret()
		if err != nil || string(secret) != key || cfg.IsServer() || cfg.Client.Server != "note" || cfg.Client.Paired != "note" || cfg.Client.Last != "10.0.0.2:24801" {
			t.Errorf("%s follows %+v, %v", cfg.Name, cfg.Client, err)
		}
	}
}

func TestTheMouseAndKeyboardComeBack(t *testing.T) {
	mesa := file(t, threeMachines)
	note, _ := added(t, mesa, "note")
	sala, _ := added(t, mesa, "sala")
	pass := func(from, to, other, giver, taker string) {
		t.Helper()
		plan, err := HandOver(from, taker, nil)
		must(t, err)
		_, err = Lead(to, giver, plan)
		must(t, err)
		must(t, Moved(other, taker, "10.0.0.9:24801"))
		must(t, Yield(from, taker, "10.0.0.9:24801"))
	}
	pass(mesa, note, sala, "mesa", "note")
	pass(note, sala, mesa, "note", "sala")
	pass(sala, mesa, note, "sala", "mesa")

	_, keys := load(t, mesa)
	if len(keys) != 2 || keys["note"] == keys["sala"] {
		t.Errorf("%d keys came back", len(keys))
	}
	for _, path := range []string{note, sala} {
		cfg, _ := load(t, path)
		if secret, err := cfg.ClientSecret(); err != nil || string(secret) != keys[cfg.Name] || cfg.Client.Paired != "mesa" {
			t.Errorf("%s cannot get in: %v", cfg.Name, err)
		}
	}
	if d := state(t, mesa).Desk; !slices.Equal(d.Names(), []string{"mesa", "note", "sala"}) {
		t.Errorf("on the desk: %v", d.Names())
	}
}

func TestMachinesWithTheSharedSecretFollowToo(t *testing.T) {
	mesa := file(t, threeMachines)
	must(t, Change(mesa, func(c *config.Config) error { return c.SaveSecret(sharedSecret) }))
	note, noteKey := added(t, mesa, "note")
	sala := file(t, "name: sala\nrole: client\nsecret_file: secret\nclient:\n  server: mesa\n  connect: 10.0.0.1\n")
	must(t, Change(sala, func(c *config.Config) error { return c.SaveSecret(sharedSecret) }))

	plan, err := HandOver(mesa, "note", nil)
	must(t, err)
	_, err = Lead(note, "mesa", plan)
	must(t, err)
	must(t, Moved(sala, "note", "10.0.0.2:24801"))

	cfg, keys := load(t, note)
	if secret, err := cfg.ResolveSecret(); err != nil || string(secret) != sharedSecret || !reflect.DeepEqual(keys, config.Keys{"mesa": noteKey}) {
		t.Errorf("the notebook cannot let sala in: %v", err)
	}
	cfg, _ = load(t, sala)
	if secret, _ := cfg.ClientSecret(); string(secret) != sharedSecret || cfg.Client.Server != "note" || cfg.Client.Connect != "auto" || cfg.Client.Last != "10.0.0.2:24801" {
		t.Errorf("sala follows %+v", cfg.Client)
	}

	plan, err = HandOver(mesa, "sala", nil)
	must(t, err)
	_, err = Lead(sala, "mesa", plan)
	must(t, err)
	must(t, Yield(mesa, "sala", "10.0.0.3:24801"))
	cfg, _ = load(t, mesa)
	if secret, err := cfg.ClientSecret(); err != nil || string(secret) != sharedSecret || cfg.IsServer() || cfg.Client.Server != "sala" || cfg.Client.Paired != "" {
		t.Errorf("mesa follows %+v, %v", cfg.Client, err)
	}
}

func TestOnlyAMachineOfTheDeskCanTakeOver(t *testing.T) {
	mesa := file(t, threeMachines)
	for _, name := range []string{"nobody", "mesa"} {
		if _, err := HandOver(mesa, name, nil); err == nil {
			t.Errorf("%s took over", name)
		}
	}
	other := filepath.Join(t.TempDir(), "jaywalk.yaml")
	for _, plan := range []string{"", "server: [", "server: {}"} {
		if _, err := Lead(other, "mesa", []byte(plan)); err == nil {
			t.Errorf("%q is not a plan", plan)
		}
	}
	if state(t, other).Server {
		t.Error("it became a server with nothing")
	}
}

func TestTheSettingsOfAMachineAreKeptAndCleared(t *testing.T) {
	path := file(t, threeMachines)
	must(t, Adjust(path, "sala", func(m *config.Machine) { m.Pointer, m.Swap = 1.5, config.SwapAltWin }))
	if m := state(t, path).Machines["sala"]; m.Pointer != 1.5 || m.Swap != config.SwapAltWin {
		t.Errorf("got %+v", m)
	}
	must(t, Adjust(path, "sala", func(m *config.Machine) { *m = config.Machine{} }))
	if _, there := state(t, path).Machines["sala"]; there {
		t.Error("nothing is left to keep")
	}
	must(t, Remove(path, "note"))
	if _, there := state(t, path).Machines["note"]; there {
		t.Error("a deleted machine keeps its name")
	}
}

func TestAScreenThatIsOffStaysOff(t *testing.T) {
	path := file(t, threeMachines)
	d := state(t, path).Desk
	d.Part("sala", true)
	must(t, Draw(path, d))
	if got := state(t, path).Desk; !got.Apart("sala") || got.Apart("note") || !got.Same(d) {
		t.Error("the file forgot which screen is off")
	}
	tiles := OfText("ox 0 0 100 100 note\no 100 0 100 100 note-2\nos -100 0 100 100 mesa\nn Sala de estar\tnote\n")
	if !tiles[0].Apart || tiles[1].Apart || tiles[0].Label != "Sala de estar" || tiles[1].Label != "Sala de estar 2" || tiles[2].Label != "mesa" {
		t.Errorf("got %+v", tiles)
	}
}

func TestAPlanThatMakesNoSenseChangesNothing(t *testing.T) {
	long := "0123456789012345678901234567890123456789"
	desk := "server:\n  desk:\n    mesa: {x: 0, y: 0, w: 1920, h: 1080}\n    note: {x: 1920, y: 0, w: 1920, h: 1080}\n"
	for what, plan := range map[string]string{
		"a key that is empty":             desk + "keys: {sala: \"\"}\n",
		"a key that is short":             desk + "keys: {sala: abc}\n",
		"a name that cannot be shown":     desk + "keys: {\"sa\\nla\": " + long + "}\n",
		"a secret that is short":          desk + "secret: abc\n",
		"a hotkey that is not one":        desk + "  home_hotkey: ctrl+nothing\n",
		"a machine with a bad hotkey":     desk + "  machines:\n    sala: {hotkey: ctrl+nothing}\n",
		"a machine with a bad swap":       desk + "  machines:\n    sala: {swap: everything}\n",
		"an address that is a command":    desk + "  machines:\n    sala: {address: \"-o ProxyCommand=calc\"}\n",
		"a last address with spaces":      desk + "  machines:\n    sala: {last_address: \"10.0.0.1 & calc\"}\n",
		"a hardware address that is not":  desk + "  machines:\n    sala: {hardware_address: calc.exe}\n",
		"a label with a line break":       desk + "  machines:\n    sala: {label: \"a\\nb\"}\n",
		"a screen with no size":           "server:\n  desk:\n    mesa: {x: 0, y: 0, w: 1920, h: 1080}\n    note: {x: 1920, y: 0}\n",
		"a desk without this machine":     "server:\n  desk:\n    mesa: {x: 0, y: 0, w: 1920, h: 1080}\n    sala: {x: 1920, y: 0, w: 1920, h: 1080}\n",
		"screens that are linked by hand": desk + "  screens:\n    mesa: {right: note}\n",
	} {
		mesa := file(t, threeMachines)
		note, key := added(t, mesa, "note")
		before, _ := os.ReadFile(note)
		if _, err := Lead(note, "mesa", []byte(plan)); err == nil {
			t.Errorf("%s was accepted", what)
		}
		cfg, keys := load(t, note)
		after, _ := os.ReadFile(note)
		if cfg.IsServer() || keys["mesa"] != key || len(keys) != 1 || string(before) != string(after) {
			t.Errorf("%s changed the machine: %+v", what, cfg)
		}
	}
	mesa := file(t, threeMachines)
	note, _ := added(t, mesa, "note")
	if _, err := Lead(note, "me\nsa", []byte(desk)); err == nil {
		t.Error("a server with a name that cannot be shown was obeyed")
	}
	if _, err := Lead(note, "mesa", []byte(desk+"keys: {sala: "+long+"}\n  ")); err != nil {
		t.Errorf("a plan that makes sense was refused: %v", err)
	}
}
