package server

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/platform"
)

const push = 8 * time.Millisecond

func beside(t *testing.T) (*Server, func(x, y, dx, dy int32)) {
	t.Helper()
	s := lone(t)
	s.opts.Rules.EdgeDelay = 150 * time.Millisecond
	ses := note()
	s.clients["note"] = ses
	s.takeScreens(ses)
	return s, func(x, y, dx, dy int32) {
		time.Sleep(push)
		s.moveAtHome(platform.Event{Kind: platform.MouseMove, Pos: geom.Point{X: x, Y: y}, DX: dx, DY: dy})
	}
}

func TestTheMouseCrossesAfterItPushesForAWhile(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s, move := beside(t)
		began := time.Now()
		for s.active == "srv" && time.Since(began) < time.Second {
			move(1922, 500, 3, 0)
		}
		if took := time.Since(began); s.active != "note" || took < 150*time.Millisecond || took > 180*time.Millisecond {
			t.Errorf("on %s after %v", s.active, took)
		}
	})
}

func TestAShakyHandStillPushes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s, move := beside(t)
		for range 12 {
			move(1922, 500, 3, 0)
			move(1919, 501, 0, 1)
		}
		if s.active != "note" {
			t.Error("a move along the edge started the wait again")
		}
	})
}

func TestTheWaitStartsAgain(t *testing.T) {
	for name, pause := range map[string]func(move func(x, y, dx, dy int32)){
		"when the mouse leaves the edge": func(move func(x, y, dx, dy int32)) { move(1900, 500, -19, 0) },
		"when the hand rests":            func(func(x, y, dx, dy int32)) { time.Sleep(time.Minute) },
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				s, move := beside(t)
				for range 12 {
					move(1922, 500, 3, 0)
				}
				pause(move)
				for range 12 {
					move(1922, 500, 3, 0)
				}
				if s.active != "srv" {
					t.Error("it crossed with two short pushes")
				}
			})
		})
	}
}

func TestWithNoWaitTheFirstPushCrosses(t *testing.T) {
	s, _ := beside(t)
	s.opts.Rules.EdgeDelay = 0
	s.moveAtHome(platform.Event{Kind: platform.MouseMove, Pos: geom.Point{X: 1920, Y: 500}, DX: 1})
	if s.active != "note" {
		t.Error("it did not cross")
	}
}

func TestAMoveFromBeforeTheReturnDoesNotCrossAgain(t *testing.T) {
	s, _ := beside(t)
	s.opts.Rules = Rules{}
	s.layout.Move("note", geom.Rect{X: -1920, Y: 0, W: 1920, H: 1080}, "srv")
	s.onMove(platform.Event{Kind: platform.MouseMove, DX: -30, Away: true})
	if s.active != "srv" {
		t.Fatal("a move without a position took the pointer to the machine on the left")
	}
	s.onMove(platform.Event{Kind: platform.MouseMove, Pos: geom.Point{X: 0, Y: 500}, DX: -30})
	if s.active != "note" {
		t.Error("a move at the edge should cross")
	}
}
