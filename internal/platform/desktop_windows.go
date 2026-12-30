//go:build windows

package platform

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procOpenInputDesktop = user32.NewProc("OpenInputDesktop")
	procSetThreadDesktop = user32.NewProc("SetThreadDesktop")
	procCloseDesktop     = user32.NewProc("CloseDesktop")
	procGetThreadDesktop = user32.NewProc("GetThreadDesktop")
	procGetUserObjectInf = user32.NewProc("GetUserObjectInformationW")
	procGetCurrentThread = kernel32.NewProc("GetCurrentThreadId")
)

const (
	uoiName            = 2
	desktopAllAccess   = 0x000F01FF
	dfAllowOtherAccess = 0x0001
)

func inputDesktop() (windows.Handle, string) {
	h, _, _ := procOpenInputDesktop.Call(dfAllowOtherAccess, 0, desktopAllAccess)
	if h == 0 {
		return 0, ""
	}
	return windows.Handle(h), desktopName(windows.Handle(h))
}

func desktopName(h windows.Handle) string {
	var buf [256]uint16
	var needs uint32
	procGetUserObjectInf.Call(uintptr(h), uoiName,
		uintptr(unsafe.Pointer(&buf[0])), unsafe.Sizeof(buf), uintptr(unsafe.Pointer(&needs)))
	return windows.UTF16ToString(buf[:])
}

func threadDesktop() string {
	id, _, _ := procGetCurrentThread.Call()
	h, _, _ := procGetThreadDesktop.Call(id)
	if h == 0 {
		return ""
	}
	return desktopName(windows.Handle(h))
}

func followInput(current string) (string, bool) {
	h, name := inputDesktop()
	if h == 0 || name == "" || name == current {
		if h != 0 {
			procCloseDesktop.Call(uintptr(h))
		}
		return current, false
	}
	if r, _, _ := procSetThreadDesktop.Call(uintptr(h)); r == 0 {
		procCloseDesktop.Call(uintptr(h))
		return current, false
	}

	return name, true
}
