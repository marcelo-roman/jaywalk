package client

import (
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/marcelo-roman/pointerdeck/internal/geom"
	"github.com/marcelo-roman/pointerdeck/internal/hid"
	"github.com/marcelo-roman/pointerdeck/internal/platform/fake"
	"github.com/marcelo-roman/pointerdeck/internal/wire"
)

var desktop = geom.Rect{X: 0, Y: 0, W: 1280, H: 800}

func newClient(t *testing.T, swaps map[hid.Usage]hid.Usage) (*Client, *fake.Injector) {
	t.Helper()
	in := fake.NewInjector(desktop)
	c, err := New(Options{
		Name:     "cli",
		Secret:   []byte("s"),
		Swaps:    swaps,
		Injector: in,
		Log:      slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	return c, in
}

func pipe(t *testing.T) *wire.Conn {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })

	peers := make(chan *wire.Conn, 1)
	go func() {
		nc, err := ln.Accept()
		if err != nil {
			peers <- nil
			return
		}
		peer, err := wire.Server(nc, []byte("s"))
		if err != nil {
			peers <- nil
			return
		}
		go func() {
			for {
				if _, err := peer.Read(); err != nil {
					return
				}
			}
		}()
		peers <- peer
	}()

	conn, err := wire.Dial(ln.Addr().String(), []byte("s"), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })

	select {
	case peer := <-peers:
		if peer == nil {
			t.Fatal("the peer never finished the handshake")
		}
		t.Cleanup(func() { peer.Close() })
	case <-time.After(2 * time.Second):
		t.Fatal("the peer never answered")
	}
	return conn
}

func calls(t *testing.T, in *fake.Injector) []fake.Call {
	t.Helper()
	var out []fake.Call
	for {
		select {
		case c := <-in.Calls:
			out = append(out, c)
		default:
			return out
		}
	}
}

func TestNothingIsReplayedBeforeEnter(t *testing.T) {
	c, in := newClient(t, nil)
	c.replay(nil, wire.Key{Usage: hid.A, Down: true})
	c.replay(nil, wire.Button{Button: 1, Down: true})
	if got := calls(t, in); len(got) != 0 {
		t.Fatalf("the pointer is not here yet, nothing should be replayed, got %v", got)
	}
}

func TestKeysReachTheInjectorOnceHere(t *testing.T) {
	c, in := newClient(t, nil)
	c.here = true
	c.replay(nil, wire.Key{Usage: hid.A, Down: true})
	c.replay(nil, wire.Key{Usage: hid.A, Down: false})

	got := calls(t, in)
	if len(got) != 2 {
		t.Fatalf("wanted a press and a release, got %v", got)
	}
	if got[0].Usage != hid.A || !got[0].Down {
		t.Errorf("first call should be A down, got %v", got[0])
	}
	if got[1].Down {
		t.Errorf("second call should be a release, got %v", got[1])
	}
}

func TestSwapsAreAppliedOnReplay(t *testing.T) {
	c, in := newClient(t, map[hid.Usage]hid.Usage{hid.LeftMeta: hid.LeftCtrl})
	c.here = true
	c.replay(nil, wire.Key{Usage: hid.LeftMeta, Down: true})

	got := calls(t, in)
	if len(got) != 1 {
		t.Fatalf("wanted one key, got %v", got)
	}
	if got[0].Usage != hid.LeftCtrl {
		t.Errorf("meta should have been replayed as ctrl, got %v", got[0].Usage)
	}
}

func TestSwapDoesNotChangeTheModifierWeTrack(t *testing.T) {
	c, _ := newClient(t, map[hid.Usage]hid.Usage{hid.LeftMeta: hid.LeftCtrl})
	c.here = true
	c.replay(nil, wire.Key{Usage: hid.LeftMeta, Down: true})

	if c.mods&hid.ModLeftMeta == 0 {
		t.Error("the client should still know the server is holding meta")
	}
}

func TestModifierStateFollowsThePresses(t *testing.T) {
	c, _ := newClient(t, nil)
	c.here = true

	c.key(hid.LeftShift, true)
	if c.mods&hid.ModLeftShift == 0 {
		t.Fatal("shift down should be recorded")
	}
	c.key(hid.LeftShift, false)
	if c.mods&hid.ModLeftShift != 0 {
		t.Fatal("shift up should clear it")
	}
}

func TestSyncModsPressesAModifierTheClientMissed(t *testing.T) {
	c, in := newClient(t, nil)
	c.here = true
	c.replay(nil, wire.Key{Usage: hid.A, Down: true, Mods: hid.ModLeftShift})

	got := calls(t, in)
	if len(got) != 2 {
		t.Fatalf("wanted shift then A, got %v", got)
	}
	if got[0].Usage != hid.LeftShift || !got[0].Down {
		t.Errorf("shift should be pressed first, got %v", got[0])
	}
	if got[1].Usage != hid.A {
		t.Errorf("then the key itself, got %v", got[1])
	}
}

