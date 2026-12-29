package client

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/mdns"
	"github.com/marcelo-roman/jaywalk/internal/platform"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

const (
	dialTimeout = 10 * time.Second
	readTimeout = 10 * time.Second
	boundsEvery = 3 * time.Second
)

func (c *Client) Run(ctx context.Context) error {
	defer c.in.Close()
	c.log.Info("client up",
		"screen", c.opts.Name,
		"server", c.where(),
		"desktop", fmt.Sprintf("%dx%d", c.in.Bounds().W, c.in.Bounds().H))

	for {
		err := c.session(ctx)
		if ctx.Err() != nil {
			return nil
		}
		if errors.Is(err, wire.ErrVersion) {
			return err
		}
		c.now(Searching, "")
		c.log.Info("reconnecting", "in", c.opts.Reconnect, "err", err)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(c.opts.Reconnect):
		}
	}
}

func (c *Client) session(ctx context.Context) error {
	addr, err := c.address(ctx)
	if err != nil {
		return err
	}
	conn, err := wire.Dial(addr, c.opts.Secret, dialTimeout)
	if err != nil {
		return err
	}
	defer conn.Close()
	defer c.leave()

	if err := conn.Write(c.hello(c.in.Bounds())); err != nil {
		return err
	}

	stop := make(chan struct{})
	defer close(stop)
	go closeOnDone(ctx, stop, conn)
	go c.watchBounds(stop, conn)

	return c.receive(conn)
}

func closeOnDone(ctx context.Context, stop <-chan struct{}, conn *wire.Conn) {
	select {
	case <-ctx.Done():
		conn.Close()
	case <-stop:
	}
}

func (c *Client) watchBounds(stop <-chan struct{}, conn *wire.Conn) {
	bounds := c.in.Bounds()
	t := time.NewTicker(boundsEvery)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			now := c.in.Bounds()
			if now == bounds {
				continue
			}
			bounds = now
			conn.Write(c.hello(now))
		}
	}
}

func (c *Client) receive(conn *wire.Conn) error {
	var ahead wire.Message
	for {
		m := ahead
		ahead = nil
		if m == nil {
			conn.SetReadDeadline(time.Now().Add(readTimeout))
			var err error
			if m, err = conn.Read(); err != nil {
				return err
			}
		}
		if move, ok := m.(wire.MouseRel); ok {
			var err error
			if m, ahead, err = gather(conn, move); err != nil {
				return err
			}
		}
		if c.apply(conn, m) {
			return nil
		}
	}
}

func gather(conn *wire.Conn, move wire.MouseRel) (all, ahead wire.Message, err error) {
	for conn.Waiting() {
		next, err := conn.Read()
		if err != nil {
			return nil, nil, err
		}
		more, ok := next.(wire.MouseRel)
		if !ok {
			return move, next, nil
		}
		move.DX += more.DX
		move.DY += more.DY
	}
	return move, nil, nil
}

func (c *Client) discovers() bool {
	return c.opts.Connect == "" || strings.EqualFold(c.opts.Connect, "auto")
}

func (c *Client) where() string {
	if !c.discovers() {
		return c.opts.Connect
	}
	if c.opts.Server != "" {
		return "looking for " + c.opts.Server + " on the network"
	}
	return "looking on the network"
}

func (c *Client) address(ctx context.Context) (string, error) {
	if !c.discovers() {
		return c.opts.Connect, nil
	}
	c.now(Searching, "")
	s, err := mdns.Lookup(ctx, c.opts.Server, 2*time.Second, c.log)
	if err != nil {
		return "", err
	}
	c.log.Info("found a server", "screen", s.Instance, "at", s.Addr(),
		"screens", s.Text["screens"])
	return s.Addr(), nil
}

func (c *Client) hello(b geom.Rect) wire.Hello {
	h := wire.Hello{Name: c.opts.Name, X: b.X, Y: b.Y, W: b.W, H: b.H, Version: c.opts.Version}
	for _, t := range platform.Monitors() {
		h.Monitors = append(h.Monitors, [4]int32{t.X, t.Y, t.W, t.H})
	}
	return h
}
