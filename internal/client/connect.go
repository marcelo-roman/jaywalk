package client

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"strings"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/finder"
	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/platform"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

const (
	dialTimeout = 10 * time.Second
	readTimeout = 10 * time.Second
	boundsEvery = 3 * time.Second
	removedWait = 30 * time.Second
)

func (c *Client) Run(ctx context.Context) error {
	defer c.in.Close()
	c.log.Info("client up",
		"screen", c.opts.Name,
		"server", c.where(),
		"desktop", fmt.Sprintf("%dx%d", c.in.Bounds().W, c.in.Bounds().H))

	said := ""
	for {
		err := c.session(ctx)
		if ctx.Err() != nil {
			return nil
		}
		if c.guessing && (errors.Is(err, errSecret) || errors.Is(err, errRemoved)) {
			err = finder.ErrNobody
		}
		c.state.Store(status{phase: Searching, problem: problemOf(err)})
		wait := c.opts.Reconnect
		if errors.Is(err, errRemoved) {
			wait = max(wait, removedWait)
			if c.opts.Removed != nil {
				c.opts.Removed()
			}
		}
		level := slog.LevelDebug
		if text := fmt.Sprint(err); text != said {
			level, said = slog.LevelInfo, text
		}
		c.log.Log(ctx, level, "reconnecting", "in", wait, "err", err)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(wait):
		}
	}
}

var (
	errSecret  = errors.New("the server hung up before saying hello, the secrets are probably different")
	errRemoved = errors.New("the server removed this machine")
	errName    = errors.New("the server has a machine with a name too close to the name of this one")
)

func problemOf(err error) Problem {
	switch {
	case errors.Is(err, errRemoved):
		return Removed
	case errors.Is(err, errName):
		return NameClash
	case errors.Is(err, errSecret):
		return WrongSecret
	case errors.Is(err, wire.ErrVersion):
		return OtherVersion
	case errors.Is(err, finder.ErrNobody):
		return Nobody
	case errors.Is(err, finder.ErrMany):
		return Several
	case errors.Is(err, errDial):
		return Unreachable
	}
	return NoProblem
}

func (c *Client) session(ctx context.Context) error {
	addrs, err := c.addresses(ctx)
	if err != nil {
		return err
	}
	conn, addr, err := c.dial(ctx, addrs)
	if err != nil {
		return err
	}
	defer conn.Close()
	defer c.leave()

	if err := conn.Write(c.hello(c.in.Bounds())); err != nil {
		return err
	}
	c.conn.Store(conn)
	defer c.conn.Store(nil)
	if c.paused.Load() {
		conn.Write(wire.State{Paused: true})
	}

	ctx, stop := context.WithCancel(ctx)
	defer stop()
	context.AfterFunc(ctx, func() { conn.Close() })
	go c.watchBounds(ctx, conn)

	return c.receive(ctx, conn, addr)
}

var errDial = errors.New("no address of the server answered")

const dialApart = 200 * time.Millisecond

func (c *Client) dial(ctx context.Context, addrs []string) (*wire.Conn, string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type try struct {
		conn *wire.Conn
		addr string
		err  error
	}
	tries := make(chan try)
	for i, addr := range addrs {
		go func() {
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Duration(i) * dialApart):
			}
			conn, err := wire.Dial(addr, c.opts.Secret, dialTimeout)
			select {
			case tries <- try{conn, addr, err}:
			case <-ctx.Done():
				if conn != nil {
					conn.Close()
				}
			}
		}()
	}
	failure := errDial
	for range addrs {
		select {
		case t := <-tries:
			if t.err == nil {
				return t.conn, t.addr, nil
			}
			failure = fmt.Errorf("%w: %w", failure, t.err)
		case <-ctx.Done():
			return nil, "", ctx.Err()
		}
	}
	return nil, "", failure
}

func (c *Client) shareFiles(ctx context.Context, addr, ticket string) {
	if c.opts.Share == nil || ticket == "" {
		return
	}
	conn, err := wire.Dial(addr, c.opts.Secret, dialTimeout)
	if err != nil {
		c.log.Info("no connection for the clipboard and files", "err", err)
		return
	}
	defer conn.Close()
	defer context.AfterFunc(ctx, func() { conn.Close() })()
	if err := conn.Write(wire.Share{Name: c.opts.Name, Ticket: ticket}); err != nil {
		return
	}
	c.opts.Share(conn)
}

