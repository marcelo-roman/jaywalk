package assist

import (
	"context"
	"io"
	"sync"

	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/platform"
)

const queue = 1024

type helper struct {
	conn    io.ReadWriteCloser
	open    func() (platform.Capture, error)
	in      platform.Injector
	writing sync.Mutex

	capture platform.Capture
	stop    context.CancelFunc
	stopped chan struct{}
}

func Serve(conn io.ReadWriteCloser, open func() (platform.Capture, error), in platform.Injector) error {
	h := &helper{conn: conn, open: open, in: in}
	defer conn.Close()
	defer in.Reset()
	defer h.end()
	if err := h.send(frame{Order: hello, X: Version}); err != nil {
		return err
	}
	for {
		f, err := read(conn)
		if err != nil {
			return err
		}
		if err := h.obey(f); err != nil {
			return err
		}
	}
}

func (h *helper) send(f frame) error {
	h.writing.Lock()
	defer h.writing.Unlock()
	return write(h.conn, f)
}

func (h *helper) obey(f frame) error {
	switch f.Order {
	case startCapture:
		return h.begin(f.text())
	case stopCapture:
		h.end()
	case grab, warp, readAs:
		h.steer(f)
	case setLocks:
		if l, ok := h.in.(platform.Locker); ok {
			l.SetLocks(platform.Locks(f.Button))
		}
	case move:
		h.in.Move(f.point())
	case moveBy:
		p := h.in.MoveBy(f.DX, f.DY)
		return h.send(frame{Order: at, X: p.X, Y: p.Y})
	case where:
		p := h.in.Cursor()
		return h.send(frame{Order: at, X: p.X, Y: p.Y})
	case button:
		h.in.Button(f.Button, f.On)
	case wheel:
		h.in.Wheel(f.DX, f.DY)
	case key:
		h.in.Key(hid.Usage(f.Usage), f.On)
	case typeText:
		if t, ok := h.in.(platform.Typist); ok {
			t.Type(f.text())
		}
	case reset:
		h.in.Reset()
	}
	return nil
}

func (h *helper) steer(f frame) {
	if h.capture == nil {
		return
	}
	switch f.Order {
	case grab:
		h.capture.Grab(f.On)
	case warp:
		h.capture.Warp(f.point())
	case readAs:
		if r, ok := h.capture.(platform.Reader); ok {
			r.ReadAs(f.text())
		}
	}
}

func (h *helper) begin(layout string) error {
	h.end()
	c, err := h.open()
	if err != nil {
		return h.send(ended(err))
	}
	if r, ok := c.(platform.Reader); ok {
		r.ReadAs(layout)
	}
	ctx, cancel := context.WithCancel(context.Background())
	events, stopped := make(chan platform.Event, queue), make(chan struct{})
	h.capture, h.stop, h.stopped = c, cancel, stopped
	go func() {
		for {
			select {
			case e := <-events:
				if h.send(frameOf(e)) != nil {
					h.conn.Close()
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() {
		defer close(stopped)
		err := c.Run(ctx, events)
		c.Close()
		if ctx.Err() == nil {
			h.send(ended(err))
		}
	}()
	return nil
}

func (h *helper) end() {
	if h.capture == nil {
		return
	}
	h.capture.Grab(false)
	h.stop()
	<-h.stopped
	h.capture = nil
}

func ended(err error) frame {
	f := frame{Order: captureEnded}
	if err != nil {
		f.say(err.Error())
	}
	return f
}
