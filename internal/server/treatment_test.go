package server

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/platform"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

func onNote(t *testing.T, how Treatment) (*Server, func() []wire.Message) {
	t.Helper()
	s := lone(t)
	s.opts.Rules.Machines = map[string]Treatment{"note": how}
	ses := note()
	ses.out = make(chan wire.Message, 64)
	s.clients["note"] = ses
	s.takeScreens(ses)
	s.visit("note")
	sent := func() []wire.Message {
		var out []wire.Message
		for len(ses.out) > 0 {
			out = append(out, <-ses.out)
		}
		return out
	}
	sent()
	return s, sent
}

func TestTheSpeedOfAMachineLosesNoMovement(t *testing.T) {
	s, sent := onNote(t, Treatment{Pointer: 0.5, Wheel: -2})
	for range 9 {
		s.onMove(platform.Event{Kind: platform.MouseMove, DX: 3, DY: -1})
	}
	var x, y int32
	for _, m := range sent() {
		move := m.(wire.MouseRel)
		x, y = x+move.DX, y+move.DY
	}
	if x != 13 || y != -4 {
		t.Errorf("27 and -9 at half the speed ended as %d and %d", x, y)
	}
	s.handle(platform.Event{Kind: platform.MouseWheel, WheelY: 120})
	if got := sent(); len(got) != 1 || got[0] != (wire.Wheel{DY: -240}) {
		t.Errorf("the wheel turned %v", got)
	}
}

func TestTheKeysOfAMachineAreSwapped(t *testing.T) {
	swaps, err := config.Machine{Swap: config.SwapCtrlWin}.Swaps()
	if err != nil {
		t.Fatal(err)
	}
	s, sent := onNote(t, Treatment{Swaps: swaps, Physical: true})
	s.onKey(platform.Event{Usage: hid.LeftCtrl, Down: true})
	s.onKey(platform.Event{Usage: hid.C, Down: true, Text: "c"})
	want := []wire.Message{
		wire.Key{Usage: hid.LeftMeta, Down: true, Mods: hid.ModLeftMeta},
		wire.Key{Usage: hid.C, Down: true, Mods: hid.ModLeftMeta},
	}
	if got := sent(); !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}
}

func TestAMappedKeyArrivesAsTheOther(t *testing.T) {
	swaps, err := config.Machine{Remap: "capslock = ctrl, a = b"}.Swaps()
	if err != nil {
		t.Fatal(err)
	}
	s, sent := onNote(t, Treatment{Swaps: swaps})
	s.onKey(platform.Event{Usage: hid.A, Down: true, Text: "a"})
	s.onKey(platform.Event{Usage: hid.A})
	s.onKey(platform.Event{Usage: hid.CapsLock, Down: true})
	s.onKey(platform.Event{Usage: hid.C, Down: true, Text: "c"})
	s.onKey(platform.Event{Usage: hid.CapsLock})
	want := []wire.Message{
		wire.Key{Usage: hid.B, Down: true},
		wire.Key{Usage: hid.B},
		wire.Key{Usage: hid.LeftCtrl, Down: true, Mods: hid.ModLeftCtrl},
		wire.Key{Usage: hid.C, Down: true, Mods: hid.ModLeftCtrl, Text: "c"},
		wire.Key{Usage: hid.LeftCtrl},
	}
	if got := sent(); !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}
}

func TestAKeyThatBecomesShiftChangesTheCharacterThere(t *testing.T) {
	swaps, err := config.Machine{Remap: "f9 = shift"}.Swaps()
	if err != nil {
		t.Fatal(err)
	}
	s, sent := onNote(t, Treatment{Swaps: swaps})
	s.onKey(platform.Event{Usage: hid.F9, Down: true})
	s.onKey(platform.Event{Usage: hid.A, Down: true, Text: "a"})
	want := []wire.Message{
		wire.Key{Usage: hid.LeftShift, Down: true, Mods: hid.ModLeftShift},
		wire.Key{Usage: hid.A, Down: true, Mods: hid.ModLeftShift},
	}
	if got := sent(); !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}
}

