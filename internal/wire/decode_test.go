package wire

import (
	"testing"

	"github.com/marcelo-roman/jaywalk/internal/hid"
)

func TestDecodeRejectsAnEmptyFrame(t *testing.T) {
	if _, err := Decode(nil); err == nil {
		t.Fatal("an empty frame is not a message")
	}
}

func TestAMessageOfANewerVersionIsNotAnError(t *testing.T) {
	m, err := Decode([]byte{200, 1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	if m.Type() != 200 {
		t.Errorf("got %v", m.Type())
	}
}

func TestEveryFixedSizeMessageRejectsATruncatedBody(t *testing.T) {
	for _, c := range []struct {
		name string
		m    Message
	}{
		{"Mouse", Mouse{X: 1, Y: 2}},
		{"Button", Button{Button: 1, Down: true}},
		{"Wheel", Wheel{DX: 1, DY: 2}},
		{"Key", Key{Usage: hid.A, Down: true}},
		{"Ping", Ping{Stamp: 7}},
		{"Pong", Pong{Stamp: 7}},
		{"MouseRel", MouseRel{DX: 1, DY: 2}},
		{"Pos", Pos{X: 1, Y: 2}},
		{"State", State{Paused: true}},
		{"Answer", Answer{ID: 9, Final: true}},
		{"Ready", Ready{Port: 24801}},
		{"Moved", Moved{Server: "note", Address: "a:1"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			full := Encode(c.m)
			for cut := 1; cut < len(full); cut++ {
				if _, err := Decode(full[:cut]); err == nil {
					t.Fatalf("%d of %d bytes decoded without complaint", cut, len(full))
				}
			}
		})
	}
}

func TestHelloRejectsATruncatedBody(t *testing.T) {
	full := Encode(Hello{Name: "mba", X: 1, Y: 2, W: 3, H: 4, Version: "1.0"})
	for cut := 1; cut < len(full)-2; cut++ {
		if _, err := Decode(full[:cut]); err == nil {
			t.Fatalf("%d of %d bytes decoded without complaint", cut, len(full))
		}
	}
}

func TestHelloWithoutTheMonitorCountMeansNoMonitors(t *testing.T) {
	full := Encode(Hello{Name: "mba", X: 1, Y: 2, W: 3, H: 4, Version: "1.0"})
	got, err := Decode(full[:len(full)-2])
	if err != nil {
		t.Fatal(err)
	}
	if h := got.(Hello); len(h.Monitors) != 0 {
		t.Errorf("an absent monitor block is zero monitors, got %v", h.Monitors)
	}
}

func TestHelloRejectsFewerMonitorsThanItPromised(t *testing.T) {
	full := Encode(Hello{
		Name: "dell", Version: "1",
		Monitors: [][4]int32{{0, 0, 1920, 1080}, {1920, 0, 1920, 1080}},
	})
	for cut := len(full) - 18; cut < len(full)-2; cut++ {
		if _, err := Decode(full[:cut]); err == nil {
			t.Fatalf("two monitors were promised and %d bytes carry fewer", cut)
		}
	}
}

func TestHelloCarriesEveryMonitor(t *testing.T) {
	want := Hello{
		Name: "dell", Version: "2",
		X: 0, Y: 0, W: 3840, H: 1080,
		Monitors: [][4]int32{{0, 0, 1920, 1080}, {1920, 0, 1920, 1080}},
	}
	got, err := Decode(Encode(want))
	if err != nil {
		t.Fatal(err)
	}
	h := got.(Hello)
	if len(h.Monitors) != 2 {
		t.Fatalf("wanted two monitors, got %v", h.Monitors)
	}
	if h.Monitors[1] != want.Monitors[1] {
		t.Errorf("second monitor is %v, wanted %v", h.Monitors[1], want.Monitors[1])
	}
}

func TestHelloSurvivesWithNoMonitors(t *testing.T) {
	got, err := Decode(Encode(Hello{Name: "mba", Version: "1"}))
	if err != nil {
		t.Fatal(err)
	}
	if h := got.(Hello); len(h.Monitors) != 0 {
		t.Errorf("wanted none, got %v", h.Monitors)
	}
}

func TestEnterCarriesTheLockKeysOnlyWhenTheyAreKnown(t *testing.T) {
	for _, want := range []Enter{{X: 1, AreaW: 2}, {X: 1, AreaW: 2, HasLocks: true}, {X: 1, AreaW: 2, HasLocks: true, Locks: 5}} {
		if got, err := decodeEnter(want.encode()); err != nil || got != want {
			t.Errorf("got %+v, %v, want %+v", got, err, want)
		}
	}
}

func TestEnterRejectsLessThanAPosition(t *testing.T) {
	full := Encode(Enter{X: 1, Y: 2})
	for cut := 1; cut < 9; cut++ {
		if _, err := Decode(full[:cut]); err == nil {
			t.Fatalf("%d bytes is not even a position", cut)
		}
	}
}

func TestEnterWithoutAnAreaStillDecodes(t *testing.T) {
	short := Encode(Enter{X: 10, Y: 20})[:9]
	got, err := Decode(short)
	if err != nil {
		t.Fatal(err)
	}
	e := got.(Enter)
	if e.X != 10 || e.Y != 20 {
		t.Errorf("position is %d,%d", e.X, e.Y)
	}
	if e.AreaW != 0 || e.AreaH != 0 {
		t.Errorf("there was no area to read, got %dx%d", e.AreaW, e.AreaH)
	}
}

func TestTheEmptyMessagesNeedNoBody(t *testing.T) {
	for _, m := range []Message{Leave{}, Reset{}, Bye{}} {
		got, err := Decode(Encode(m))
		if err != nil {
			t.Fatalf("%T: %v", m, err)
		}
		if got.Type() != m.Type() {
			t.Errorf("%T came back as %T", m, got)
		}
	}
}

func TestLayoutTextSurvivesNewlines(t *testing.T) {
	want := "srv>right>cli\ncli>left>srv\n"
	got, err := Decode(Encode(Layout{Text: want}))
	if err != nil {
		t.Fatal(err)
	}
	if l := got.(Layout); l.Text != want {
		t.Errorf("text is %q", l.Text)
	}
}

func TestKeyKeepsTheModifiers(t *testing.T) {
	want := Key{Usage: hid.A, Down: true, Mods: hid.ModLeftShift | hid.ModRightCtrl}
	got, err := Decode(Encode(want))
	if err != nil {
		t.Fatal(err)
	}
	if k := got.(Key); k.Mods != want.Mods {
		t.Errorf("mods are %b, wanted %b", k.Mods, want.Mods)
	}
}

func TestEveryTypeHasADecoder(t *testing.T) {
	for t2 := TypeHello; t2 <= TypePos; t2++ {
		if _, ok := decoders[t2]; !ok {
			t.Errorf("type %d has no decoder", t2)
		}
	}
}
