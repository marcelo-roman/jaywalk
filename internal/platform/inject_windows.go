//go:build windows

package platform

import (
	"runtime"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
)

const scanBreak = 0x46

type winInjector struct {
	keys    map[hid.Usage]bool
	buttons map[uint8]bool
	breaks  bool

	orders  chan func()
	desktop string
	looked  time.Time
}

func newInjector() (Injector, error) {
	markDPIAware()
	i := &winInjector{
		keys:    map[hid.Usage]bool{},
		buttons: map[uint8]bool{},
		orders:  make(chan func(), 64),
	}
	ready := make(chan struct{})
	go i.serve(ready)
	<-ready
	return i, nil
}

func (i *winInjector) serve(ready chan struct{}) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	i.desktop = threadDesktop()
	close(ready)

	for f := range i.orders {
		if time.Since(i.looked) > 200*time.Millisecond {
			i.looked = time.Now()
			if name, swapped := followInput(i.desktop); swapped {
				i.desktop = name
			}
		}
		f()
	}
}

func (i *winInjector) build(f func()) {
	done := make(chan struct{})
	i.orders <- func() { f(); close(done) }
	<-done
}

func (i *winInjector) Bounds() geom.Rect { return virtualScreen() }

func (i *winInjector) Move(p geom.Point) {
	i.build(func() {
		b := virtualScreen()
		sendInputs(mouseEvent(mouseEventFMove|mouseEventFAbsolute|mouseEventFVirtualDsk|mouseEventFNoCoalesce,
			normalize(p.X-b.X, b.W), normalize(p.Y-b.Y, b.H), 0))
	})
}

func normalize(v, size int32) int32 {
	if size <= 1 {
		return 0
	}
	span := int64(size - 1)
	return int32((int64(v)*65535 + span/2) / span)
}

func (i *winInjector) MoveBy(dx, dy int32) geom.Point {
	var p geom.Point
	i.build(func() {
		if dx != 0 || dy != 0 {
			sendInputs(mouseEvent(mouseEventFMove, dx, dy, 0))
		}
		q := getCursorPos()
		p = geom.Point{X: q.X, Y: q.Y}
	})
	return p
}

func (i *winInjector) Cursor() geom.Point {
	var p geom.Point
	i.build(func() {
		q := getCursorPos()
		p = geom.Point{X: q.X, Y: q.Y}
	})
	return p
}

func (i *winInjector) Button(b uint8, down bool) {
	i.build(func() { i.button(b, down) })
}

func (i *winInjector) button(b uint8, down bool) {
	var flags uint32
	var data uint32
	switch b {
	case ButtonLeft:
		flags = pick(down, mouseEventFLeftDown, mouseEventFLeftUp)
	case ButtonRight:
		flags = pick(down, mouseEventFRightDown, mouseEventFRightUp)
	case ButtonMiddle:
		flags = pick(down, mouseEventFMiddleDown, mouseEventFMiddleUp)
	case ButtonX1, ButtonX2:
		flags = pick(down, mouseEventFXDown, mouseEventFXUp)
		data = 1
		if b == ButtonX2 {
			data = 2
		}
	default:
		return
	}
	if down {
		i.buttons[b] = true
	} else {
		delete(i.buttons, b)
	}
	sendInputs(mouseEvent(flags, 0, 0, data))
}

func (i *winInjector) Wheel(dx, dy int32) {
	i.build(func() { i.runs(dx, dy) })
}

func (i *winInjector) runs(dx, dy int32) {
	var ins []input
	if dy != 0 {
		ins = append(ins, mouseEvent(mouseEventFWheel, 0, 0, uint32(dy)))
	}
	if dx != 0 {
		ins = append(ins, mouseEvent(mouseEventFHWheel, 0, 0, uint32(dx)))
	}
	sendInputs(ins...)
}

func (i *winInjector) Key(u hid.Usage, down bool) {
	i.build(func() { i.key(u, down) })
}

func (i *winInjector) key(u hid.Usage, down bool) {
	if u == hid.Pause {
		i.pause(down)
		i.track(u, down)
		return
	}
	sc, ok := hid.ToScanCode(u)
	if !ok {
		return
	}
	flags := uint32(keyEventFScanCode)
	if sc.Extended {
		flags |= keyEventFExtended
	}
	if !down {
		flags |= keyEventFKeyUp
	}
	sendInputs(keyEvent(0, sc.Code, flags))
	i.track(u, down)
}

func (i *winInjector) pause(down bool) {
	if down {
		i.breaks = i.keys[hid.LeftCtrl] || i.keys[hid.RightCtrl]
	}
	up := pick(down, 0, keyEventFKeyUp)
	if i.breaks {
		sendInputs(keyEvent(0, scanBreak, keyEventFScanCode|keyEventFExtended|up))
		return
	}
	sendInputs(keyEvent(vkPause, 0, up))
}

func (i *winInjector) track(u hid.Usage, down bool) {
	if down {
		i.keys[u] = true
	} else {
		delete(i.keys, u)
	}
}

func (i *winInjector) Reset() {
	i.build(func() {
		for u := range i.keys {
			i.key(u, false)
		}
		for b := range i.buttons {
			i.button(b, false)
		}
	})
}

func (i *winInjector) Close() error {
	i.Reset()
	close(i.orders)
	return nil
}

func pick(cond bool, yes, no uint32) uint32 {
	if cond {
		return yes
	}
	return no
}
