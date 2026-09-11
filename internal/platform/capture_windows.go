//go:build windows

package platform

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync/atomic"
	"syscall"
	"unsafe"

	"flit/internal/geom"
	"flit/internal/hid"
	"golang.org/x/sys/windows"
)

const wmAppQuit = 0x8003

// recentreMargin is how far the real pointer may wander from the anchor before
// it is put back. Warping on every single event means a user32 call inside the
// hook a thousand times a second, which is felt as a stutter; warping only near
// the edges of the desktop costs nothing and the deltas stay exact either way.
const recentreMargin = 200

// active is the capture the hook callbacks belong to. Windows hands the hook
// no context of its own, and one process only ever has one capture.
var active atomic.Pointer[winCapture]

type winCapture struct {
	bounds  geom.Rect
	grabbed atomic.Bool

	events chan<- Event

	// Touched only from the hook thread.
	hwnd    windows.Handle
	anchor  point
	last    point
	overlay bool
	// cru diz se o movimento vem do dispositivo, sem a curva do sistema.
	cru bool

	aviso     func(string, ...any)
	hwndReady atomic.Uintptr
	dropped   atomic.Uint64
	vistos    atomic.Uint64
}

func newCapture() (Capture, error) {
	markDPIAware()
	c := &winCapture{bounds: virtualScreen()}
	if c.bounds.Empty() {
		return nil, fmt.Errorf("capture: windows reports an empty desktop")
	}
	return c, nil
}

func virtualScreen() geom.Rect {
	return geom.Rect{
		X: getSystemMetric(smXVirtualScreen),
		Y: getSystemMetric(smYVirtualScreen),
		W: getSystemMetric(smCXVirtualScreen),
		H: getSystemMetric(smCYVirtualScreen),
	}
}

func (c *winCapture) Bounds() geom.Rect { return c.bounds }

func (c *winCapture) Cursor() geom.Point {
	p := getCursorPos()
	return geom.Point{X: p.X, Y: p.Y}
}

func (c *winCapture) Warp(p geom.Point) { setCursorPos(p.X, p.Y) }

func (c *winCapture) Grab(on bool) {
	if c.grabbed.Swap(on) == on {
		return
	}
	if h := windows.Handle(c.hwndReady.Load()); h != 0 {
		var w uintptr
		if on {
			w = 1
		}
		procPostMessage.Call(uintptr(h), wmAppSetGrab, w, 0)
	}
}

func (c *winCapture) Close() error {
	if h := windows.Handle(c.hwndReady.Load()); h != 0 {
		procPostMessage.Call(uintptr(h), wmAppQuit, 0, 0)
	}
	return nil
}

