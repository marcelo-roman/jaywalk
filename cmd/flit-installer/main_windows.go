//go:build windows

package main

import (
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

var version = "dev"

var app = &wizard{scale: 1}

func main() {
	profile := os.Getenv("USERPROFILE")
	if profile == "" {
		box("This is a Windows installer.")
		return
	}
	app.dest = filepath.Join(profile, "flit")

	for _, a := range os.Args[1:] {
		if a == "-quiet" || a == "/S" {
			note("silent install, version " + version)
			if err := install(app.dest); err != nil {
				note("FAILED: " + err.Error())
				os.Exit(1)
			}
			note("installed at " + app.dest)
			app.openFlit()
			return
		}
	}

	inst, _, _ := procGetModuleHandle.Call(0)
	cursor, _, _ := procLoadCursor.Call(0, idcArrow)
	background, _, _ := procGetSysColorBrush.Call(colorBtnFace)
	class := utf16("flitInstalador")
	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   wndProc,
		hInstance:     windows.Handle(inst),
		hCursor:       windows.Handle(cursor),
		hbrBackground: windows.Handle(background),
		lpszClassName: class,
	}
	procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, _ := procCreateWindowEx.Call(0,
		uintptr(unsafe.Pointer(class)),
		uintptr(unsafe.Pointer(utf16("Install o flit "+version))),
		wsFixed|wsVisible,
		0x80000000, 0x80000000, 620, 380,
		0, 0, inst, 0)
	if hwnd == 0 {
		box("Cannot open the installer window.")
		return
	}
	app.hwnd = windows.Handle(hwnd)
	procShowWindow.Call(hwnd, swShow)
	procUpdateWindow.Call(hwnd)

	var m msg
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

var wndProc = windows.NewCallback(func(hwnd windows.Handle, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmCreate:
		app.hwnd = hwnd
		app.assemble()
		return 0
	case wmCommand:
		switch loWord(wParam) {
		case idInstall:
			if app.ready {
				app.openFlit()
				procDestroyWindow.Call(uintptr(hwnd))
				return 0
			}
			app.installNow()
		case idClose:
			procDestroyWindow.Call(uintptr(hwnd))
		}
		return 0
	case wmClose:
		procDestroyWindow.Call(uintptr(hwnd))
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(uintptr(hwnd), uintptr(message), wParam, lParam)
	return r
})