func (c *Client) watchBounds(ctx context.Context, conn *wire.Conn) {
	bounds := c.hello(c.in.Bounds())
	t := time.NewTicker(boundsEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			now := c.hello(c.in.Bounds())
			if reflect.DeepEqual(now, bounds) {
				continue
			}
			bounds = now
			conn.Write(now)
		}
	}
}

func (c *Client) receive(ctx context.Context, conn *wire.Conn, addr string) error {
	var ahead wire.Message
	welcome := false
	for {
		m := ahead
		ahead = nil
		if m == nil {
			conn.SetReadDeadline(time.Now().Add(readTimeout))
			var err error
			if m, err = conn.Read(); err != nil {
				if !welcome && ctx.Err() == nil {
					return fmt.Errorf("%w: %w", errSecret, err)
				}
				return err
			}
		}
		if move, ok := m.(wire.MouseRel); ok {
			var err error
			if m, ahead, err = gather(conn, move); err != nil {
				return err
			}
		}
		switch v := m.(type) {
		case wire.Removed:
			return errRemoved
		case wire.Refused:
			if !welcome {
				return fmt.Errorf("%w: %s", errName, v.With)
			}
		case wire.Welcome:
			welcome = true
			c.server, c.misses = v.Server, 0
			go c.shareFiles(ctx, addr, v.Ticket)
			if c.opts.Paired && c.opts.Moved != nil && !strings.EqualFold(v.Server, c.opts.Server) {
				c.opts.Moved(v.Server, addr)
			}
		case wire.Moved:
			c.log.Info("another machine has the mouse and keyboard now", "server", v.Server, "at", v.Address)
			if c.opts.Moved != nil {
				c.opts.Moved(v.Server, v.Address)
			}
		case wire.Consent:
			if !v.Yes && c.opts.Refused != nil {
				c.opts.Refused()
			}
		case wire.Lock:
			if c.opts.Lock != nil {
				c.opts.Lock()
			}
		case wire.Lead:
			conn.Write(c.lead(v.Plan))
		}
		if c.apply(conn, m) {
			return nil
		}
	}
}

func (c *Client) lead(plan []byte) wire.Ready {
	if c.opts.Lead == nil {
		return wire.Ready{Error: "this machine cannot be the server"}
	}
	port, err := c.opts.Lead(c.server, plan)
	if err != nil {
		c.log.Error("cannot take over the mouse and keyboard", "err", err)
		return wire.Ready{Error: err.Error()}
	}
	c.log.Info("this machine has the mouse and keyboard now", "was", c.server)
	return wire.Ready{Port: port}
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

func (c *Client) addresses(ctx context.Context) ([]string, error) {
	c.guessing = false
	if !c.discovers() {
		if addrs := finder.Written(c.opts.Connect); len(addrs) > 0 {
			return addrs, nil
		}
	}
	all := finder.Find(ctx, 2*time.Second, c.log)
	f, err := finder.One(all, c.opts.Server)
	if err == nil {
		c.log.Info("found a server", "screen", f.Name, "at", f.Addrs, "dns", f.ByDNS)
		return f.Addrs, nil
	}
	try, ok := c.guess(all)
	if !ok {
		return nil, err
	}
	c.guessing = try.stranger
	return try.addrs, nil
}

type attempt struct {
	addrs    []string
	stranger bool
}

func (c *Client) guess(all []finder.Found) (attempt, bool) {
	var tries []attempt
	if c.opts.Last != "" {
		tries = append(tries, attempt{addrs: []string{c.opts.Last}})
	}
	if c.opts.Paired {
		for _, f := range all {
			tries = append(tries, attempt{addrs: f.Addrs, stranger: true})
		}
	}
	if len(tries) == 0 {
		return attempt{}, false
	}
	c.misses++
	return tries[(c.misses-1)%len(tries)], true
}

func (c *Client) hello(b geom.Rect) wire.Hello {
	h := wire.Hello{Name: c.opts.Name, X: b.X, Y: b.Y, W: b.W, H: b.H, Version: c.opts.Version}
	for _, m := range platform.Monitors() {
		h.Monitors = append(h.Monitors, [4]int32{m.X, m.Y, m.W, m.H})
	}
	if t, ok := c.in.(platform.Typist); ok {
		h.Keyboard = t.Keyboard()
	}
	return h
}
