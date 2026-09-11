//go:build windows

package tray

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procRegisterClassEx     = user32.NewProc("RegisterClassExW")
	procCreateWindowEx      = user32.NewProc("CreateWindowExW")
	procDestroyWindow       = user32.NewProc("DestroyWindow")
	procDefWindowProc       = user32.NewProc("DefWindowProcW")
	procGetMessage          = user32.NewProc("GetMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessage     = user32.NewProc("DispatchMessageW")
	procPostMessage         = user32.NewProc("PostMessageW")
	procPostQuitMessage     = user32.NewProc("PostQuitMessage")
	procLoadIcon            = user32.NewProc("LoadIconW")
	procCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	procAppendMenu          = user32.NewProc("AppendMenuW")
	procTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	procDestroyMenu         = user32.NewProc("DestroyMenu")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procGetCursorPos        = user32.NewProc("GetCursorPos")
	procShellNotifyIcon     = shell32.NewProc("Shell_NotifyIconW")
	procFindWindow          = user32.NewProc("FindWindowW")
	procGetModuleHandle     = kernel32.NewProc("GetModuleHandleW")
)

const (
	wmDestroy   = 0x0002
	wmCommand   = 0x0111
	wmRButtonUp = 0x0205
	wmLButtonUp = 0x0202
	wmTrayIcon  = 0x8004
	wmAppClose  = 0x8005
	wmMostrar   = 0x8006

	nimAdd    = 0x0
	nimDelete = 0x2

	nifMessage = 0x01
	nifIcon    = 0x02
	nifTip     = 0x04

	idiApplication = 32512
	mfString       = 0x0000
	tpmRightButton = 0x0002

	mfSeparator = 0x0800

	// idQuit is last so the extra items can count up from one.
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
	icon  notifyIconData
	items []Item
}

func run(ctx context.Context, tip string, items []Item) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	current.items = items

	inst, _, _ := procGetModuleHandle.Call(0)
	class := windows.StringToUTF16Ptr("flitTray")
	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   wndProc,
		hInstance:     windows.Handle(inst),
		lpszClassName: class,
	}
	// Ja registrada e o caso normal da segunda vez: o registro vale para o
	// processo inteiro e sobrevive a janela que o usou.
	if r, _, err := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 && !jaRegistrada(err) {
		return fmt.Errorf("tray: cannot register the window class: %w", err)
	}
	hwnd, _, err := procCreateWindowEx.Call(0,
		uintptr(unsafe.Pointer(class)),
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("flit"))),
		0, 0, 0, 0, 0, 0, 0, inst, 0)
	if hwnd == 0 {
		return fmt.Errorf("tray: cannot create the window: %w", err)
	}
	current.hwnd = windows.Handle(hwnd)
	defer procDestroyWindow.Call(hwnd)

	icon, _, _ := procLoadIcon.Call(0, idiApplication)
	current.icon = notifyIconData{
		cbSize:           uint32(unsafe.Sizeof(notifyIconData{})),
		hWnd:             windows.Handle(hwnd),
		uID:              1,
		uFlags:           nifMessage | nifIcon | nifTip,
		uCallbackMessage: wmTrayIcon,
		hIcon:            windows.Handle(icon),
	}
	copy(current.icon.szTip[:len(current.icon.szTip)-1], windows.StringToUTF16(tip))

	if r, _, err := procShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&current.icon))); r == 0 {
		return fmt.Errorf("tray: the notification area refused the icon: %w", err)
	}
	defer procShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&current.icon)))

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

var wndProc = windows.NewCallback(func(hwnd windows.Handle, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmTrayIcon:
		if lParam == wmRButtonUp || lParam == wmLButtonUp {
			showMenu(hwnd)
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
	case wmMostrar:
		// Alguem tentou abrir um segundo flit: em vez de subir outro, este
		// mostra a janela de configuracao.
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

// showMenu puts a one item menu where the pointer is. The foreground call is
// what makes the menu close when the person clicks elsewhere.
func showMenu(hwnd windows.Handle) {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)
	for i, item := range current.items {
		procAppendMenu.Call(menu, mfString, uintptr(idFirstItem+i),
			uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(item.Label))))
	}
	if len(current.items) > 0 {
		procAppendMenu.Call(menu, mfSeparator, 0, 0)
	}
	procAppendMenu.Call(menu, mfString, idQuit,
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("Sair do flit"))))

	var p point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	procSetForegroundWindow.Call(uintptr(hwnd))
	procTrackPopupMenu.Call(menu, tpmRightButton, uintptr(p.X), uintptr(p.Y), 0, uintptr(hwnd), 0)
}

// JaExiste reports whether another flit is already running here, and asks it to
// show its window. One program, one icon.
func JaExiste() bool {
	hwnd := aOutra()
	if hwnd == 0 {
		return false
	}
	procPostMessage.Call(hwnd, wmMostrar, 0, 0)
	return true
}

// PedirSaida asks the flit already running to stand down, and waits for it to
// go. It is how a shortcut that names a different configuration takes over
// without anybody having to quit the old one by hand.
func PedirSaida(limite time.Duration) {
	hwnd := aOutra()
	if hwnd == 0 {
		return
	}
	procPostMessage.Call(hwnd, wmAppClose, 0, 0)
	fim := time.Now().Add(limite)
	for time.Now().Before(fim) {
		if aOutra() == 0 {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// jaRegistrada reports the one failure of RegisterClassEx that is not one.
func jaRegistrada(err error) bool {
	var errno syscall.Errno
	return errors.As(err, &errno) && errno == 1410 // ERROR_CLASS_ALREADY_EXISTS
}

func aOutra() uintptr {
	classe := windows.StringToUTF16Ptr("flitTray")
	hwnd, _, _ := procFindWindow.Call(uintptr(unsafe.Pointer(classe)), 0)
	return hwnd
}
