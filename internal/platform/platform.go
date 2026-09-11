// Package platform reads the real keyboard and mouse on the server, and
// replays them on the clients.
package platform

import (
	"context"
	"os"

	"flit/internal/geom"
	"flit/internal/hid"
)

// Interactive reports whether a person is watching this run. It decides
// whether the operating system should be asked for permission with a dialog
// or simply told no: a background agent that keeps popping a dialog it cannot
// answer is worse than one that writes a line in its log.
func Interactive() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

// Kind tags an input event.
type Kind uint8

const (
	MouseMove Kind = iota + 1
	MouseButton
	MouseWheel
	KeyStroke
)

// Mouse buttons, numbered the way the wire protocol does.
const (
	ButtonLeft   uint8 = 1
	ButtonMiddle uint8 = 2
	ButtonRight  uint8 = 3
	ButtonX1     uint8 = 4
	ButtonX2     uint8 = 5
)

// WheelNotch is the wheel delta of one detent, as Windows reports it.
const WheelNotch = 120

// Event is one thing the user did.
type Event struct {
	Kind Kind

	// Pos is where the pointer is on the local desktop. It is only meaningful
	// while the capture is not grabbing.
	Pos geom.Point
	// DX and DY are the motion since the previous event, and are the only
	// pointer information available while grabbing.
	DX, DY int32

	Button uint8
	Down   bool

	WheelX, WheelY int32

	Usage hid.Usage
}

// Capture watches the local keyboard and mouse.
//
// While grabbing it swallows every event so nothing reaches the local desktop,
// hides the local pointer and reports motion as deltas. While not grabbing it
// only observes, and reports the pointer position.
type Capture interface {
	// Run installs the hooks and pumps them until ctx is done. It must be the
	// only call driving the capture, and it blocks.
	Run(ctx context.Context, events chan<- Event) error
	// Bounds is the box around every local monitor.
	Bounds() geom.Rect
	// Cursor is where the local pointer is right now.
	Cursor() geom.Point
	// Warp puts the local pointer somewhere.
	Warp(p geom.Point)
	// Grab starts or stops swallowing local input.
	Grab(on bool)
	Close() error
}

// Contado is a capture that can say how much it handled, for measuring where
// a stutter comes from.
type Contado interface {
	Vistos() uint64
	Dropped() uint64
}

// Falante is a capture that can explain what it decided, before anybody is
// around to ask.
type Falante interface {
	Explique(func(string, ...any))
}

// Injector replays events on this machine.
type Injector interface {
	// Bounds is the box around every local monitor.
	Bounds() geom.Rect
	Move(p geom.Point)
	// MoveBy nudges the pointer, letting this machine apply its own pointer
	// speed to the movement instead of being told where to be.
	MoveBy(dx, dy int32)
	// Cursor is where the pointer ended up after that.
	Cursor() geom.Point
	Button(b uint8, down bool)
	Wheel(dx, dy int32)
	Key(u hid.Usage, down bool)
	// Reset releases everything the injector is holding down.
	Reset()
	Close() error
}
