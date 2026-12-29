//go:build windows

package gui

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/marcelo-roman/pointerdeck/internal/setup"
	"golang.org/x/sys/windows"
)

const (
	wsWindow  = 0x00CF0000
	idAppIcon = 1

	idStatus = 101 + iota
	idWarning
	idHint
)

const wmUpdated = wmApp + 1

var (
	openMu sync.Mutex
	isOpen *window
)

type window struct {
	hwnd   windows.Handle
	path   string
	st     *setup.State
	onSave func()

	state, warning, hint windows.Handle
	font, titleFont      windows.Handle
	scale                float64
	grade                rect

	dragging      string
	cursor        point
	clientScreens []setup.Screen
}

func open(ctx context.Context, configPath string, onSave func()) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	openMu.Lock()
	if isOpen != nil {
		hwnd := isOpen.hwnd
		openMu.Unlock()
		procSetForeground.Call(uintptr(hwnd))
		return nil
	}
	st, err := setup.Load(configPath)
	if err != nil {
		openMu.Unlock()
		return err
	}
	j := &window{path: configPath, st: st, scale: 1, onSave: onSave}
	isOpen = j
	openMu.Unlock()
	defer func() {
		openMu.Lock()
		isOpen = nil
		openMu.Unlock()
	}()

	inst, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	cursor, _, _ := procLoadCursor.Call(0, idcArrow)
	icon, _, _ := procLoadIcon.Call(inst, idAppIcon)
	background, _, _ := procGetSysColorBrush.Call(colorBtnFace)
	class := utf16("pointerdeckConfig")
	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   wndProc,
		hInstance:     windows.Handle(inst),
		hIcon:         windows.Handle(icon),
		hCursor:       windows.Handle(cursor),
		hbrBackground: windows.Handle(background),
		lpszClassName: class,
	}
	procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, err2 := procCreateWindowEx.Call(0,
		uintptr(unsafe.Pointer(class)),
		uintptr(unsafe.Pointer(utf16(title(st)))),
		wsWindow|wsVisible,
		0x80000000, 0x80000000, 760, 600,
		0, 0, inst, 0)
	if hwnd == 0 {
		return fmt.Errorf("cannot open the window: %w", err2)
	}
	j.hwnd = windows.Handle(hwnd)

	stop := make(chan struct{})
	defer close(stop)
	go func() {
		select {
		case <-ctx.Done():
			procPostMessage.Call(hwnd, wmClose, 0, 0)
		case <-stop:
		}
	}()

	procShowWindow.Call(hwnd, swShow)
	procUpdateWindow.Call(hwnd)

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

func title(st *setup.State) string {
	role := "client"
	if st.Server() {
		role = "server"
	}
	return fmt.Sprintf("Pointerdeck %s — %s %s", Version, role, st.Name)
}

