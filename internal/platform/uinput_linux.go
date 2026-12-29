package platform

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"unsafe"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"golang.org/x/sys/unix"
)

const uinputPath = "/dev/uinput"

const (
	evSyn = 0x00
	evKey = 0x01
	evRel = 0x02
	evAbs = 0x03

	absX = 0x00
	absY = 0x01

	relHWheel      = 0x06
	relWheel       = 0x08
	relWheelHiRes  = 0x0B
	relHWheelHiRes = 0x0C

	btnLeft   = 0x110
	btnRight  = 0x111
	btnMiddle = 0x112
	btnSide   = 0x113
	btnExtra  = 0x114

	uiSetEvBit   = 0x40045564
	uiSetKeyBit  = 0x40045565
	uiSetRelBit  = 0x40045566
	uiSetAbsBit  = 0x40045567
	uiDevSetup   = 0x405C5503
	uiAbsSetup   = 0x401C5504
	uiDevCreate  = 0x5501
	uiDevDestroy = 0x5502

	busVirtual = 0x06
	absLimit   = 0xFFFF
)

type inputEvent struct {
	Time  unix.Timeval
	Type  uint16
	Code  uint16
	Value int32
}

type uinputSetup struct {
	Bus, Vendor, Product, Version uint16
	Name                          [80]byte
	Effects                       uint32
}

type uinputAbsSetup struct {
	Code                                    uint16
	_                                       uint16
	Value, Min, Max, Fuzz, Flat, Resolution int32
}

var linuxButtons = map[uint8]uint16{
	ButtonLeft: btnLeft, ButtonMiddle: btnMiddle, ButtonRight: btnRight, ButtonX1: btnSide, ButtonX2: btnExtra,
}

type uinputInjector struct {
	mu              sync.Mutex
	mouse, keyboard *os.File

	screen *screenSize
	at     geom.Point
	sent   [2]int32
	wheel  wheelSteps
	held   map[uint16]bool
}

func newUinputInjector() (Injector, error) {
	mouse, err := newDevice("Jaywalk mouse", func(f *os.File) error {
		for _, b := range linuxButtons {
			if err := ioctl(f, uiSetKeyBit, uintptr(b)); err != nil {
				return err
			}
		}
		for _, r := range []uintptr{relWheel, relHWheel, relWheelHiRes, relHWheelHiRes} {
			if err := ioctl(f, uiSetRelBit, r); err != nil {
				return err
			}
		}
		for _, axis := range []uint16{absX, absY} {
			if err := ioctl(f, uiSetAbsBit, uintptr(axis)); err != nil {
				return err
			}
			setup := uinputAbsSetup{Code: axis, Max: absLimit}
			if err := ioctlAt(f, uiAbsSetup, unsafe.Pointer(&setup)); err != nil {
				return err
			}
		}
		return nil
	}, evKey, evRel, evAbs)
	if err != nil {
		return nil, err
	}
	keyboard, err := newDevice("Jaywalk keyboard", func(f *os.File) error {
		for _, k := range hid.KeyCodes() {
			if err := ioctl(f, uiSetKeyBit, uintptr(k)); err != nil {
				return err
			}
		}
		return nil
	}, evKey)
	if err != nil {
		closeDevice(mouse)
		return nil, err
	}
	i := &uinputInjector{mouse: mouse, keyboard: keyboard, screen: &screenSize{}, held: map[uint16]bool{}}
	i.at = i.screen.now().Center()
	return i, nil
}

func newDevice(name string, setup func(*os.File) error, kinds ...uintptr) (*os.File, error) {
	f, err := os.OpenFile(uinputPath, os.O_WRONLY, 0)
	if errors.Is(err, os.ErrPermission) {
		return nil, fmt.Errorf("no permission to use %s, docs/permissions.md has the rule that gives it: %w", uinputPath, err)
	}
	if err != nil {
		return nil, err
	}
	fail := func(err error) (*os.File, error) {
		f.Close()
		return nil, fmt.Errorf("cannot create the %s: %w", name, err)
	}
	for _, k := range kinds {
		if err := ioctl(f, uiSetEvBit, k); err != nil {
			return fail(err)
		}
	}
	if err := setup(f); err != nil {
		return fail(err)
	}
	about := uinputSetup{Bus: busVirtual, Vendor: 0x5044, Product: 1, Version: 1}
	copy(about.Name[:], name)
	if err := ioctlAt(f, uiDevSetup, unsafe.Pointer(&about)); err != nil {
		return fail(err)
	}
	if err := ioctl(f, uiDevCreate, 0); err != nil {
		return fail(err)
	}
	return f, nil
}

