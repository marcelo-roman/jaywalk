//go:build linux

package platform

import (
	"fmt"
	"os"
	"sync"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
)

const (
	hidKeyboard = "/dev/hidg0"
	mouseHID    = "/dev/hidg1"

	keysInReport = 6
	deltaLimit   = 127
)

var DeclaredScreen = geom.Rect{W: 1920, H: 1080}

type hidgInjector struct {
	mu              sync.Mutex
	keyboard, mouse *os.File

	mods    hid.Modifier
	keys    []hid.Usage
	buttons uint8
	virtual geom.Point
}

func newHidgInjector() (Injector, error) {
	keyboard, err := os.OpenFile(hidKeyboard, os.O_WRONLY, 0)
	if err != nil {
		return nil, fmt.Errorf("no USB keyboard at %s: is the board in gadget mode? (%w)", hidKeyboard, err)
	}
	mouse, err := os.OpenFile(mouseHID, os.O_WRONLY, 0)
	if err != nil {
		keyboard.Close()
		return nil, fmt.Errorf("no USB mouse at %s: %w", mouseHID, err)
	}
	i := &hidgInjector{keyboard: keyboard, mouse: mouse}
	i.virtual = DeclaredScreen.Center()
	return i, nil
}

func (i *hidgInjector) Bounds() geom.Rect { return DeclaredScreen }

func (i *hidgInjector) Move(p geom.Point) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.parkInCorner()
	target := DeclaredScreen.Clamp(p)
	i.walk(target.X-DeclaredScreen.X, target.Y-DeclaredScreen.Y)
	i.virtual = target
}

func (i *hidgInjector) parkInCorner() {

	for n := 0; n < 60; n++ {
		i.mouseReport(-deltaLimit, -deltaLimit, 0)
	}
}

func (i *hidgInjector) MoveBy(dx, dy int32) geom.Point {
	i.mu.Lock()
	defer i.mu.Unlock()
	antes := i.virtual
	i.virtual = DeclaredScreen.Clamp(geom.Point{X: i.virtual.X + dx, Y: i.virtual.Y + dy})

	i.walk(i.virtual.X-antes.X, i.virtual.Y-antes.Y)
	return i.virtual
}

func (i *hidgInjector) Cursor() geom.Point {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.virtual
}

func (i *hidgInjector) walk(dx, dy int32) {
	for dx != 0 || dy != 0 {
		px := clip(dx)
		py := clip(dy)
		i.mouseReport(px, py, 0)
		dx -= px
		dy -= py
	}
}

func clip(v int32) int32 {
	if v > deltaLimit {
		return deltaLimit
	}
	if v < -deltaLimit {
		return -deltaLimit
	}
	return v
}

func (i *hidgInjector) Button(b uint8, down bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	var bit uint8
	switch b {
	case ButtonLeft:
		bit = 1 << 0
	case ButtonRight:
		bit = 1 << 1
	case ButtonMiddle:
		bit = 1 << 2
	default:
		return
	}
	if down {
		i.buttons |= bit
	} else {
		i.buttons &^= bit
	}
	i.mouseReport(0, 0, 0)
}

func (i *hidgInjector) Wheel(dx, dy int32) {
	i.mu.Lock()
	defer i.mu.Unlock()
	steps := dy / WheelNotch
	if steps == 0 && dy != 0 {
		if dy > 0 {
			steps = 1
		} else {
			steps = -1
		}
	}
	for steps != 0 {
		p := clip(steps)
		i.mouseReport(0, 0, p)
		steps -= p
	}
}

func (i *hidgInjector) mouseReport(dx, dy, runs int32) {
	r := []byte{i.buttons, byte(int8(dx)), byte(int8(dy)), byte(int8(runs))}
	i.mouse.Write(r)
}

func (i *hidgInjector) Key(u hid.Usage, down bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if bit := hid.ModifierOf(u); bit != 0 {
		if down {
			i.mods |= bit
		} else {
			i.mods &^= bit
		}
		i.keyboardReport()
		return
	}
	if down {
		if !hasKey(i.keys, u) && len(i.keys) < keysInReport {
			i.keys = append(i.keys, u)
		}
	} else {
		outside := i.keys[:0]
		for _, t := range i.keys {
			if t != u {
				outside = append(outside, t)
			}
		}
		i.keys = outside
	}
	i.keyboardReport()
}

func hasKey(list []hid.Usage, u hid.Usage) bool {
	for _, t := range list {
		if t == u {
			return true
		}
	}
	return false
}

func (i *hidgInjector) keyboardReport() {
	r := make([]byte, 2+keysInReport)
	r[0] = byte(i.mods)
	for n, t := range i.keys {
		if n >= keysInReport {
			break
		}
		r[2+n] = byte(t)
	}
	i.keyboard.Write(r)
}

func (i *hidgInjector) Reset() {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.mods, i.keys, i.buttons = 0, nil, 0
	i.keyboardReport()
	i.mouseReport(0, 0, 0)
}

func (i *hidgInjector) Close() error {
	i.Reset()
	i.mu.Lock()
	defer i.mu.Unlock()
	i.keyboard.Close()
	return i.mouse.Close()
}
