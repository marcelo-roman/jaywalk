// Package fake is a keyboard and mouse made of channels, so the parts of flit
// that decide things can be tested without a desktop.
package fake

import (
	"context"
	"sync"

	"flit/internal/geom"
	"flit/internal/hid"
	"flit/internal/platform"
)

// Capture stands in for a real one. The test drives it with Move, Press and
// the rest, and it behaves the way an operating system would: while grabbing,
// the pointer stops moving and only deltas come out.
type Capture struct {
	bounds geom.Rect

	mu      sync.Mutex
	cursor  geom.Point
	grabbed bool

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

// Started blocks until Run is pumping.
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

func (c *Capture) Close() error {
	select {
	case <-c.done:
	default:
		close(c.done)
	}
	return nil
}

// Move nudges the mouse. While grabbing, the pointer stays where it is.
func (c *Capture) Move(dx, dy int32) {
	c.mu.Lock()
	e := platform.Event{Kind: platform.MouseMove, DX: dx, DY: dy}
	if !c.grabbed {
		c.cursor = c.bounds.Clamp(geom.Point{X: c.cursor.X + dx, Y: c.cursor.Y + dy})
		e.Pos = c.cursor
	}
	out := c.out
	c.mu.Unlock()
	out <- e
}

// MoveTo puts the pointer somewhere without pretending anything moved, the way
// a warp does.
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

// Call is one thing an Injector was asked to do.
type Call struct {
	What   string
	Pos    geom.Point
	Button uint8
	Down   bool
	DX, DY int32
	Usage  hid.Usage
}

// Injector stands in for a real one and records what it was asked to do.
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

func (i *Injector) MoveBy(dx, dy int32) {
	i.pos = geom.Point{X: i.pos.X + dx, Y: i.pos.Y + dy}
	i.pos = i.bounds.Clamp(i.pos)
	i.record(Call{What: "move", Pos: i.pos, DX: dx, DY: dy})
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
