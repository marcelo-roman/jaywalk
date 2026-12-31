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

const threeMachines = `name: media
role: server
secret_file: secret
server:
  home_hotkey: ctrl+f1
  removed: [velha]
  machines:
    note: {label: Notebook of the study}
  desk:
    media: {x: 0, y: 0, w: 4480, h: 1440}
    note: {x: 4480, y: 0, w: 1920, h: 1080}
    note-2: {x: 4480, y: 1080, w: 1920, h: 1080}
    study: {x: -1920, y: 0, w: 1920, h: 1080}
`

func TestTheMouseAndKeyboardGoToAnotherMachine(t *testing.T) {
	media := file(t, threeMachines)
	note, noteKey := added(t, media, "note")
	study, studyKey := added(t, media, "study")

	monitors := []geom.Rect{{W: 2560, H: 1440}, {X: -1920, Y: 360, W: 1920, H: 1080}}
	plan, err := HandOver(media, "note", monitors)
	must(t, err)
	listen, err := Lead(note, "media", plan)
	must(t, err)
	if listen != "0.0.0.0:24801" {
		t.Errorf("it listens at %s", listen)
	}
	must(t, Moved(study, "note", "10.0.0.2:24801"))
	must(t, Yield(media, "note", "10.0.0.2:24801"))

	cfg, keys := load(t, note)
	if !cfg.IsServer() || cfg.Client.Paired != "" || cfg.Server.HomeHotkey != "ctrl+f1" || cfg.Server.Machines["note"].Label != "Notebook of the study" || !slices.Equal(cfg.Server.Removed, []string{"velha"}) {
		t.Errorf("the notebook has %+v", cfg)
	}
	if want := (config.Keys{"media": noteKey, "study": studyKey}); !reflect.DeepEqual(keys, want) {
		t.Error("the notebook does not have the keys of the others")
	}
	d := state(t, note).Desk
	if names := d.Names(); !slices.Equal(names, []string{"media", "media-2", "note", "study"}) {
		t.Errorf("on the desk: %v", names)
	}
	if r, _ := d.Place("note"); r.W != 1920 || r.H != 2160 {
		t.Errorf("the notebook is %v", r)
	}
	if next, _, ok := d.Next("note", geom.Left, geom.Point{X: 4480, Y: 500}, func(string) bool { return true }); !ok || next != "media" {
		t.Errorf("at the left of the notebook is %q", next)
	}

	for path, key := range map[string]string{media: noteKey, study: studyKey} {
		cfg, _ := load(t, path)
		secret, err := cfg.ClientSecret()
		if err != nil || string(secret) != key || cfg.IsServer() || cfg.Client.Server != "note" || cfg.Client.Paired != "note" || cfg.Client.Last != "10.0.0.2:24801" {
			t.Errorf("%s follows %+v, %v", cfg.Name, cfg.Client, err)
		}
	}
}

func TestTheMouseAndKeyboardComeBack(t *testing.T) {
	media := file(t, threeMachines)
	note, _ := added(t, media, "note")
	study, _ := added(t, media, "study")
	pass := func(from, to, other, giver, taker string) {
		t.Helper()
		plan, err := HandOver(from, taker, nil)
		must(t, err)
		_, err = Lead(to, giver, plan)
		must(t, err)
		must(t, Moved(other, taker, "10.0.0.9:24801"))
		must(t, Yield(from, taker, "10.0.0.9:24801"))
	}
	pass(media, note, study, "media", "note")
	pass(note, study, media, "note", "study")
	pass(study, media, note, "study", "media")

	_, keys := load(t, media)
	if len(keys) != 2 || keys["note"] == keys["study"] {
		t.Errorf("%d keys came back", len(keys))
	}
	for _, path := range []string{note, study} {
		cfg, _ := load(t, path)
		if secret, err := cfg.ClientSecret(); err != nil || string(secret) != keys[cfg.Name] || cfg.Client.Paired != "media" {
			t.Errorf("%s cannot get in: %v", cfg.Name, err)
		}
	}
	if d := state(t, media).Desk; !slices.Equal(d.Names(), []string{"media", "note", "study"}) {
		t.Errorf("on the desk: %v", d.Names())
	}
}

func TestMachinesWithTheSharedSecretFollowToo(t *testing.T) {
	media := file(t, threeMachines)
	must(t, Change(media, func(c *config.Config) error { return c.SaveSecret(sharedSecret) }))
	note, noteKey := added(t, media, "note")
	study := file(t, "name: study\nrole: client\nsecret_file: secret\nclient:\n  server: media\n  connect: 10.0.0.1\n")
	must(t, Change(study, func(c *config.Config) error { return c.SaveSecret(sharedSecret) }))

	plan, err := HandOver(media, "note", nil)
	must(t, err)
	_, err = Lead(note, "media", plan)
	must(t, err)
	must(t, Moved(study, "note", "10.0.0.2:24801"))

	cfg, keys := load(t, note)
	if secret, err := cfg.ResolveSecret(); err != nil || string(secret) != sharedSecret || !reflect.DeepEqual(keys, config.Keys{"media": noteKey}) {
		t.Errorf("the notebook cannot let study in: %v", err)
	}
	cfg, _ = load(t, study)
	if secret, _ := cfg.ClientSecret(); string(secret) != sharedSecret || cfg.Client.Server != "note" || cfg.Client.Connect != "auto" || cfg.Client.Last != "10.0.0.2:24801" {
		t.Errorf("study follows %+v", cfg.Client)
	}

	plan, err = HandOver(media, "study", nil)
	must(t, err)
	_, err = Lead(study, "media", plan)
	must(t, err)
	must(t, Yield(media, "study", "10.0.0.3:24801"))
	cfg, _ = load(t, media)
	if secret, err := cfg.ClientSecret(); err != nil || string(secret) != sharedSecret || cfg.IsServer() || cfg.Client.Server != "study" || cfg.Client.Paired != "" {
		t.Errorf("media follows %+v, %v", cfg.Client, err)
	}
}

