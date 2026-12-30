package fake

import (
	"context"
	"sync"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/platform"
)

type Capture struct {
	bounds geom.Rect

	mu      sync.Mutex
	cursor  geom.Point
	grabbed bool
	locks   platform.Locks

	out   chan<- platform.Event
	ready chan struct{}
	done  chan struct{}
}

func NewCapture(bounds geom.Rect) *Capture {
	return &Capture{
		bounds: bounds,
		cursor: bounds.Center(),
		ready:  make(chan struct{}),
		done:   make(chan struct{}),
	}
}

func (c *Capture) Run(ctx context.Context, events chan<- platform.Event) error {
	c.mu.Lock()
	c.out = events
	c.mu.Unlock()
	close(c.ready)
	select {
	case <-ctx.Done():
	case <-c.done:
	}
	return nil
}

func (c *Capture) Started() { <-c.ready }

func (c *Capture) Bounds() geom.Rect { return c.bounds }

func (c *Capture) Cursor() geom.Point {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cursor
}

func (c *Capture) Warp(p geom.Point) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cursor = c.bounds.Clamp(p)
}

func (c *Capture) Grab(on bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.grabbed = on
}

func (c *Capture) Grabbed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.grabbed
}

func (c *Capture) Locks() platform.Locks {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.locks
}

func (c *Capture) SetLocks(want platform.Locks) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.locks = want
}

func (c *Capture) Close() error {
	select {
	case <-c.done:
	default:
		close(c.done)
	}
	return nil
}

func (c *Capture) Move(dx, dy int32) {
	c.mu.Lock()
	e := platform.Event{Kind: platform.MouseMove, DX: dx, DY: dy, Away: c.grabbed}
	if !c.grabbed {
		c.cursor = c.bounds.Clamp(geom.Point{X: c.cursor.X + dx, Y: c.cursor.Y + dy})
		e.Pos = c.cursor
	}
	out := c.out
	c.mu.Unlock()
	out <- e
}

func (c *Capture) MoveTo(p geom.Point) {
	c.Warp(p)
}

func (c *Capture) Press(b uint8, down bool) {
	c.send(platform.Event{Kind: platform.MouseButton, Button: b, Down: down})
}

func (c *Capture) Key(u hid.Usage, down bool) {
	c.send(platform.Event{Kind: platform.KeyStroke, Usage: u, Down: down})
}

func (c *Capture) Type(u hid.Usage) {
	c.Key(u, true)
	c.Key(u, false)
}

func (c *Capture) Wheel(dx, dy int32) {
	c.send(platform.Event{Kind: platform.MouseWheel, WheelX: dx, WheelY: dy})
}

func (c *Capture) send(e platform.Event) {
	c.mu.Lock()
	out := c.out
	c.mu.Unlock()
	out <- e
}

type Call struct {
	What   string
	Pos    geom.Point
	Button uint8
	Down   bool
	DX, DY int32
	Usage  hid.Usage
	Text   string
}

type Injector struct {
	bounds geom.Rect
	pos    geom.Point
	Calls  chan Call
}

func NewInjector(bounds geom.Rect) *Injector {
	return &Injector{bounds: bounds, Calls: make(chan Call, 256)}
}

func (i *Injector) Bounds() geom.Rect { return i.bounds }

func (i *Injector) Move(p geom.Point) {
	i.pos = p
	i.record(Call{What: "move", Pos: p})
}

func (i *Injector) MoveBy(dx, dy int32) geom.Point {
	i.pos = geom.Point{X: i.pos.X + dx, Y: i.pos.Y + dy}
	i.pos = i.bounds.Clamp(i.pos)
	i.record(Call{What: "move", Pos: i.pos, DX: dx, DY: dy})
	return i.pos
}

func (i *Injector) Cursor() geom.Point { return i.pos }

func (i *Injector) Button(b uint8, down bool) {
	i.record(Call{What: "button", Button: b, Down: down})
}

func (i *Injector) Wheel(dx, dy int32) { i.record(Call{What: "wheel", DX: dx, DY: dy}) }

func (i *Injector) Key(u hid.Usage, down bool) {
	i.record(Call{What: "key", Usage: u, Down: down})
}

func (i *Injector) Reset()       { i.record(Call{What: "reset"}) }
func (i *Injector) Close() error { return nil }

func (i *Injector) record(c Call) {
	select {
	case i.Calls <- c:
	default:
	}
}

type Typist struct {
	*Injector
	Keys map[hid.Usage]string
	Dead map[hid.Usage]bool
}

func (t *Typist) Keyboard() string { return "fake" }

func (t *Typist) Produces(u hid.Usage, _ hid.Modifier) (string, bool) { return t.Keys[u], t.Dead[u] }

func (t *Typist) Locate(text string) (hid.Usage, bool) {
	for u, s := range t.Keys {
		if s == text {
			return u, true
		}
	}
	return hid.None, false
}

func (t *Typist) Type(text string) {
	if text != "" {
		t.record(Call{What: "text", Text: text})
	}
}

type LockInjector struct {
	*Injector
	On platform.Locks
}

func (l *LockInjector) Locks() platform.Locks { return l.On }

func (l *LockInjector) SetLocks(want platform.Locks) { l.On = want }
