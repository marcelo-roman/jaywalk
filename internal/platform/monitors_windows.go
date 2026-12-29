//go:build windows

package platform

import (
	"github.com/marcelo-roman/pointerdeck/internal/geom"
	"golang.org/x/sys/windows"
)

var procEnumDisplayMonitors = user32.NewProc("EnumDisplayMonitors")

type rectWin struct{ Left, Top, Right, Bottom int32 }

func monitors() []geom.Rect {
	var matches []geom.Rect
	cb := windows.NewCallback(func(hMonitor, hdc windows.Handle, r *rectWin, _ uintptr) uintptr {
		matches = append(matches, geom.Rect{
			X: r.Left, Y: r.Top, W: r.Right - r.Left, H: r.Bottom - r.Top,
		})
		return 1
	})
	procEnumDisplayMonitors.Call(0, 0, cb, 0)
	if len(matches) == 0 {
		matches = append(matches, virtualScreen())
	}
	return matches
}
