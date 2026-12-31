package setup

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/geom"
)

func file(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "jaywalk.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func state(t *testing.T, path string) *State {
	t.Helper()
	s, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAFileThatDoesNotExistYetIsAClient(t *testing.T) {
	s := state(t, filepath.Join(t.TempDir(), "jaywalk.yaml"))
	if s.Server || s.Name == "" || !s.Desk.Has(s.Name) || !s.Clipboard || !s.Files || !s.SameCharacters || !s.Discovers() {
		t.Errorf("got %+v", s)
	}
}

func TestTheRoleChangesAndTheRestStays(t *testing.T) {
	path := file(t, "name: media\nsecret_file: secret\nserver:\n  listen: 0.0.0.0:9000\n  desk:\n    media: {x: 0, y: 0}\n    note: {x: 1920, y: 0}\n")
	if !state(t, path).Server {
		t.Fatal("it starts as a server")
	}
	if err := Become(path, config.RoleClient); err != nil {
		t.Fatal(err)
	}
	if s := state(t, path); s.Server || s.Connect != "auto" {
		t.Errorf("got %+v", s)
	}
	if err := Become(path, config.RoleServer); err != nil {
		t.Fatal(err)
	}
	if s := state(t, path); !s.Server || !s.Desk.Has("note") {
		t.Errorf("the desk was lost: %v", s.Desk.Places())
	}
	if s := state(t, path); !s.HasSecret {
		t.Error("a server needs a secret, and there was none")
	}
	cfg, err := config.Load(path)
	if err != nil || cfg.Server.Listen != "0.0.0.0:9000" {
		t.Errorf("listen is %q, err %v", cfg.Server.Listen, err)
	}
}

func TestTheDeskIsKept(t *testing.T) {
	path := file(t, "name: media\nserver:\n  screens:\n    media:\n      right: note\n")
	s := state(t, path)
	s.Desk.Move("note", geom.Rect{X: -5000, Y: 300, W: 1920, H: 1080}, "media")
	if err := Draw(path, s.Desk); err != nil {
		t.Fatal(err)
	}
	if again := state(t, path); !again.Desk.Same(s.Desk) {
		t.Errorf("wrote %v, read %v", s.Desk.Places(), again.Desk.Places())
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".jaywalk-*")); len(left) != 0 {
		t.Errorf("left %v behind", left)
	}
}

func TestABrokenFileIsNotReplaced(t *testing.T) {
	path := file(t, "nonsense: [")
	if err := Become(path, config.RoleServer); err == nil {
		t.Fatal("want an error")
	}
	if b, _ := os.ReadFile(path); string(b) != "nonsense: [" {
		t.Errorf("the file is now %q", b)
	}
}

func TestTheTextOfTheServer(t *testing.T) {
	got := OfText("- -100 0 100 100 away\naop 1920 180 1280 720 my note\nos 0 0 1920 1080 srv\nrubbish\no 1 2 0 4 nothing\n")
	want := []Tile{
		{Name: "away", Label: "away", Place: geom.Rect{X: -100, W: 100, H: 100}},
		{Name: "my note", Label: "my note", Place: geom.Rect{X: 1920, Y: 180, W: 1280, H: 720}, Active: true, Online: true, Paused: true},
		{Name: "srv", Label: "srv", Place: geom.Rect{W: 1920, H: 1080}, Online: true, Server: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	if OfText("a>right>b\n") != nil || OfText(strings.Repeat("\n", 3)) != nil {
		t.Error("other texts say nothing")
	}
}

func TestADeletedMachineLeavesTheDeskAndLosesItsKey(t *testing.T) {
	path := file(t, "name: media\nrole: server\nsecret_file: secret\nserver:\n  desk:\n    media: {x: 0, y: 0}\n    note: {x: 1920, y: 0}\n    note-2: {x: 3840, y: 0}\n    mac: {x: 5760, y: 0}\n    study-2: {x: -1920, y: 0}\n")
	if err := Change(path, func(c *config.Config) error { _, err := c.Welcome("note"); return err }); err != nil {
		t.Fatal(err)
	}
	if err := Remove(path, "note"); err != nil {
		t.Fatal(err)
	}
	s := state(t, path)
	if s.Desk.Has("note") || s.Desk.Has("note-2") || !s.Desk.Has("mac") || !s.Desk.Has("study-2") {
		t.Errorf("the desk has %v", s.Desk.Names())
	}
	if mac, _ := s.Desk.Place("mac"); mac.X != 1920 {
		t.Errorf("mac should have come closer, it is at %v", mac)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if keys, _ := cfg.Keys(); len(keys) != 0 || !reflect.DeepEqual(cfg.Server.Removed, []string{"note"}) {
		t.Errorf("keys %v, removed %v", keys, cfg.Server.Removed)
	}
}

func TestChoosingAServerUsesItsKey(t *testing.T) {
	path := file(t, "name: note\nrole: client\nsecret_file: secret\n")
	follow := func(c *config.Config) error { return c.Follow("desk", "the key of note", "10.0.0.1:24801") }
	if err := Change(path, follow); err != nil {
		t.Fatal(err)
	}
	if s := state(t, path); s.Paired != "desk" || !s.HasSecret {
		t.Errorf("got %+v", s)
	}
	if err := Use(path, "other"); err != nil {
		t.Fatal(err)
	}
	if s := state(t, path); s.Paired != "" || s.HasSecret || s.Wanted != "other" {
		t.Errorf("got %+v", s)
	}
	if err := Use(path, "desk"); err != nil {
		t.Fatal(err)
	}
	if s := state(t, path); s.Paired != "desk" || !s.HasSecret {
		t.Errorf("got %+v", s)
	}
}

func TestTheMonitorsOfTheServerAreInsideItsTile(t *testing.T) {
	got := OfText("aos 0 0 4480 1440 my desk\nm 0 360 1920 1080 my desk\nm 1920 0 2560 1440 my desk\nm 0 0 5 5 nobody\n")
	want := []geom.Rect{{Y: 360, W: 1920, H: 1080}, {X: 1920, W: 2560, H: 1440}}
	if len(got) != 1 || !reflect.DeepEqual(got[0].Monitors, want) {
		t.Errorf("got %+v", got)
	}
}

func TestTheAnswerOfTheInstallerIsTakenOnce(t *testing.T) {
	dir := t.TempDir()
	path, answer := filepath.Join(dir, "jaywalk.yaml"), filepath.Join(dir, answerFile)
	if err := os.WriteFile(path, []byte("role: server\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for said, want := range map[string]bool{"yes": true, "no": false} {
		if err := os.WriteFile(answer, []byte(said), 0o600); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if err := TakeAnswer(path); err != nil {
				t.Fatal(err)
			}
		}
		s, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		if s.Counts == nil || *s.Counts != want || !s.Server {
			t.Errorf("after %q the settings say %v", said, s.Counts)
		}
		if _, err := os.Stat(answer); err == nil {
			t.Error("the answer is still there")
		}
	}
}
