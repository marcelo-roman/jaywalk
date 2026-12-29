//go:build windows

package tray

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procRegisterClassEx       = user32.NewProc("RegisterClassExW")
	procCreateWindowEx        = user32.NewProc("CreateWindowExW")
	procDestroyWindow         = user32.NewProc("DestroyWindow")
	procDefWindowProc         = user32.NewProc("DefWindowProcW")
	procGetMessage            = user32.NewProc("GetMessageW")
	procTranslateMessage      = user32.NewProc("TranslateMessage")
	procDispatchMessage       = user32.NewProc("DispatchMessageW")
	procPostMessage           = user32.NewProc("PostMessageW")
	procPostQuitMessage       = user32.NewProc("PostQuitMessage")
	procLoadIcon              = user32.NewProc("LoadIconW")
	procLoadImage             = user32.NewProc("LoadImageW")
	procGetSystemMetrics      = user32.NewProc("GetSystemMetrics")
	procCreatePopupMenu       = user32.NewProc("CreatePopupMenu")
	procAppendMenu            = user32.NewProc("AppendMenuW")
	procTrackPopupMenu        = user32.NewProc("TrackPopupMenu")
	procDestroyMenu           = user32.NewProc("DestroyMenu")
	procSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
	procGetCursorPos          = user32.NewProc("GetCursorPos")
	procShellNotifyIcon       = shell32.NewProc("Shell_NotifyIconW")
	procRegisterWindowMessage = user32.NewProc("RegisterWindowMessageW")
	procFindWindow            = user32.NewProc("FindWindowW")
	procGetModuleHandle       = kernel32.NewProc("GetModuleHandleW")
)

const (
	wmDestroy   = 0x0002
	wmCommand   = 0x0111
	wmRButtonUp = 0x0205
	wmLButtonUp = 0x0202
	wmTrayIcon  = 0x8004
	wmAppClose  = 0x8005
	wmShow      = 0x8006

	nimAdd    = 0x0
	nimModify = 0x1
	nimDelete = 0x2

	ninBalloonClick = 0x0405
	niifUser        = 0x04
	niifLargeIcon   = 0x20
	niifQuiet       = 0x80

	nifMessage = 0x01
	nifIcon    = 0x02
	nifTip     = 0x04
	nifInfo    = 0x10

	idAppIcon      = 1
	idiApplication = 32512
	imageIcon      = 1
	smCxSmIcon     = 49
	mfString       = 0x0000
	tpmRightButton = 0x0002

	mfSeparator = 0x0800

	idFirstItem = 1
	idQuit      = 100
)

type point struct{ X, Y int32 }

type msg struct {
	hwnd     windows.Handle
	message  uint32
	wParam   uintptr
	lParam   uintptr
	time     uint32
	pt       point
	lPrivate uint32
}

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     windows.Handle
	hIcon         windows.Handle
	hCursor       windows.Handle
	hbrBackground windows.Handle
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       windows.Handle
}

type notifyIconData struct {
	cbSize           uint32
	hWnd             windows.Handle
	uID              uint32
	uFlags           uint32
	uCallbackMessage uint32
	hIcon            windows.Handle
	szTip            [128]uint16
	dwState          uint32
	dwStateMask      uint32
	szInfo           [256]uint16
	uVersion         uint32
	szInfoTitle      [64]uint16
	dwInfoFlags      uint32
	guidItem         windows.GUID
	hBalloonIcon     windows.Handle
}

var current struct {
	hwnd  windows.Handle
	items []Item

	mu   sync.Mutex
	icon notifyIconData
	live bool
	open func()
}

func write(to []uint16, text string) {
	clear(to)
	copy(to[:len(to)-1], windows.StringToUTF16(text))
}

func notify(message uintptr, icon notifyIconData) error {
	if r, _, err := procShellNotifyIcon.Call(message, uintptr(unsafe.Pointer(&icon))); r == 0 {
		return err
	}
	return nil
}

func retitle(text string) {
	current.mu.Lock()
	defer current.mu.Unlock()
	write(current.icon.szTip[:], text)
	if current.live {
		notify(nimModify, current.icon)
	}
}

func say(title, text string, open func()) {
	current.mu.Lock()
	defer current.mu.Unlock()
	if !current.live {
		return
	}
	current.open = open
	icon := current.icon
	icon.uFlags |= nifInfo
	icon.dwInfoFlags = niifUser | niifLargeIcon | niifQuiet
	write(icon.szInfoTitle[:], title)
	write(icon.szInfo[:], text)
	notify(nimModify, icon)
}

func show(icon notifyIconData, tip string) error {
	current.mu.Lock()
	defer current.mu.Unlock()
	if icon.szTip = current.icon.szTip; icon.szTip[0] == 0 {
		write(icon.szTip[:], tip)
	}
	current.icon = icon
	err := notify(nimAdd, icon)
	current.live = err == nil
	return err
}