func TestOnlyAMachineOfTheDeskCanTakeOver(t *testing.T) {
	media := file(t, threeMachines)
	for _, name := range []string{"nobody", "media"} {
		if _, err := HandOver(media, name, nil); err == nil {
			t.Errorf("%s took over", name)
		}
	}
	other := filepath.Join(t.TempDir(), "jaywalk.yaml")
	for _, plan := range []string{"", "server: [", "server: {}"} {
		if _, err := Lead(other, "media", []byte(plan)); err == nil {
			t.Errorf("%q is not a plan", plan)
		}
	}
	if state(t, other).Server {
		t.Error("it became a server with nothing")
	}
}

func TestTheSettingsOfAMachineAreKeptAndCleared(t *testing.T) {
	path := file(t, threeMachines)
	must(t, Adjust(path, "study", func(m *config.Machine) { m.Pointer, m.Swap = 1.5, config.SwapAltWin }))
	if m := state(t, path).Machines["study"]; m.Pointer != 1.5 || m.Swap != config.SwapAltWin {
		t.Errorf("got %+v", m)
	}
	must(t, Adjust(path, "study", func(m *config.Machine) { *m = config.Machine{} }))
	if _, there := state(t, path).Machines["study"]; there {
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
	d.Part("study", true)
	must(t, Draw(path, d))
	if got := state(t, path).Desk; !got.Apart("study") || got.Apart("note") || !got.Same(d) {
		t.Error("the file forgot which screen is off")
	}
	tiles := OfText("ox 0 0 100 100 note\no 100 0 100 100 note-2\nos -100 0 100 100 media\nn Living room\tnote\n")
	if !tiles[0].Apart || tiles[1].Apart || tiles[0].Label != "Living room" || tiles[1].Label != "Living room 2" || tiles[2].Label != "media" {
		t.Errorf("got %+v", tiles)
	}
}

func TestAPlanThatMakesNoSenseChangesNothing(t *testing.T) {
	long := "0123456789012345678901234567890123456789"
	desk := "server:\n  desk:\n    media: {x: 0, y: 0, w: 1920, h: 1080}\n    note: {x: 1920, y: 0, w: 1920, h: 1080}\n"
	for what, plan := range map[string]string{
		"a key that is empty":             desk + "keys: {study: \"\"}\n",
		"a key that is short":             desk + "keys: {study: abc}\n",
		"a name that cannot be shown":     desk + "keys: {\"sa\\nla\": " + long + "}\n",
		"a secret that is short":          desk + "secret: abc\n",
		"a hotkey that is not one":        desk + "  home_hotkey: ctrl+nothing\n",
		"a machine with a bad hotkey":     desk + "  machines:\n    study: {hotkey: ctrl+nothing}\n",
		"a machine with a bad swap":       desk + "  machines:\n    study: {swap: everything}\n",
		"an address that is a command":    desk + "  machines:\n    study: {address: \"-o ProxyCommand=calc\"}\n",
		"a last address with spaces":      desk + "  machines:\n    study: {last_address: \"10.0.0.1 & calc\"}\n",
		"a hardware address that is not":  desk + "  machines:\n    study: {hardware_address: calc.exe}\n",
		"a label with a line break":       desk + "  machines:\n    study: {label: \"a\\nb\"}\n",
		"a screen with no size":           "server:\n  desk:\n    media: {x: 0, y: 0, w: 1920, h: 1080}\n    note: {x: 1920, y: 0}\n",
		"a desk without this machine":     "server:\n  desk:\n    media: {x: 0, y: 0, w: 1920, h: 1080}\n    study: {x: 1920, y: 0, w: 1920, h: 1080}\n",
		"screens that are linked by hand": desk + "  screens:\n    media: {right: note}\n",
	} {
		media := file(t, threeMachines)
		note, key := added(t, media, "note")
		before, _ := os.ReadFile(note)
		if _, err := Lead(note, "media", []byte(plan)); err == nil {
			t.Errorf("%s was accepted", what)
		}
		cfg, keys := load(t, note)
		after, _ := os.ReadFile(note)
		if cfg.IsServer() || keys["media"] != key || len(keys) != 1 || string(before) != string(after) {
			t.Errorf("%s changed the machine: %+v", what, cfg)
		}
	}
	media := file(t, threeMachines)
	note, _ := added(t, media, "note")
	if _, err := Lead(note, "me\nsa", []byte(desk)); err == nil {
		t.Error("a server with a name that cannot be shown was obeyed")
	}
	if _, err := Lead(note, "media", []byte(desk+"keys: {study: "+long+"}\n  ")); err != nil {
		t.Errorf("a plan that makes sense was refused: %v", err)
	}
}
