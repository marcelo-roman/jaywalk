package platform

import (
	"context"
	"os"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
)

func Interactive() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

type Kind uint8

const (
	MouseMove Kind = iota + 1
	MouseButton
	MouseWheel
	KeyStroke
)

const (
	ButtonLeft   uint8 = 1
	ButtonMiddle uint8 = 2
	ButtonRight  uint8 = 3
	ButtonX1     uint8 = 4
	ButtonX2     uint8 = 5
)

const WheelNotch = 120

type Event struct {
	Kind Kind

	Pos geom.Point

	DX, DY int32
	Away   bool

	Button uint8
	Down   bool

	WheelX, WheelY int32

	Usage hid.Usage
	Text  string
	Dead  bool
}

type Capture interface {
	Run(ctx context.Context, events chan<- Event) error

	Bounds() geom.Rect

	Cursor() geom.Point

	Warp(p geom.Point)

	Grab(on bool)
	Close() error
}

type Counted interface {
	Seen() uint64
	Dropped() uint64
}

type Viewer interface {
	Monitors() []geom.Rect
}

type Reader interface {
	ReadAs(layout string)
}

type Locks uint8

const (
	CapsLock Locks = 1 << iota
	NumLock
	ScrollLock
)

func LockOf(u hid.Usage) Locks {
	switch u {
	case hid.CapsLock:
		return CapsLock
	case hid.NumLock:
		return NumLock
	case hid.ScrollLock:
		return ScrollLock
	}
	return 0
}

type Locker interface {
	Locks() Locks
	SetLocks(Locks)
}

type Announcer interface {
	Explain(func(string, ...any))
}

type Injector interface {
	Bounds() geom.Rect
	Move(p geom.Point)

	MoveBy(dx, dy int32) geom.Point

	Cursor() geom.Point
	Button(b uint8, down bool)
	Wheel(dx, dy int32)
	Key(u hid.Usage, down bool)

	Reset()
	Close() error
}

type Typist interface {
	Keyboard() string
	Produces(u hid.Usage, mods hid.Modifier) (text string, dead bool)
	Locate(text string) (hid.Usage, bool)
	Type(text string)
}