var wndProc = windows.NewCallback(func(hwnd windows.Handle, message uint32, wParam, lParam uintptr) uintptr {
	j := isOpen
	if j == nil {
		r, _, _ := procDefWindowProc.Call(uintptr(hwnd), uintptr(message), wParam, lParam)
		return r
	}
	switch message {
	case wmCreate:
		j.hwnd = hwnd
		j.assemble()
		return 0
	case wmTimer:
		j.refresh()
		return 0
	case wmSize:
		j.place()
		procInvalidateRect.Call(uintptr(hwnd), 0, 1)
		return 0
	case wmGetMinMaxInfo:
		mm := (*minMaxInfo)(unsafe.Pointer(lParam))
		mm.ptMinTrackSize = point{int32(620 * j.scale), int32(440 * j.scale)}
		return 0
	case wmPaint:
		j.paint()
		return 0
	case wmLButtonDown:
		j.take(point{loWord(lParam), hiWord(lParam)})
		return 0
	case wmMouseMove:
		if j.dragging != "" {
			j.cursor = point{loWord(lParam), hiWord(lParam)}
			procInvalidateRect.Call(uintptr(hwnd), 0, 0)
		}
		return 0
	case wmLButtonUp:
		j.release(point{loWord(lParam), hiWord(lParam)})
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

func (j *window) px(v int) int32 { return int32(float64(v) * j.scale) }

func (j *window) assemble() {
	if dpi, _, _ := procGetDpiForWindow.Call(uintptr(j.hwnd)); dpi > 0 {
		j.scale = float64(dpi) / 96
	}
	font := func(peso uintptr, size int) windows.Handle {
		h, _, _ := procCreateFont.Call(uintptr(-int32(float64(size)*j.scale)), 0, 0, 0, peso, 0, 0, 0,
			defaultCharSet, 0, 0, 0, 0, uintptr(unsafe.Pointer(utf16("Segoe UI"))))
		return windows.Handle(h)
	}
	j.font = font(fwNormal, 12)
	j.titleFont = font(fwSemibold, 15)

	j.state = j.control("STATIC", "", ssLeft, idStatus, j.titleFont)
	j.warning = j.control("STATIC", "", ssLeft, idWarning, j.font)
	j.hint = j.control("STATIC", "", ssLeft, idHint, j.font)

	var r rect
	procGetWindowRect.Call(uintptr(j.hwnd), uintptr(unsafe.Pointer(&r)))
	procMoveWindow.Call(uintptr(j.hwnd), uintptr(r.Left), uintptr(r.Top),
		uintptr(j.px(760)), uintptr(j.px(600)), 1)

	if j.st.Server() {
		setText(j.hint, "Drag the screens into the positions they have on your desk.")
	} else {
		setText(j.hint, "The arrangement is decided on the server.")
	}
	j.place()
	j.refresh()
	procSetTimer.Call(uintptr(j.hwnd), 1, 1000, 0)
}

func sameScreens(a, b []setup.Screen) bool {
	if len(a) != len(b) {
		return false
	}
	em := func(list []setup.Screen, t setup.Screen) bool {
		for _, e := range list {
			if e == t {
				return true
			}
		}
		return false
	}
	for _, t := range a {
		if !em(b, t) {
			return false
		}
	}
	return true
}

func (j *window) control(class, text string, style uintptr, id int, f windows.Handle) windows.Handle {
	hwnd, _, _ := procCreateWindowEx.Call(0,
		uintptr(unsafe.Pointer(utf16(class))),
		uintptr(unsafe.Pointer(utf16(text))),
		wsChild|wsVisible|style,
		0, 0, 0, 0,
		uintptr(j.hwnd), uintptr(id), 0, 0)
	procSendMessage.Call(hwnd, wmSetFont, uintptr(f), 1)
	return windows.Handle(hwnd)
}

func (j *window) place() {
	if j.state == 0 {
		return
	}
	var r rect
	procGetClientRect.Call(uintptr(j.hwnd), uintptr(unsafe.Pointer(&r)))
	W, H := r.Right, r.Bottom
	m := j.px(18)
	put := func(h windows.Handle, x, y, w, alt int32) {
		procMoveWindow.Call(uintptr(h), uintptr(x), uintptr(y), uintptr(w), uintptr(alt), 1)
	}
	put(j.state, m, j.px(16), W-2*m, j.px(24))
	put(j.warning, m, j.px(44), W-2*m, j.px(20))
	put(j.hint, m, H-m-j.px(18), W-2*m, j.px(18))
	j.grade = rect{m, j.px(74), W - m, H - m - j.px(28)}
	if j.grade.Bottom < j.grade.Top+j.px(80) {
		j.grade.Bottom = j.grade.Top + j.px(80)
	}
}

func (j *window) refresh() {
	setText(j.state, State())
	setText(j.warning, Warning())

	if !j.st.Server() {
		antes := len(j.clientScreens)
		j.clientScreens = setup.OfText(Arrangement(), j.st.Name)
		if len(j.clientScreens) != antes {
			procInvalidateRect.Call(uintptr(j.hwnd), 0, 1)
		}
		return
	}
	if j.dragging != "" {
		return
	}
	fresh, err := setup.Load(j.path)
	if err != nil {
		return
	}

	if !sameScreens(j.st.Screens, fresh.Screens) {
		j.st.Screens = fresh.Screens
		procInvalidateRect.Call(uintptr(j.hwnd), 0, 1)
	}
}

func (j *window) persist() {
	if err := setup.Save(j.path, *j.st); err != nil {
		setText(j.warning, "cannot save: "+err.Error())
		return
	}
	if j.onSave != nil {
		j.onSave()
	}
}

func (j *window) failure(text string) {
	procMessageBox.Call(uintptr(j.hwnd),
		uintptr(unsafe.Pointer(utf16(text))),
		uintptr(unsafe.Pointer(utf16("Pointerdeck"))), mbIconError)
}
