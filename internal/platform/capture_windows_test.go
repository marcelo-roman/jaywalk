//go:build windows

package platform

import (
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/geom"
)

func TestAMoveCountedFromTheAnchorDoesNotTakeThePointerThatCameBack(t *testing.T) {
	now := time.Now()
	anchor, edge := point{X: 800, Y: 450}, point{X: 9, Y: 410}
	placed := landing{at: edge, placed: true, until: now.Add(settleTime)}
	for _, c := range []struct {
		name   string
		landed landing
		move   point
		at     time.Time
		stray  bool
	}{
		{"counted from the anchor", placed, point{X: 815, Y: 448}, now, true},
		{"counted from the edge", placed, point{X: 24, Y: 408}, now, false},
		{"before the pointer is placed", landing{until: now.Add(settleTime)}, point{X: 815, Y: 448}, now, true},
		{"after the time to settle", placed, point{X: 815, Y: 448}, now.Add(settleTime + time.Millisecond), false},
		{"placed on the anchor", landing{at: anchor, placed: true, until: now.Add(settleTime)}, point{X: 815, Y: 448}, now, false},
	} {
		if got := c.landed.strayed(c.move, anchor, c.at); got != c.stray {
			t.Errorf("%s: strayed is %v, want %v", c.name, got, c.stray)
		}
	}
}

func TestThePointerIsPutBackWhenItWasCentredWhileItLanded(t *testing.T) {
	before := getCursorPos()
	defer setCursorPos(before.X, before.Y)
	c := &winCapture{anchor: point{X: 400, Y: 300}}
	c.grabbed.Store(true)
	c.Grab(false)
	c.Warp(geom.Point{X: 9, Y: 210})
	if got := getCursorPos(); got != (point{X: 9, Y: 210}) {
		t.Skipf("the pointer cannot be moved here: it is at %v", got)
	}
	setCursorPos(c.anchor.X, c.anchor.Y)

	c.setGrab(false)

	if got := getCursorPos(); got != (point{X: 9, Y: 210}) {
		t.Errorf("the pointer is at %v, want the place where it landed", got)
	}
}
