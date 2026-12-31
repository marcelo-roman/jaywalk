package assist

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/platform"
)

const answerWithin = time.Second

var (
	ErrLost    = errors.New("the helper for windows of an administrator closed")
	errVersion = errors.New("the helper for windows of an administrator is from another version")
)

type Link struct {
	conn    io.ReadWriteCloser
	writing sync.Mutex
	asking  sync.Mutex
	answers chan geom.Point
	done    chan struct{}
	watcher atomic.Pointer[watcher]
}

type watcher struct {
	events  chan<- platform.Event
	ended   chan error
	seen    *atomic.Uint64
	dropped *atomic.Uint64
}

func Join(conn io.ReadWriteCloser) (*Link, error) {
	f, err := read(conn)
	if err == nil && (f.Order != hello || f.X != Version) {
		err = errVersion
	}
	if err != nil {
		conn.Close()
		return nil, err
	}
	l := &Link{conn: conn, answers: make(chan geom.Point, 1), done: make(chan struct{})}
	go l.listen()
	return l, nil
}

func (l *Link) Done() <-chan struct{} { return l.done }

func (l *Link) Close() error { return l.conn.Close() }

func (l *Link) listen() {
	defer close(l.done)
	defer l.conn.Close()
	for {
		f, err := read(l.conn)
		if err != nil {
			return
		}
		switch f.Order {
		case at:
			select {
			case l.answers <- f.point():
			default:
			}
		case happened:
			if w := l.watcher.Load(); w != nil {
				w.take(f.event())
			}
		case captureEnded:
			if w := l.watcher.Load(); w != nil {
				select {
				case w.ended <- fmt.Errorf("the helper cannot read the mouse and keyboard: %s", f.text()):
				default:
				}
			}
		}
	}
}

func (w *watcher) take(e platform.Event) {
	w.seen.Add(1)
	select {
	case w.events <- e:
	default:
		w.dropped.Add(1)
	}
}

func (l *Link) send(f frame) {
	l.writing.Lock()
	defer l.writing.Unlock()
	if write(l.conn, f) != nil {
		l.conn.Close()
	}
}

func (l *Link) ask(f frame, otherwise func() geom.Point) geom.Point {
	l.asking.Lock()
	defer l.asking.Unlock()
	l.send(f)
	late := time.NewTimer(answerWithin)
	defer late.Stop()
	select {
	case p := <-l.answers:
		return p
	case <-l.done:
	case <-late.C:
		l.conn.Close()
	}
	return otherwise()
}

type capture struct {
	link    *Link
	near    platform.Capture
	layout  atomic.Value
	seen    atomic.Uint64
	dropped atomic.Uint64
}

func (l *Link) Capture(near platform.Capture) platform.Capture {
	return &capture{link: l, near: near}
}

func (c *capture) Run(ctx context.Context, events chan<- platform.Event) error {
	w := &watcher{events: events, ended: make(chan error, 1), seen: &c.seen, dropped: &c.dropped}
	c.link.watcher.Store(w)
	f := frame{Order: startCapture}
	if layout, ok := c.layout.Load().(string); ok {
		f.say(layout)
	}
	c.link.send(f)
	defer func() {
		c.link.watcher.CompareAndSwap(w, nil)
		c.link.send(frame{Order: stopCapture})
	}()
	select {
	case <-ctx.Done():
		return nil
	case err := <-w.ended:
		return err
	case <-c.link.done:
		return ErrLost
	}
}

func (c *capture) Bounds() geom.Rect     { return c.near.Bounds() }
func (c *capture) Cursor() geom.Point    { return c.near.Cursor() }
func (c *capture) Monitors() []geom.Rect { return platform.Monitors() }
func (c *capture) Warp(p geom.Point)     { c.link.send(frame{Order: warp, X: p.X, Y: p.Y}) }
func (c *capture) Grab(on bool)          { c.link.send(frame{Order: grab, On: on}) }
func (c *capture) Close() error          { return c.near.Close() }
func (c *capture) Seen() uint64          { return c.seen.Load() }
func (c *capture) Dropped() uint64       { return c.dropped.Load() }
func (c *capture) Locks() platform.Locks { return locksOf(c.near) }
func (c *capture) SetLocks(on platform.Locks) {
	c.link.send(frame{Order: setLocks, Button: uint8(on)})
}

func (c *capture) ReadAs(layout string) {
	c.layout.Store(layout)
	f := frame{Order: readAs}
	f.say(layout)
	c.link.send(f)
}

type injector struct {
	link *Link
	near platform.Injector
}

type typist struct {
	*injector
	platform.Typist
}

func (l *Link) Injector(near platform.Injector) platform.Injector {
	in := &injector{link: l, near: near}
	if t, ok := near.(platform.Typist); ok {
		return typist{in, t}
	}
	return in
}

func (i *injector) Bounds() geom.Rect { return i.near.Bounds() }
func (i *injector) Move(p geom.Point) { i.link.send(frame{Order: move, X: p.X, Y: p.Y}) }
func (i *injector) MoveBy(dx, dy int32) geom.Point {
	return i.link.ask(frame{Order: moveBy, DX: dx, DY: dy}, i.near.Cursor)
}
func (i *injector) Cursor() geom.Point {
	return i.link.ask(frame{Order: where}, i.near.Cursor)
}
func (i *injector) Button(b uint8, down bool) {
	i.link.send(frame{Order: button, Button: b, On: down})
}
func (i *injector) Wheel(dx, dy int32) { i.link.send(frame{Order: wheel, DX: dx, DY: dy}) }
func (i *injector) Key(u hid.Usage, down bool) {
	i.link.send(frame{Order: key, Usage: uint32(u), On: down})
}
func (i *injector) Reset()                { i.link.send(frame{Order: reset}) }
func (i *injector) Locks() platform.Locks { return locksOf(i.near) }
func (i *injector) SetLocks(on platform.Locks) {
	i.link.send(frame{Order: setLocks, Button: uint8(on)})
}
func (i *injector) Close() error {
	i.Reset()
	return i.near.Close()
}

func (t typist) Type(text string) {
	for len(text) > 0 {
		f := frame{Order: typeText}
		f.say(text)
		t.link.send(f)
		text = text[f.Size:]
	}
}

func locksOf(near any) platform.Locks {
	if l, ok := near.(platform.Locker); ok {
		return l.Locks()
	}
	return 0
}