func closeDevice(f *os.File) {
	ioctl(f, uiDevDestroy, 0)
	f.Close()
}

func ioctl(f *os.File, request, arg uintptr) error {
	if _, _, errno := unix.Syscall(unix.SYS_IOCTL, f.Fd(), request, arg); errno != 0 {
		return errno
	}
	return nil
}

func ioctlAt(f *os.File, request uintptr, arg unsafe.Pointer) error {
	fd := f.Fd()
	if _, _, errno := unix.Syscall(unix.SYS_IOCTL, fd, request, uintptr(arg)); errno != 0 {
		return errno
	}
	return nil
}

func send(f *os.File, events ...inputEvent) {
	events = append(events, inputEvent{Type: evSyn})
	size := int(unsafe.Sizeof(events[0])) * len(events)
	f.Write(unsafe.Slice((*byte)(unsafe.Pointer(&events[0])), size))
}

func (i *uinputInjector) Bounds() geom.Rect { return i.screen.now() }

func (i *uinputInjector) Move(p geom.Point) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.moveTo(p)
}

func (i *uinputInjector) MoveBy(dx, dy int32) geom.Point {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.moveTo(geom.Point{X: i.at.X + dx, Y: i.at.Y + dy})
	return i.at
}

func (i *uinputInjector) moveTo(p geom.Point) {
	screen := i.screen.now()
	i.at = screen.Clamp(p)
	x, y := onAxis(i.at.X-screen.X, screen.W), onAxis(i.at.Y-screen.Y, screen.H)
	if i.sent == [2]int32{x, y} {
		send(i.mouse, inputEvent{Type: evAbs, Code: absX, Value: x ^ 1})
	}
	i.sent = [2]int32{x, y}
	send(i.mouse, inputEvent{Type: evAbs, Code: absX, Value: x}, inputEvent{Type: evAbs, Code: absY, Value: y})
}

func onAxis(at, size int32) int32 {
	if size <= 0 {
		return 0
	}
	return int32((int64(at)*2 + 1) * (absLimit + 1) / (int64(size) * 2))
}

func (i *uinputInjector) Cursor() geom.Point {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.at
}

func (i *uinputInjector) Button(b uint8, down bool) {
	if code, ok := linuxButtons[b]; ok {
		i.press(i.mouse, code, down)
	}
}

func (i *uinputInjector) Key(u hid.Usage, down bool) {
	if code, ok := hid.ToKeyCode(u); ok {
		i.press(i.keyboard, code, down)
	}
}

func (i *uinputInjector) press(f *os.File, code uint16, down bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if down {
		i.held[code] = true
		send(f, inputEvent{Type: evKey, Code: code, Value: 1})
		return
	}
	delete(i.held, code)
	send(f, inputEvent{Type: evKey, Code: code})
}

func (i *uinputInjector) Wheel(dx, dy int32) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if events := i.wheel.events(dx, dy); len(events) > 0 {
		send(i.mouse, events...)
	}
}

type wheelSteps struct{ x, y int32 }

func (w *wheelSteps) events(dx, dy int32) []inputEvent {
	var out []inputEvent
	add := func(rest *int32, by int32, fine, whole uint16) {
		if by == 0 {
			return
		}
		out = append(out, inputEvent{Type: evRel, Code: fine, Value: by})
		if *rest += by; *rest/WheelNotch != 0 {
			out = append(out, inputEvent{Type: evRel, Code: whole, Value: *rest / WheelNotch})
			*rest %= WheelNotch
		}
	}
	add(&w.x, dx, relHWheelHiRes, relHWheel)
	add(&w.y, dy, relWheelHiRes, relWheel)
	return out
}

func (i *uinputInjector) Reset() {
	i.mu.Lock()
	defer i.mu.Unlock()
	for code := range i.held {
		f := i.keyboard
		if code >= btnLeft && code <= btnExtra {
			f = i.mouse
		}
		send(f, inputEvent{Type: evKey, Code: code})
	}
	clear(i.held)
	i.wheel = wheelSteps{}
}

func (i *uinputInjector) Close() error {
	i.Reset()
	i.mu.Lock()
	defer i.mu.Unlock()
	closeDevice(i.mouse)
	closeDevice(i.keyboard)
	return nil
}
