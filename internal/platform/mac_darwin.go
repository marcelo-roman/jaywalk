//go:build darwin && cgo

package platform

/*
#cgo LDFLAGS: -framework ApplicationServices -framework CoreFoundation
#include "mac.h"
*/
import "C"

import (
	"github.com/marcelo-roman/pointerdeck/internal/geom"
)

const (
	maskLeftCtrl   = 0x00000001
	maskLeftShift  = 0x00000002
	maskRightShift = 0x00000004
	maskLeftMeta   = 0x00000008
	maskRightMeta  = 0x00000010
	maskLeftAlt    = 0x00000020
	maskRightAlt   = 0x00000040
	maskRightCtrl  = 0x00002000
	maskCapsLock   = 0x00010000
)

func desktopBounds() geom.Rect {
	var x, y, w, h C.double
	C.pointerdeck_desktop(&x, &y, &w, &h)
	return geom.Rect{X: int32(x), Y: int32(y), W: int32(w), H: int32(h)}
}

func cursorPos() geom.Point {
	var x, y C.double
	C.pointerdeck_cursor(&x, &y)
	return geom.Point{X: int32(x), Y: int32(y)}
}

func warpCursor(p geom.Point) { C.pointerdeck_warp(C.double(p.X), C.double(p.Y)) }

func setGrabbed(on bool) { C.pointerdeck_grab(cbool(on)) }

func Trusted(prompt bool) bool { return C.pointerdeck_trusted(cbool(prompt)) != 0 }

func cbool(b bool) C.int {
	if b {
		return 1
	}
	return 0
}