func hide() {
	current.mu.Lock()
	defer current.mu.Unlock()
	current.live = false
	notify(nimDelete, current.icon)
}

func run(ctx context.Context, tip string, items []Item) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	current.items = items

	inst, _, _ := procGetModuleHandle.Call(0)
	class := windows.StringToUTF16Ptr("jaywalkTray")
	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   wndProc,
		hInstance:     windows.Handle(inst),
		lpszClassName: class,
	}

	if r, _, err := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 && !alreadyRegistered(err) {
		return fmt.Errorf("tray: cannot register the window class: %w", err)
	}
	hwnd, _, err := procCreateWindowEx.Call(0,
		uintptr(unsafe.Pointer(class)),
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("Jaywalk"))),
		0, 0, 0, 0, 0, 0, 0, inst, 0)
	if hwnd == 0 {
		return fmt.Errorf("tray: cannot create the window: %w", err)
	}
	current.hwnd = windows.Handle(hwnd)
	defer procDestroyWindow.Call(hwnd)

	icon := notifyIconData{
		cbSize:           uint32(unsafe.Sizeof(notifyIconData{})),
		hWnd:             windows.Handle(hwnd),
		uID:              1,
		uFlags:           nifMessage | nifIcon | nifTip,
		uCallbackMessage: wmTrayIcon,
		hIcon:            windows.Handle(smallIcon(inst)),
	}
	if err := show(icon, tip); err != nil {
		return fmt.Errorf("tray: the notification area refused the icon: %w", err)
	}
	defer hide()
	created, _, _ := procRegisterWindowMessage.Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("TaskbarCreated"))))
	taskbarCreated = uint32(created)

	stop := make(chan struct{})
	defer close(stop)
	go func() {
		select {
		case <-ctx.Done():
			procPostMessage.Call(hwnd, wmAppClose, 0, 0)
		case <-stop:
		}
	}()

	var m msg
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return nil
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

var taskbarCreated uint32

var wndProc = windows.NewCallback(func(hwnd windows.Handle, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case taskbarCreated:
		if message != 0 {
			current.mu.Lock()
			notify(nimAdd, current.icon)
			current.mu.Unlock()
		}
		return 0
	case wmTrayIcon:
		switch lParam {
		case wmRButtonUp:
			showMenu(hwnd)
		case wmLButtonUp:
			if len(current.items) > 0 {
				go current.items[0].Do()
			}
		case ninBalloonClick:
			current.mu.Lock()
			open := current.open
			current.mu.Unlock()
			if open != nil {
				go open()
			}
		}
		return 0
	case wmCommand:
		id := int(wParam & 0xFFFF)
		if id == idQuit {
			procPostQuitMessage.Call(0)
			return 0
		}
		if i := id - idFirstItem; i >= 0 && i < len(current.items) {
			go current.items[i].Do()
		}
		return 0
	case wmShow:

		if len(current.items) > 0 {
			go current.items[0].Do()
		}
		return 0
	case wmAppClose, wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(uintptr(hwnd), uintptr(message), wParam, lParam)
	return r
})

func smallIcon(inst uintptr) uintptr {
	size, _, _ := procGetSystemMetrics.Call(smCxSmIcon)
	if icon, _, _ := procLoadImage.Call(inst, idAppIcon, imageIcon, size, size, 0); icon != 0 {
		return icon
	}
	icon, _, _ := procLoadIcon.Call(0, idiApplication)
	return icon
}

func showMenu(hwnd windows.Handle) {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)
	for i, item := range current.items {
		if label := item.Label(); label != "" {
			procAppendMenu.Call(menu, mfString, uintptr(idFirstItem+i),
				uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(label))))
		}
	}
	if len(current.items) > 0 {
		procAppendMenu.Call(menu, mfSeparator, 0, 0)
	}
	procAppendMenu.Call(menu, mfString, idQuit,
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(i18n.Current().Quit))))

	var p point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	procSetForegroundWindow.Call(uintptr(hwnd))
	procTrackPopupMenu.Call(menu, tpmRightButton, uintptr(p.X), uintptr(p.Y), 0, uintptr(hwnd), 0)
}

func Running() bool { return theOther() != 0 }

func ShowOther() {
	if hwnd := theOther(); hwnd != 0 {
		procPostMessage.Call(hwnd, wmShow, 0, 0)
	}
}

func RequestQuit(limit time.Duration) {
	hwnd := theOther()
	if hwnd == 0 {
		return
	}
	procPostMessage.Call(hwnd, wmAppClose, 0, 0)
	end := time.Now().Add(limit)
	for time.Now().Before(end) {
		if theOther() == 0 {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func alreadyRegistered(err error) bool {
	var errno syscall.Errno
	return errors.As(err, &errno) && errno == 1410
}

func theOther() uintptr {
	class := windows.StringToUTF16Ptr("jaywalkTray")
	hwnd, _, _ := procFindWindow.Call(uintptr(unsafe.Pointer(class)), 0)
	return hwnd
}
