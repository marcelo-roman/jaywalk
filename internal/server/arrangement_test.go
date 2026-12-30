package server

import (
	"testing"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/layout"
	"github.com/marcelo-roman/jaywalk/internal/platform/fake"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

func lone(t *testing.T) *Server {
	t.Helper()
	s, err := New(layout.New(), Options{Name: "srv", Capture: fake.NewCapture(geom.Rect{W: 1920, H: 1080})})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func note(monitors ...geom.Rect) *session {
	return &session{name: "note", bounds: geom.Rect{W: 1920, H: 1080}, monitors: monitors, out: make(chan wire.Message, sendQueue)}
}

func TestTheArrangementSaysWhereEverybodyIs(t *testing.T) {
	s := lone(t)
	ses := note(geom.Rect{W: 1920, H: 1080})
	s.clients["note"] = ses
	s.takeScreens(ses)
	s.layout.Add("srv", map[string]geom.Rect{"away": {W: 100, H: 100}})
	r, _ := s.layout.Place("away")
	if r.Empty() {
		t.Fatal("away has no place")
	}
	s.layout.Move("away", geom.Rect{X: -100, Y: 0, W: 100, H: 100}, "srv")
	want := "- -100 0 100 100 away\no 1920 0 1920 1080 note\naos 0 0 1920 1080 srv\n"
	if got := s.arrangement(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	ses.paused = true
	s.paused.Store(true)
	want = "- -100 0 100 100 away\nop 1920 0 1920 1080 note\naosp 0 0 1920 1080 srv\n"
	if got := s.arrangement(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestANotebookKeepsItsPlaceOnTheDock(t *testing.T) {
	s := lone(t)
	own := geom.Rect{W: 1920, H: 1080}
	big := geom.Rect{X: 1920, W: 2560, H: 1440}
	ses := note(own)
	s.clients["note"] = ses
	s.takeScreens(ses)
	before, _ := s.layout.Place("note")

	ses.monitors = []geom.Rect{own, big}
	s.takeScreens(ses)
	if after, _ := s.layout.Place("note"); after != before {
		t.Errorf("note went from %v to %v", before, after)
	}
	if !s.layout.Has("note-2") || s.sessionOf("note-2") != ses {
		t.Error("the new monitor has no place")
	}

	s.active = "note-2"
	ses.monitors = []geom.Rect{own}
	s.takeScreens(ses)
	if _, there := s.screens["note-2"]; there || s.active != "srv" {
		t.Errorf("the monitor is gone, the pointer is on %s", s.active)
	}
}

func TestTheCornersCanBeGuarded(t *testing.T) {
	s := lone(t)
	b := geom.Rect{W: 1920, H: 1080}
	if s.inCorner(b, geom.Point{X: 1919, Y: 0}, geom.Right) {
		t.Error("nobody asked to guard the corners")
	}
	s.opts.Rules.GuardCorners = true
	for p, want := range map[geom.Point]bool{{X: 1919, Y: 0}: true, {X: 1919, Y: 1079}: true, {X: 1919, Y: 500}: false} {
		if got := s.inCorner(b, p, geom.Right); got != want {
			t.Errorf("%v: got %v", p, got)
		}
	}
}

func TestTheRealSizeOfTheServerIsKeptAtOnce(t *testing.T) {
	kept := make(chan *layout.Desk, 1)
	_, err := New(layout.New(), Options{Name: "srv", Capture: fake.NewCapture(geom.Rect{W: 1280, H: 800}), OnLayout: func(d *layout.Desk) { kept <- d }})
	if err != nil {
		t.Fatal(err)
	}
	if r, _ := (<-kept).Place("srv"); r.W != 1280 || r.H != 800 {
		t.Errorf("got %v", r)
	}
}

func TestAServerWithTwoMonitorsSaysWhereEachOneIs(t *testing.T) {
	s := lone(t)
	s.monitors = func() []geom.Rect { return []geom.Rect{{W: 1920, H: 1080}, {X: -2560, Y: -360, W: 2560, H: 1440}} }
	s.cap = fake.NewCapture(geom.Rect{X: -2560, Y: -360, W: 4480, H: 1440})
	s.measureDesk()
	want := "aos 0 0 4480 1440 srv\nm 2560 360 1920 1080 srv\nm 0 0 2560 1440 srv\n"
	if got := s.arrangement(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
