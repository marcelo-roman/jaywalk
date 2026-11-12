//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows"
)

func init() {
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	const attachParentProcess = ^uintptr(0)
	if r, _, _ := kernel32.NewProc("AttachConsole").Call(attachParentProcess); r == 0 {
		return
	}
	adopt(&os.Stdout, windows.STD_OUTPUT_HANDLE, "CONOUT$", windows.GENERIC_WRITE)
	adopt(&os.Stderr, windows.STD_ERROR_HANDLE, "CONOUT$", windows.GENERIC_WRITE)
	adopt(&os.Stdin, windows.STD_INPUT_HANDLE, "CONIN$", windows.GENERIC_READ)
}

func adopt(file **os.File, which uint32, name string, access uint32) {
	if h, err := windows.GetStdHandle(which); err == nil && h != 0 && h != windows.InvalidHandle {
		return
	}
	h, err := windows.CreateFile(windows.StringToUTF16Ptr(name),
		access, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil,
		windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return
	}
	windows.SetStdHandle(which, h)
	*file = os.NewFile(uintptr(h), name)
}