func TestAMappedKeyThatIsHeldCrossesAsTheOther(t *testing.T) {
	swaps, err := config.Machine{Remap: "capslock = ctrl"}.Swaps()
	if err != nil {
		t.Fatal(err)
	}
	s, sent := onNote(t, Treatment{Swaps: swaps})
	s.goHome()
	sent()
	s.onKey(platform.Event{Usage: hid.CapsLock, Down: true})
	s.visit("note")
	if got := sent(); !slices.Contains(got, wire.Message(wire.Key{Usage: hid.LeftCtrl, Down: true, Mods: hid.ModLeftCtrl})) {
		t.Errorf("got %+v", got)
	}
}

func TestTheLockKeysOfTheServerFollowTheOnesOfTheMachine(t *testing.T) {
	swaps, err := config.Machine{Remap: "capslock = escape"}.Swaps()
	if err != nil {
		t.Fatal(err)
	}
	s, _ := onNote(t, Treatment{Swaps: swaps})
	lamps := s.cap.(platform.Locker)
	s.onKey(platform.Event{Usage: hid.NumLock, Down: true})
	s.onKey(platform.Event{Usage: hid.NumLock, Down: true})
	s.onKey(platform.Event{Usage: hid.NumLock})
	if got := lamps.Locks(); got != platform.NumLock {
		t.Errorf("one press of Num Lock, repeated by the keyboard, left %b", got)
	}
	s.onKey(platform.Event{Usage: hid.CapsLock, Down: true})
	if got := lamps.Locks(); got != platform.NumLock {
		t.Errorf("Caps Lock is Escape there, and left %b", got)
	}
	s.goHome()
	s.onKey(platform.Event{Usage: hid.ScrollLock, Down: true})
	if got := lamps.Locks(); got != platform.NumLock {
		t.Errorf("at home the system itself takes care of the key, and it left %b", got)
	}
}

func TestTheMachineLearnsTheLockKeysWhenThePointerEnters(t *testing.T) {
	s, sent := onNote(t, Treatment{})
	s.goHome()
	sent()
	s.cap.(platform.Locker).SetLocks(platform.NumLock | platform.CapsLock)
	s.visit("note")
	for _, m := range sent() {
		if e, ok := m.(wire.Enter); ok {
			if !e.HasLocks || platform.Locks(e.Locks) != platform.NumLock|platform.CapsLock {
				t.Errorf("got %+v", e)
			}
			return
		}
	}
	t.Error("the pointer did not enter")
}

func TestAKeyGoesStraightToAMachine(t *testing.T) {
	s := lone(t)
	ses := note()
	s.clients["note"] = ses
	s.takeScreens(ses)
	s.opts.Rules.Jumps = []Jump{{Machine: "note", Keys: config.Hotkey{hid.LeftCtrl, hid.F1}}, {Machine: "srv", Keys: config.Hotkey{hid.LeftCtrl, hid.F2}}}
	s.onKey(platform.Event{Usage: hid.RightCtrl, Down: true})
	s.onKey(platform.Event{Usage: hid.F1, Down: true})
	if s.active != "note" {
		t.Fatalf("the pointer is on %s", s.active)
	}
	s.onKey(platform.Event{Usage: hid.F1})
	s.onKey(platform.Event{Usage: hid.F2, Down: true})
	if s.active != "srv" {
		t.Errorf("the pointer is on %s", s.active)
	}
}

func TestTheMouseCanAskForTwoTaps(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s, move := beside(t)
		s.opts.Rules = Rules{DoubleTap: true}
		for range 50 {
			move(1922, 500, 3, 0)
		}
		if s.active != "srv" {
			t.Fatal("one long push is one tap")
		}
		move(1800, 500, -120, 0)
		time.Sleep(time.Second)
		move(1922, 500, 120, 0)
		if s.active != "srv" {
			t.Fatal("the second tap came too late, it is the first one again")
		}
		move(1800, 500, -120, 0)
		move(1922, 500, 120, 0)
		if s.active != "note" {
			t.Error("two quick taps should cross")
		}
	})
}