func (c *winCapture) Run(ctx context.Context, events chan<- Event) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if !active.CompareAndSwap(nil, c) {
		return fmt.Errorf("capture: another capture is already running")
	}
	defer active.Store(nil)

	c.events = events
	c.last = getCursorPos()

	if err := c.createOverlay(); err != nil {
		return err
	}
	defer procDestroyWindow.Call(uintptr(c.hwnd))

	c.log("captura pronta", "movimento_cru", c.cru)

	mouseHook, _, err := procSetWindowsHookEx.Call(whMouseLL, mouseCallback, 0, 0)
	if mouseHook == 0 {
		return fmt.Errorf("capture: cannot install the mouse hook: %w", err)
	}
	defer procUnhookWindowsHookEx.Call(mouseHook)

	keyHook, _, err := procSetWindowsHookEx.Call(whKeyboardLL, keyCallback, 0, 0)
	if keyHook == 0 {
		return fmt.Errorf("capture: cannot install the keyboard hook: %w", err)
	}
	defer procUnhookWindowsHookEx.Call(keyHook)

	stop := make(chan struct{})
	defer close(stop)
	go func() {
		select {
		case <-ctx.Done():
			procPostMessage.Call(uintptr(c.hwnd), wmAppQuit, 0, 0)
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

// The overlay is a full desktop, almost transparent window shown only while
// grabbing. It exists to answer WM_SETCURSOR with no cursor at all, which is
// the only way to hide the pointer of a process that owns no window.
func (c *winCapture) createOverlay() error {
	inst, _, _ := procGetModuleHandle.Call(0)
	class := windows.StringToUTF16Ptr("flitOverlay")
	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   wndProcCallback,
		hInstance:     windows.Handle(inst),
		lpszClassName: class,
	}
	// Uma classe que ja existe e o caso normal da segunda vez em diante: o
	// registro vale para o processo inteiro e sobrevive a janela.
	if r, _, err := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 && !jaRegistrada(err) {
		return fmt.Errorf("capture: cannot register the overlay class: %w", err)
	}
	b := c.bounds
	hwnd, _, err := procCreateWindowEx.Call(
		wsExLayered|wsExToolWindow|wsExTopMost|wsExNoActivate,
		uintptr(unsafe.Pointer(class)),
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("flit"))),
		wsPopup,
		uintptr(b.X), uintptr(b.Y), uintptr(b.W), uintptr(b.H),
		0, 0, inst, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("capture: cannot create the overlay window: %w", err)
	}
	c.hwnd = windows.Handle(hwnd)
	c.hwndReady.Store(hwnd)
	procSetLayeredWindowAttrs.Call(hwnd, 0, 1, lwaAlpha)
	c.cru = ouvirDispositivo(c.hwnd)
	return nil
}

func (c *winCapture) setGrab(on bool) {
	if on {
		c.anchor = point{X: c.bounds.X + c.bounds.W/2, Y: c.bounds.Y + c.bounds.H/2}
		procShowWindow.Call(uintptr(c.hwnd), swShowNoActivate)
		c.overlay = true
		setCursorPos(c.anchor.X, c.anchor.Y)
		c.last = getCursorPos()
		return
	}
	procShowWindow.Call(uintptr(c.hwnd), swHide)
	c.overlay = false
	c.last = getCursorPos()
}

// log e um buraco por onde a captura conta o que decidiu, ja que ela nasce
// antes de existir servidor para registrar por ela.
func (c *winCapture) log(msg string, args ...any) {
	if c.aviso != nil {
		c.aviso(msg, args...)
	}
}

func (c *winCapture) emit(e Event) {
	c.vistos.Add(1)
	select {
	case c.events <- e:
	default:
		c.dropped.Add(1)
	}
}

// Dropped counts the events thrown away because the consumer fell behind.
func (c *winCapture) Dropped() uint64 { return c.dropped.Load() }

// Vistos counts every event the hook handed us, to tell a slow hand from a
// hook the system is throttling.
func (c *winCapture) Vistos() uint64 { return c.vistos.Load() }

var wndProcCallback = windows.NewCallback(func(hwnd windows.Handle, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmSetCursor:
		procSetCursor.Call(0)
		return 1
	case wmAppSetGrab:
		if c := active.Load(); c != nil {
			c.setGrab(wParam != 0)
		}
		return 0
	case wmInput:
		if c := active.Load(); c != nil && c.grabbed.Load() {
			if dx, dy, ok := movimentoCru(lParam); ok {
				c.emit(Event{Kind: MouseMove, DX: dx, DY: dy})
			}
		}
		r, _, _ := procDefWindowProc.Call(uintptr(hwnd), uintptr(message), wParam, lParam)
		return r
	case wmAppQuit:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(uintptr(hwnd), uintptr(message), wParam, lParam)
	return r
})

