//go:build windows

package platform

import (
	"unsafe"

	"github.com/marcelo-roman/pointerdeck/internal/geom"
)

var (
	procGetClipCursor = user32.NewProc("GetClipCursor")
	procClipCursor    = user32.NewProc("ClipCursor")
)

func Confinement() (geom.Rect, bool) {
	var r rectWin
	if ok, _, _ := procGetClipCursor.Call(uintptr(unsafe.Pointer(&r))); ok == 0 {
		return geom.Rect{}, false
	}
	box := geom.Rect{X: r.Left, Y: r.Top, W: r.Right - r.Left, H: r.Bottom - r.Top}
	return box, box != virtualScreen()
}

func Release() { procClipCursor.Call(0) }
