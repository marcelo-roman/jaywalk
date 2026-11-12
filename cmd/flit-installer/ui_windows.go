//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type wizard struct {
	hwnd        windows.Handle
	dest        string
	status      windows.Handle
	install     windows.Handle
	closeButton windows.Handle
	font        windows.Handle
	scale       float64
	ready       bool
}

func (a *wizard) px(v int) uintptr { return uintptr(int32(float64(v) * a.scale)) }

func (a *wizard) assemble() {
	if dpi, _, _ := procGetDpiForWindow.Call(uintptr(a.hwnd)); dpi > 0 {
		a.scale = float64(dpi) / 96
	}
	f, _, _ := procCreateFont.Call(uintptr(-int32(12*a.scale)), 0, 0, 0, fwNormal, 0, 0, 0,
		defaultCharSet, 0, 0, 0, 0, uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	a.font = windows.Handle(f)

	var r rect
	procGetWindowRect.Call(uintptr(a.hwnd), uintptr(unsafe.Pointer(&r)))
	procMoveWindow.Call(uintptr(a.hwnd), uintptr(r.Left), uintptr(r.Top),
		a.px(620), a.px(380), 1)

	a.text("flit shares one keyboard and mouse across several machines.", 20, 20, 560, 20)
	a.text("This installer copies the program here, creates the shortcuts", 20, 48, 560, 20)
	a.text("and has flit start together with Windows.", 20, 68, 560, 20)
	a.text("Version:  "+version, 20, 104, 560, 20)
	a.text("Target:   "+a.dest, 20, 124, 560, 20)
	a.text("After installing, flit opens by itself. Its window is where you say", 20, 156, 560, 20)
	a.text("whether this machine sends or receives, and where it sits on the desk.", 20, 176, 560, 20)

	a.status = a.control("STATIC", "", ssLeft, 20, 212, 560, 22, 0)
	a.install = a.control("BUTTON", "Install", bsDefPush|wsTabStop, 20, 250, 150, 34, idInstall)
	a.closeButton = a.control("BUTTON", "Close", bsPushButton|wsTabStop, 180, 250, 120, 34, idClose)
}

func (a *wizard) text(s string, x, y, w, h int) {
	a.control("STATIC", s, ssLeft, x, y, w, h, 0)
}

func (a *wizard) control(class, text string, style uintptr, x, y, w, h, id int) windows.Handle {
	hwnd, _, _ := procCreateWindowEx.Call(0,
		uintptr(unsafe.Pointer(utf16(class))),
		uintptr(unsafe.Pointer(utf16(text))),
		wsChild|wsVisible|style,
		a.px(x), a.px(y), a.px(w), a.px(h),
		uintptr(a.hwnd), uintptr(id), 0, 0)
	procSendMessage.Call(hwnd, wmSetFont, uintptr(a.font), 1)
	return windows.Handle(hwnd)
}

func (a *wizard) says(s string) { setText(a.status, s) }

func (a *wizard) installNow() {
	procEnableWindow.Call(uintptr(a.install), 0)
	a.says("Installing...")
	if err := install(a.dest); err != nil {
		note("FAILED: " + err.Error())
		a.says("That did not work.")
		box("That did not work:\n\n" + err.Error())
		procEnableWindow.Call(uintptr(a.install), 1)
		return
	}
	note("installed at " + a.dest)
	a.ready = true
	a.says("Installed. flit is open and in the notification area.")
	setText(a.install, "Open flit")
	procEnableWindow.Call(uintptr(a.install), 1)
	a.openFlit()
}

func (a *wizard) openFlit() {
	cmd := exec.Command(filepath.Join(a.dest, "flit.exe"))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Start()
}

func note(line string) {
	self, err := os.Executable()
	if err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(filepath.Dir(self), "install.log"),
		os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s  %s  %s\r\n", time.Now().Format("2006-01-02 15:04:05"), os.Getenv("USERNAME"), line)
}

func box(text string) {
	procMessageBox.Call(0,
		uintptr(unsafe.Pointer(utf16(text))),
		uintptr(unsafe.Pointer(utf16("flit"))), 0x40)
}
