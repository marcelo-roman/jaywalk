//go:build windows

package platform

import (
	"unsafe"

	"flit/internal/geom"
)

var (
	procGetClipCursor = user32.NewProc("GetClipCursor")
	procClipCursor    = user32.NewProc("ClipCursor")
)

// Confinamento reports the box the pointer is being kept inside, and whether
// anything is keeping it at all. Another program holding the pointer in an
// old, stale box is invisible from the outside: every call to move the pointer
// succeeds and nothing happens, which looks exactly like a broken injector.
func Confinamento() (geom.Rect, bool) {
	var r rectWin
	if ok, _, _ := procGetClipCursor.Call(uintptr(unsafe.Pointer(&r))); ok == 0 {
		return geom.Rect{}, false
	}
	caixa := geom.Rect{X: r.Left, Y: r.Top, W: r.Right - r.Left, H: r.Bottom - r.Top}
	return caixa, caixa != virtualScreen()
}

// Soltar releases any box the pointer is being kept inside. A program that has
// just been handed the pointer needs it free; one that left a box behind when
// it died has no say in the matter.
func Soltar() { procClipCursor.Call(0) }
