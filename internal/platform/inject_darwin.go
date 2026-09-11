//go:build darwin && cgo

package platform

/*
#include "mac.h"
*/
import "C"

import (
	"time"

	"flit/internal/geom"
	"flit/internal/hid"
)

// doubleClickWindow is how close two clicks must be for macOS to treat the
// second one as a double click.
const doubleClickWindow = 400 * time.Millisecond

type macInjector struct {
	pos     geom.Point
	keys    map[hid.Usage]bool
	buttons map[uint8]bool
	flags   uint64

	lastClick  time.Time
	lastButton uint8
	clicks     int

	accX, accY int32
}

func newInjector() (Injector, error) {
	if !Trusted(Interactive()) {
		return nil, notTrusted()
	}
	return &macInjector{
		pos:     cursorPos(),
		keys:    map[hid.Usage]bool{},
		buttons: map[uint8]bool{},
	}, nil
}

func (i *macInjector) Bounds() geom.Rect { return desktopBounds() }

func (i *macInjector) Move(p geom.Point) {
	i.pos = p
	drag := 0
	for _, b := range []uint8{ButtonLeft, ButtonMiddle, ButtonRight} {
		if i.buttons[b] {
			drag = int(b)
			break
		}
	}
	C.flit_post_move(C.double(p.X), C.double(p.Y), C.int(drag), C.uint64_t(i.flags))
}

// MoveBy on macOS has to place the pointer by hand: a posted event carries a
// place, not a push, so the system curve is applied to the numbers before they
// get here rather than after.
func (i *macInjector) MoveBy(dx, dy int32) {
	p := cursorPos()
	i.Move(geom.Point{X: p.X + dx, Y: p.Y + dy})
}

func (i *macInjector) Cursor() geom.Point { return cursorPos() }

func (i *macInjector) Button(b uint8, down bool) {
	if down {
		now := time.Now()
		if b == i.lastButton && now.Sub(i.lastClick) < doubleClickWindow {
			i.clicks++
		} else {
			i.clicks = 1
		}
		i.lastClick, i.lastButton = now, b
		i.buttons[b] = true
	} else {
		delete(i.buttons, b)
	}
	C.flit_post_button(C.int(b), cbool(down), C.double(i.pos.X), C.double(i.pos.Y),
		C.int(i.clicks), C.uint64_t(i.flags))
}

// Wheel keeps the leftovers of a partial notch, so a precision mouse or a
// trackpad on the other side does not scroll in jumps.
func (i *macInjector) Wheel(dx, dy int32) {
	i.accX += dx
	i.accY += dy
	nx, ny := i.accX/WheelNotch, i.accY/WheelNotch
	i.accX -= nx * WheelNotch
	i.accY -= ny * WheelNotch
	if nx != 0 || ny != 0 {
		C.flit_post_scroll(C.int32_t(ny), C.int32_t(nx))
	}
}

func (i *macInjector) Key(u hid.Usage, down bool) {
	code, ok := hid.ToVirtualKey(u)
	if !ok {
		return
	}
	if mask, isMod := modifierMasks[u]; isMod {
		if down {
			i.flags |= mask
		} else {
			i.flags &^= mask
		}
		i.flags = withGroupFlags(i.flags)
	}
	if down {
		i.keys[u] = true
	} else {
		delete(i.keys, u)
	}
	C.flit_post_key(C.uint16_t(code), cbool(down), C.uint64_t(i.flags))
}

// withGroupFlags adds the coarse "some shift is down" bits macOS expects
// alongside the per side ones.
func withGroupFlags(f uint64) uint64 {
	const (
		flagShift = 0x00020000
		flagCtrl  = 0x00040000
		flagAlt   = 0x00080000
		flagMeta  = 0x00100000
	)
	f &^= flagShift | flagCtrl | flagAlt | flagMeta
	if f&(maskLeftShift|maskRightShift) != 0 {
		f |= flagShift
	}
	if f&(maskLeftCtrl|maskRightCtrl) != 0 {
		f |= flagCtrl
	}
	if f&(maskLeftAlt|maskRightAlt) != 0 {
		f |= flagAlt
	}
	if f&(maskLeftMeta|maskRightMeta) != 0 {
		f |= flagMeta
	}
	return f
}

func (i *macInjector) Reset() {
	for u := range i.keys {
		i.Key(u, false)
	}
	for b := range i.buttons {
		i.Button(b, false)
	}
	i.flags = 0
}

func (i *macInjector) Close() error {
	i.Reset()
	return nil
}