var mouseCallback = windows.NewCallback(func(code int32, wParam, lParam uintptr) uintptr {
	c := active.Load()
	if code < 0 || c == nil {
		r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
		return r
	}
	// The hook argument points at a struct the OS owns and keeps alive for the
	// length of this call, which is what makes the conversion sound.
	h := (*msLLHook)(unsafe.Pointer(lParam))
	if h.DwExtraInfo == flitTag {
		r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
		return r
	}
	grabbed := c.grabbed.Load()

	switch wParam {
	case wmMouseMove:
		dx, dy := h.Pt.X-c.last.X, h.Pt.Y-c.last.Y
		c.last = h.Pt
		if !grabbed {
			c.emit(Event{Kind: MouseMove, Pos: geom.Point{X: h.Pt.X, Y: h.Pt.Y}, DX: dx, DY: dy})
			break
		}
		// Com o movimento vindo do dispositivo, o gancho so serve para engolir
		// o que aconteceria nesta maquina.
		if !c.cru && (dx != 0 || dy != 0) {
			c.emit(Event{Kind: MouseMove, DX: dx, DY: dy})
		}
		// Ao recentrar, a referencia passa a ser onde o cursor ficou de fato.
		// Esperar o warp chegar como evento nao funciona: SetCursorPos move o
		// cursor sem passar pelo gancho, e a referencia ficaria na borda
		// enquanto o cursor esta no centro -- o movimento seguinte viraria um
		// salto do tamanho da tela.
		if abs32(h.Pt.X-c.anchor.X) > recentreMargin || abs32(h.Pt.Y-c.anchor.Y) > recentreMargin {
			setCursorPos(c.anchor.X, c.anchor.Y)
			c.last = getCursorPos()
		}
	case wmLButtonDown, wmLButtonUp:
		c.emit(Event{Kind: MouseButton, Button: ButtonLeft, Down: wParam == wmLButtonDown})
	case wmRButtonDown, wmRButtonUp:
		c.emit(Event{Kind: MouseButton, Button: ButtonRight, Down: wParam == wmRButtonDown})
	case wmMButtonDown, wmMButtonUp:
		c.emit(Event{Kind: MouseButton, Button: ButtonMiddle, Down: wParam == wmMButtonDown})
	case wmXButtonDown, wmXButtonUp:
		b := ButtonX2
		if h.MouseData>>16 == xButton1 {
			b = ButtonX1
		}
		c.emit(Event{Kind: MouseButton, Button: b, Down: wParam == wmXButtonDown})
	case wmMouseWheel:
		c.emit(Event{Kind: MouseWheel, WheelY: int32(int16(h.MouseData >> 16))})
	case wmMouseHWheel:
		c.emit(Event{Kind: MouseWheel, WheelX: int32(int16(h.MouseData >> 16))})
	}

	if grabbed {
		return 1
	}
	r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
	return r
})

var keyCallback = windows.NewCallback(func(code int32, wParam, lParam uintptr) uintptr {
	c := active.Load()
	if code < 0 || c == nil {
		r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
		return r
	}
	// As above, the OS owns this struct for the length of the call.
	h := (*kbdLLHook)(unsafe.Pointer(lParam))
	if h.DwExtraInfo == flitTag {
		r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
		return r
	}

	usage, ok := hid.None, false
	if h.VkCode == vkPause {
		usage, ok = hid.Pause, true
	} else {
		usage, ok = hid.FromScanCode(uint16(h.ScanCode), h.Flags&llkhfExtended != 0)
	}
	if ok {
		down := wParam == wmKeyDown || wParam == wmSysKeyDown
		c.emit(Event{Kind: KeyStroke, Usage: usage, Down: down})
	}

	if c.grabbed.Load() {
		return 1
	}
	r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
	return r
})

// jaRegistrada reports the one failure of RegisterClassEx that is not one.
func jaRegistrada(err error) bool {
	var errno syscall.Errno
	return errors.As(err, &errno) && errno == 1410 // ERROR_CLASS_ALREADY_EXISTS
}

func abs32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

// Explique da a captura um lugar para contar o que decidiu.
func (c *winCapture) Explique(f func(string, ...any)) { c.aviso = f }