func TestSyncModsReleasesAModifierTheServerLetGoOf(t *testing.T) {
	c, in := newClient(t, nil)
	c.here = true
	c.key(hid.LeftShift, true)
	calls(t, in)

	c.replay(nil, wire.Key{Usage: hid.A, Down: true, Mods: 0})

	got := calls(t, in)
	if len(got) != 2 {
		t.Fatalf("wanted a shift release then A, got %v", got)
	}
	if got[0].Usage != hid.LeftShift || got[0].Down {
		t.Errorf("shift should be released first, got %v", got[0])
	}
}

func TestSyncModsLeavesModifierKeysAlone(t *testing.T) {
	c, in := newClient(t, nil)
	c.here = true
	c.replay(nil, wire.Key{Usage: hid.LeftShift, Down: true, Mods: hid.ModLeftShift})

	got := calls(t, in)
	if len(got) != 1 {
		t.Fatalf("a modifier key should not reconcile against itself, got %v", got)
	}
}

func TestLeaveReleasesEverything(t *testing.T) {
	c, in := newClient(t, nil)
	c.here = true
	c.key(hid.LeftCtrl, true)
	calls(t, in)

	c.leave()

	if c.here {
		t.Error("the pointer should no longer be here")
	}
	if c.mods != 0 {
		t.Error("modifiers should be forgotten on leave")
	}
	got := calls(t, in)
	if len(got) != 1 || got[0].What != "reset" {
		t.Fatalf("leave should reset the injector, got %v", got)
	}
}

func TestLeaveTwiceResetsOnce(t *testing.T) {
	c, in := newClient(t, nil)
	c.here = true
	c.leave()
	calls(t, in)

	c.leave()
	if got := calls(t, in); len(got) != 0 {
		t.Fatalf("a second leave has nothing to undo, got %v", got)
	}
}

func TestEnterPutsThePointerWhereTheServerSaid(t *testing.T) {
	c, in := newClient(t, nil)
	conn := pipe(t)

	c.enter(conn, wire.Enter{X: 100, Y: 200, AreaX: 0, AreaY: 0, AreaW: 1280, AreaH: 800})

	if !c.here {
		t.Fatal("enter should mark the pointer as here")
	}
	got := calls(t, in)
	if len(got) == 0 || got[0].What != "move" {
		t.Fatalf("wanted a move, got %v", got)
	}
	if got[0].Pos != (geom.Point{X: 100, Y: 200}) {
		t.Errorf("landed at %v, wanted 100,200", got[0].Pos)
	}
}

func TestEnterKeepsTheAreaTheServerSent(t *testing.T) {
	c, _ := newClient(t, nil)
	conn := pipe(t)
	want := geom.Rect{X: 1280, Y: 0, W: 640, H: 480}

	c.enter(conn, wire.Enter{X: 1300, Y: 10, AreaX: want.X, AreaY: want.Y, AreaW: want.W, AreaH: want.H})

	if c.area != want {
		t.Errorf("area is %v, wanted %v", c.area, want)
	}
}

func TestEnterWithNoAreaKeepsTheWholeDesktop(t *testing.T) {
	c, _ := newClient(t, nil)
	conn := pipe(t)

	c.enter(conn, wire.Enter{X: 10, Y: 10})

	if c.area != desktop {
		t.Errorf("with no area the whole desktop should stand, got %v", c.area)
	}
}

func TestByeEndsTheSession(t *testing.T) {
	c, _ := newClient(t, nil)
	if !c.apply(nil, wire.Bye{}) {
		t.Error("Bye should end the session")
	}
}

func TestOtherMessagesDoNotEndTheSession(t *testing.T) {
	c, _ := newClient(t, nil)
	for _, m := range []wire.Message{wire.Welcome{Server: "srv"}, wire.Leave{}, wire.Reset{}} {
		if c.apply(nil, m) {
			t.Errorf("%T should not end the session", m)
		}
	}
}

func TestTheArrangementIsRemembered(t *testing.T) {
	c, _ := newClient(t, nil)
	c.apply(nil, wire.Layout{Text: "srv>right>cli\n"})

	if got := c.Arrangement(); got != "srv>right>cli\n" {
		t.Errorf("arrangement is %q", got)
	}
}

func TestStatusStartsBeforeAnythingHappens(t *testing.T) {
	c, _ := newClient(t, nil)
	if got := c.Status(); got != "starting" {
		t.Errorf("status is %q, wanted starting", got)
	}
}

func TestWelcomeNamesTheServerInTheStatus(t *testing.T) {
	c, _ := newClient(t, nil)
	c.apply(nil, wire.Welcome{Server: "roman-desk"})

	if got := c.Status(); got != "connected to roman-desk" {
		t.Errorf("status is %q", got)
	}
}
