//go:build windows

package platform

import (
	"sync"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"golang.org/x/sys/windows"
)

var procEnumDisplayMonitors = user32.NewProc("EnumDisplayMonitors")

type rectWin struct{ Left, Top, Right, Bottom int32 }

var enumeration struct {
	sync.Mutex
	found []geom.Rect
}

var monitorCallback = windows.NewCallback(func(hMonitor, hdc windows.Handle, r *rectWin, _ uintptr) uintptr {
	enumeration.found = append(enumeration.found, geom.Rect{
		X: r.Left, Y: r.Top, W: r.Right - r.Left, H: r.Bottom - r.Top,
	})
	return 1
})

func monitors() []geom.Rect {
	enumeration.Lock()
	defer enumeration.Unlock()
	enumeration.found = nil
	procEnumDisplayMonitors.Call(0, 0, monitorCallback, 0)
	if len(enumeration.found) == 0 {
		return []geom.Rect{virtualScreen()}
	}
	return enumeration.found
}
