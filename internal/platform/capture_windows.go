//go:build windows

package platform

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"golang.org/x/sys/windows"
)

const wmAppQuit = 0x8003

const recentreMargin = 200

const (
	parkTimer    = 1
	parkAtLatest = 50
)

const settleTime = 300 * time.Millisecond

var active atomic.Pointer[winCapture]

type landing struct {
	at     point
	placed bool
	until  time.Time
}

func (l landing) strayed(p, anchor point, now time.Time) bool {
	return !now.After(l.until) && (!l.placed || l.missed(p, anchor))
}

func (l landing) missed(p, anchor point) bool { return p.farFrom(l.at) > p.farFrom(anchor) }

func (p point) farFrom(q point) int32 { return max(abs32(p.X-q.X), abs32(p.Y-q.Y)) }

type winCapture struct {
	area    atomic.Pointer[geom.Rect]
	grabbed atomic.Bool

	mods   hid.Modifier
	held   map[hid.Usage]uint32
	noted  map[hid.Usage]bool
	typing typing
	reads  atomic.Uintptr

	events chan<- Event

	hwnd    windows.Handle
	anchor  point
	last    point
	overlay bool
	parked  bool
	landing atomic.Pointer[landing]

	raw bool

	warning   func(string, ...any)
	hwndReady atomic.Uintptr
	dropped   atomic.Uint64
	seen      atomic.Uint64
}

