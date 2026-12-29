//go:build darwin && cgo

package platform

/*
#include "mac.h"
*/
import "C"

import (
	"context"
	"fmt"
	"runtime"
	"sync/atomic"
	"unsafe"

	"github.com/marcelo-roman/pointerdeck/internal/geom"
	"github.com/marcelo-roman/pointerdeck/internal/hid"
)

var active atomic.Pointer[macCapture]

type macCapture struct {
	bounds  geom.Rect
	grabbed atomic.Bool
	events  chan<- Event
	dropped atomic.Uint64
	flags   uint64
}

func newCapture() (Capture, error) {
	if !Trusted(Interactive()) {
		return nil, notTrusted()
	}
	c := &macCapture{bounds: desktopBounds()}
	if c.bounds.Empty() {
		return nil, fmt.Errorf("capture: macOS reports no active display")
	}
	return c, nil
}

func (c *macCapture) Bounds() geom.Rect  { return c.bounds }
func (c *macCapture) Cursor() geom.Point { return cursorPos() }
func (c *macCapture) Warp(p geom.Point)  { warpCursor(p) }

func (c *macCapture) Grab(on bool) {
	if c.grabbed.Swap(on) == on {
		return
	}
	setGrabbed(on)
}

func (c *macCapture) Close() error {
	C.pointerdeck_tap_stop()
	return nil
}

func (c *macCapture) Run(ctx context.Context, events chan<- Event) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if !active.CompareAndSwap(nil, c) {
		return fmt.Errorf("capture: another capture is already running")
	}
	defer active.Store(nil)

	defer c.Grab(false)

	c.events = events
	if C.pointerdeck_tap_start() == 0 {
		return fmt.Errorf("capture: macOS refused the event tap, check the Accessibility permission")
	}
	defer C.pointerdeck_tap_close()

	stop := make(chan struct{})
	defer close(stop)
	go func() {
		select {
		case <-ctx.Done():
			C.pointerdeck_tap_stop()
		case <-stop:
		}
	}()

	C.pointerdeck_tap_run()
	return nil
}

func (c *macCapture) emit(e Event) {
	select {
	case c.events <- e:
	default:
		c.dropped.Add(1)
	}
}

func (c *macCapture) Dropped() uint64 { return c.dropped.Load() }

var modifierMasks = map[hid.Usage]uint64{
	hid.LeftCtrl:   maskLeftCtrl,
	hid.RightCtrl:  maskRightCtrl,
	hid.LeftShift:  maskLeftShift,
	hid.RightShift: maskRightShift,
	hid.LeftAlt:    maskLeftAlt,
	hid.RightAlt:   maskRightAlt,
	hid.LeftMeta:   maskLeftMeta,
	hid.RightMeta:  maskRightMeta,
	hid.CapsLock:   maskCapsLock,
}

//export pointerdeckTapCallback
func pointerdeckTapCallback(proxy C.CGEventTapProxy, typ C.CGEventType, event C.CGEventRef, ctx unsafe.Pointer) C.CGEventRef {
	c := active.Load()
	if c == nil {
		return event
	}

	if typ == C.kCGEventTapDisabledByTimeout || typ == C.kCGEventTapDisabledByUserInput {
		C.pointerdeck_tap_reenable()
		return event
	}

	switch typ {
	case C.kCGEventMouseMoved, C.kCGEventLeftMouseDragged,
		C.kCGEventRightMouseDragged, C.kCGEventOtherMouseDragged:
		dx := int32(C.CGEventGetIntegerValueField(event, C.kCGMouseEventDeltaX))
		dy := int32(C.CGEventGetIntegerValueField(event, C.kCGMouseEventDeltaY))
		p := C.CGEventGetLocation(event)
		c.emit(Event{
			Kind: MouseMove,
			Pos:  geom.Point{X: int32(p.x), Y: int32(p.y)},
			DX:   dx, DY: dy,
		})

	case C.kCGEventLeftMouseDown, C.kCGEventLeftMouseUp:
		c.emit(Event{Kind: MouseButton, Button: ButtonLeft, Down: typ == C.kCGEventLeftMouseDown})

	case C.kCGEventRightMouseDown, C.kCGEventRightMouseUp:
		c.emit(Event{Kind: MouseButton, Button: ButtonRight, Down: typ == C.kCGEventRightMouseDown})

	case C.kCGEventOtherMouseDown, C.kCGEventOtherMouseUp:
		n := C.CGEventGetIntegerValueField(event, C.kCGMouseEventButtonNumber)
		if b := macButton(int(n)); b != 0 {
			c.emit(Event{Kind: MouseButton, Button: b, Down: typ == C.kCGEventOtherMouseDown})
		}

	case C.kCGEventScrollWheel:
		dy := int32(C.CGEventGetIntegerValueField(event, C.kCGScrollWheelEventDeltaAxis1))
		dx := int32(C.CGEventGetIntegerValueField(event, C.kCGScrollWheelEventDeltaAxis2))
		if dx != 0 || dy != 0 {
			c.emit(Event{Kind: MouseWheel, WheelX: dx * WheelNotch, WheelY: dy * WheelNotch})
		}

	case C.kCGEventKeyDown, C.kCGEventKeyUp:
		code := uint16(C.CGEventGetIntegerValueField(event, C.kCGKeyboardEventKeycode))
		if u, ok := hid.FromVirtualKey(code); ok {
			c.emit(Event{Kind: KeyStroke, Usage: u, Down: typ == C.kCGEventKeyDown})
		}

	case C.kCGEventFlagsChanged:

		code := uint16(C.CGEventGetIntegerValueField(event, C.kCGKeyboardEventKeycode))
		flags := uint64(C.CGEventGetFlags(event))
		c.flags = flags
		if u, ok := hid.FromVirtualKey(code); ok {
			if mask, known := modifierMasks[u]; known {
				if u == hid.CapsLock {

					c.emit(Event{Kind: KeyStroke, Usage: u, Down: true})
					c.emit(Event{Kind: KeyStroke, Usage: u, Down: false})
				} else {
					c.emit(Event{Kind: KeyStroke, Usage: u, Down: flags&mask != 0})
				}
			}
		}
	}

	if c.grabbed.Load() {

		var swallow C.CGEventRef
		return swallow
	}
	return event
}

func macButton(n int) uint8 {
	switch n {
	case 0:
		return ButtonLeft
	case 1:
		return ButtonRight
	case 2:
		return ButtonMiddle
	case 3:
		return ButtonX1
	case 4:
		return ButtonX2
	}
	return 0
}