func TestTheMouseCanAskForCtrl(t *testing.T) {
	s, _ := beside(t)
	s.opts.Rules = Rules{WithCtrl: true}
	push := platform.Event{Kind: platform.MouseMove, Pos: geom.Point{X: 1920, Y: 500}, DX: 1}
	if s.moveAtHome(push); s.active != "srv" {
		t.Fatal("it crossed without Ctrl")
	}
	s.keys[hid.RightCtrl] = true
	if s.moveAtHome(push); s.active != "note" {
		t.Error("it did not cross with Ctrl")
	}
}

func TestAScreenThatIsOffGetsNoMouse(t *testing.T) {
	s, _ := beside(t)
	s.opts.Rules = Rules{}
	s.visit("note")
	if s.active != "note" {
		t.Fatal("it should start on the notebook")
	}
	d := s.layout.Clone()
	d.Part("note", true)
	s.layout = d
	s.settle()
	if s.active != "srv" {
		t.Error("the pointer stayed on a screen that is off")
	}
	if want := "ox 1920 0 1920 1080 note\naos 0 0 1920 1080 srv\n"; s.arrangement() != want {
		t.Errorf("got %q", s.arrangement())
	}
	s.moveAtHome(platform.Event{Kind: platform.MouseMove, Pos: geom.Point{X: 1920, Y: 500}, DX: 1})
	if s.visit("note"); s.active != "srv" {
		t.Error("the pointer went to a screen that is off")
	}
}

func TestTheNamesThatWereChosenAreInTheArrangement(t *testing.T) {
	s, _ := beside(t)
	s.opts.Rules = Rules{Machines: map[string]Treatment{"note": {Label: "Living room"}, "srv": {Pointer: 2}}}
	if want := "o 1920 0 1920 1080 note\naos 0 0 1920 1080 srv\nn Living room\tnote\n"; s.arrangement() != want {
		t.Errorf("got %q", s.arrangement())
	}
}

func TestFilesCanBeDroppedAtTheEdgeWhileTheButtonIsHeld(t *testing.T) {
	s, _ := beside(t)
	s.opts.Rules = Rules{}
	var offered []string
	s.opts.Offered = func(screen string, side geom.Side, at geom.Point) { offered = append(offered, screen) }
	push := platform.Event{Kind: platform.MouseMove, Pos: geom.Point{X: 1920, Y: 500}, DX: 1}
	s.held[platform.ButtonRight] = true
	s.moveAtHome(push)
	delete(s.held, platform.ButtonRight)
	s.held[platform.ButtonLeft] = true
	s.moveAtHome(push)
	s.moveAtHome(push)
	if !slices.Equal(offered, []string{"note"}) || s.active != "srv" {
		t.Errorf("offered %v, on %s", offered, s.active)
	}
}

func TestTheOthersHearWhoLeadsNow(t *testing.T) {
	s := lone(t)
	s.orders = make(chan func(), 8)
	outs := map[string]chan wire.Message{}
	for _, name := range []string{"note", "study"} {
		outs[name] = make(chan wire.Message, 8)
		s.clients[name] = &session{name: name, bounds: geom.Rect{W: 100, H: 100}, out: outs[name]}
	}
	s.Lead("note", []byte("plan"))
	s.Move("note", "10.0.0.2:24801")
	s.Refuse("study")
	s.Lock("")
	for range 4 {
		(<-s.orders)()
	}
	for name, want := range map[string][]wire.Type{
		"note":  {wire.TypeLead, wire.TypeLock},
		"study": {wire.TypeMoved, wire.TypeConsent, wire.TypeLock},
	} {
		var got []wire.Type
		for len(outs[name]) > 0 {
			got = append(got, (<-outs[name]).Type())
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s got %v, want %v", name, got, want)
		}
	}
}