func newCapture() (Capture, error) {
	markDPIAware()
	c := &winCapture{held: map[hid.Usage]uint32{}, noted: map[hid.Usage]bool{}}
	bounds := virtualScreen()
	c.area.Store(&bounds)
	if bounds.Empty() {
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

func (c *winCapture) Bounds() geom.Rect { return *c.area.Load() }

func (c *winCapture) follow() {
	b := virtualScreen()
	if b.Empty() || b == c.Bounds() {
		return
	}
	c.area.Store(&b)
	procSetWindowPos.Call(uintptr(c.hwnd), 0, uintptr(b.X), uintptr(b.Y), uintptr(b.W), uintptr(b.H), swpNoZOrder|swpNoActivate)
	c.anchor = point{X: b.X + b.W/2, Y: b.Y + b.H/2}
}

func (c *winCapture) Cursor() geom.Point {
	p := getCursorPos()
	return geom.Point{X: p.X, Y: p.Y}
}

func (c *winCapture) Warp(p geom.Point) {
	if c.landing.Load() != nil {
		c.landing.Store(&landing{at: point{X: p.X, Y: p.Y}, placed: true, until: time.Now().Add(settleTime)})
	}
	setCursorPos(p.X, p.Y)
}

func (c *winCapture) Grab(on bool) {
	if c.grabbed.Load() == on {
		return
	}
	if on {
		c.landing.Store(nil)
	} else {
		c.landing.Store(&landing{until: time.Now().Add(settleTime)})
	}
	c.grabbed.Store(on)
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

	c.log("capture ready", "raw_motion", c.raw)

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

	desktopHook, _, _ := procSetWinEventHook.Call(eventDesktopSwitch, eventDesktopSwitch, 0, desktopCallback, 0, 0, 0)
	if desktopHook != 0 {
		defer procUnhookWinEvent.Call(desktopHook)
	}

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

func (c *winCapture) createOverlay() error {
	inst, _, _ := procGetModuleHandle.Call(0)
	class := windows.StringToUTF16Ptr("jaywalkOverlay")
	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   wndProcCallback,
		hInstance:     windows.Handle(inst),
		lpszClassName: class,
	}

	if r, _, err := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 && !alreadyRegistered(err) {
		return fmt.Errorf("capture: cannot register the overlay class: %w", err)
	}
	b := c.Bounds()
	hwnd, _, err := procCreateWindowEx.Call(
		wsExLayered|wsExToolWindow|wsExTopMost|wsExNoActivate,
		uintptr(unsafe.Pointer(class)),
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("Jaywalk"))),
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
	c.raw = listenDevice(c.hwnd)
	return nil
}

func (c *winCapture) setGrab(on bool) {
	if on {
		c.liftLost(0)
		b := c.Bounds()
		c.anchor = point{X: b.X + b.W/2, Y: b.Y + b.H/2}
		c.typing.dead = nil
		c.parked = false
		c.last = getCursorPos()
		c.overlay = true
		procSetTimer.Call(uintptr(c.hwnd), parkTimer, parkAtLatest, 0)
		procShowWindow.Call(uintptr(c.hwnd), swShowNoActivate)
		return
	}
	procKillTimer.Call(uintptr(c.hwnd), parkTimer)
	procShowWindow.Call(uintptr(c.hwnd), swHide)
	c.overlay = false
	c.land()
	c.last = getCursorPos()
}

func (c *winCapture) land() {
	if l := c.landing.Load(); l != nil && l.placed && l.missed(getCursorPos(), c.anchor) {
		c.Warp(geom.Point{X: l.at.X, Y: l.at.Y})
	}
}

func (c *winCapture) park() {
	if !c.overlay || c.parked {
		return
	}
	c.parked = true
	procKillTimer.Call(uintptr(c.hwnd), parkTimer)
	setCursorPos(c.anchor.X, c.anchor.Y)
	c.last = getCursorPos()
}

func (c *winCapture) log(msg string, args ...any) {
	if c.warning != nil {
		c.warning(msg, args...)
	}
}

func (c *winCapture) emit(e Event) {
	c.seen.Add(1)
	select {
	case c.events <- e:
	default:
		c.dropped.Add(1)
	}
}

func (c *winCapture) Dropped() uint64 { return c.dropped.Load() }

func (c *winCapture) Seen() uint64 { return c.seen.Load() }

var wndProcCallback = windows.NewCallback(func(hwnd windows.Handle, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmSetCursor:
		procSetCursor.Call(0)
		if c := active.Load(); c != nil {
			c.park()
		}
		return 1
	case wmTimer:
		if c := active.Load(); c != nil {
			c.park()
		}
		return 0
	case wmDisplayChange:
		if c := active.Load(); c != nil {
			c.follow()
		}
		return 0
	case wmAppSetGrab:
		if c := active.Load(); c != nil {
			c.setGrab(wParam != 0)
		}
		return 0
	case wmInput:
		if c := active.Load(); c != nil && c.grabbed.Load() {
			if dx, dy, ok := rawMotion(lParam); ok {
				c.emit(Event{Kind: MouseMove, DX: dx, DY: dy, Away: true})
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

	h := (*msLLHook)(unsafe.Pointer(lParam))
	if h.DwExtraInfo == injectedTag {
		r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
		return r
	}
	grabbed := c.grabbed.Load()

	switch wParam {
	case wmMouseMove:
		if !grabbed {
			if l := c.landing.Load(); l != nil {
				if l.strayed(h.Pt, c.anchor, time.Now()) {
					return 1
				}
				c.landing.CompareAndSwap(l, nil)
			}
			from := getCursorPos()
			c.last = h.Pt
			c.emit(Event{Kind: MouseMove, Pos: geom.Point{X: h.Pt.X, Y: h.Pt.Y}, DX: h.Pt.X - from.X, DY: h.Pt.Y - from.Y})
			break
		}
		dx, dy := h.Pt.X-c.last.X, h.Pt.Y-c.last.Y
		c.last = h.Pt

		if !c.raw && (dx != 0 || dy != 0) {
			c.emit(Event{Kind: MouseMove, DX: dx, DY: dy, Away: true})
		}

		if !c.parked {
			break
		}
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

	h := (*kbdLLHook)(unsafe.Pointer(lParam))
	if h.DwExtraInfo == injectedTag {
		r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
		return r
	}

	c.strike(h, wParam == wmKeyDown || wParam == wmSysKeyDown)

	if c.grabbed.Load() {
		return 1
	}
	r, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, lParam)
	return r
})

func alreadyRegistered(err error) bool {
	var errno syscall.Errno
	return errors.As(err, &errno) && errno == 1410
}

func abs32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

func (c *winCapture) Explain(f func(string, ...any)) { c.warning = f }
