// Package client receives input from the server and replays it on this
// machine.
package client

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync/atomic"
	"time"

	"flit/internal/geom"
	"flit/internal/hid"
	"flit/internal/mdns"
	"flit/internal/platform"
	"flit/internal/wire"
)

// Options configures a client.
type Options struct {
	Name string
	// Connect is the address of the server. Empty, or "auto", means look for
	// one on the network instead.
	Connect string
	// Server names which server to look for, when several answer.
	Server    string
	Secret    []byte
	Reconnect time.Duration
	Swaps     map[hid.Usage]hid.Usage
	Version   string
	Log       *slog.Logger

	// Injector replays the input. Leave it nil for the real one.
	Injector platform.Injector
}

// Client keeps a connection to the server and applies whatever it sends.
type Client struct {
	opts Options
	in   platform.Injector
	log  *slog.Logger

	here bool
	area geom.Rect
	mods hid.Modifier

	estado  atomic.Value
	arranjo atomic.Value

	recebidos, aplicados, presos int
	ultimoAntes, ultimoDepois    geom.Point
	medidoEm                     time.Time
}

// Arranjo is how the server says the screens are laid out, in the form
// "from>side>to" per line. Empty until a server has said so.
func (c *Client) Arranjo() string {
	if v, ok := c.arranjo.Load().(string); ok {
		return v
	}
	return ""
}

// Status is a line about what the client is doing, for the window to show.
func (c *Client) Status() string {
	if v, ok := c.estado.Load().(string); ok {
		return v
	}
	return "iniciando"
}

func (c *Client) diz(texto string) { c.estado.Store(texto) }

// New prepares a client. The injector is opened here so a missing permission
// is reported before the first connection attempt.
func New(opts Options) (*Client, error) {
	if opts.Log == nil {
		opts.Log = slog.Default()
	}
	if opts.Reconnect <= 0 {
		opts.Reconnect = 2 * time.Second
	}
	in := opts.Injector
	if in == nil {
		var err error
		if in, err = platform.NewInjector(); err != nil {
			return nil, err
		}
	}
	c := &Client{opts: opts, in: in, log: opts.Log}
	c.area = in.Bounds()
	return c, nil
}

// Run connects, and keeps reconnecting, until ctx is done.
func (c *Client) Run(ctx context.Context) error {
	defer c.in.Close()
	c.log.Info("flit client up",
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
		c.diz("esperando um servidor aparecer na rede")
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
	conn, err := wire.Dial(addr, c.opts.Secret, 10*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	defer c.leave()

	bounds := c.in.Bounds()
	if err := conn.Write(c.hello(bounds)); err != nil {
		return err
	}

	stop := make(chan struct{})
	defer close(stop)
	go func() {
		select {
		case <-ctx.Done():
			conn.Close()
		case <-stop:
		}
	}()

	// A desktop that gains or loses a monitor tells the server, so the edges
	// keep lining up.
	go func() {
		t := time.NewTicker(3 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				if now := c.in.Bounds(); now != bounds {
					bounds = now
					conn.Write(c.hello(now))
				}
			}
		}
	}()

	for {
		// The server pings every couple of seconds, so silence for this long
		// means it is gone. Letting go quickly matters: whatever it was
		// holding down belongs to this machine again.
		conn.SetReadDeadline(time.Now().Add(10 * time.Second))
		m, err := conn.Read()
		if err != nil {
			return err
		}
		if done := c.apply(conn, m); done {
			return nil
		}
	}
}

// discovers reports whether the address has to be found on the network.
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

// address is the server to dial. When none was configured, the network is
// asked again on every attempt, so a server that moved is followed.
func (c *Client) address(ctx context.Context) (string, error) {
	if !c.discovers() {
		return c.opts.Connect, nil
	}
	c.diz("procurando um servidor na rede")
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
		h.Monitores = append(h.Monitores, [4]int32{t.X, t.Y, t.W, t.H})
	}
	return h
}

// apply performs one message and reports whether the server said goodbye.
//
// Nothing touches this machine's pointer or keyboard unless the server has
// actually handed them over first. While the pointer is somewhere else, this
// desktop belongs to whoever is sitting at it.
func (c *Client) apply(conn *wire.Conn, m wire.Message) bool {
	switch v := m.(type) {
	case wire.Welcome:
		c.log.Info("connected", "server", v.Server)
		c.diz("conectado a " + v.Server)
	case wire.Enter:
		c.here = true
		// O servidor diz em que retangulo o ponteiro pode andar: com varios
		// monitores, o arranjo escolheu um deles.
		if v.AreaW > 0 && v.AreaH > 0 {
			c.area = geom.Rect{X: v.AreaX, Y: v.AreaY, W: v.AreaW, H: v.AreaH}
		}
		// Uma caixa deixada por outro programa faria todo movimento daqui em
		// diante ser aceito e ignorado. Quem acabou de receber o ponteiro
		// precisa dele solto.
		if caixa, preso := platform.Confinamento(); preso {
			c.log.Warn("o cursor estava preso por outro programa, soltando",
				"caixa", caixa)
			platform.Soltar()
		}
		c.in.Move(geom.Point{X: v.X, Y: v.Y})
		c.contarOnde(conn)
	case wire.Leave:
		c.leave()
	case wire.Mouse:
		if c.here {
			c.in.Move(geom.Point{X: v.X, Y: v.Y})
			c.contarOnde(conn)
		}
	case wire.MouseRel:
		if c.here {
			c.recebidos++
			antes := c.in.Cursor()
			c.in.MoveBy(v.DX, v.DY)
			depois := c.in.Cursor()
			if antes != depois {
				c.aplicados++
			}
			c.ultimoAntes, c.ultimoDepois = antes, depois
			c.contarOnde(conn)
			c.medir(v)
		}
	case wire.Button:
		if c.here {
			c.in.Button(v.Button, v.Down)
		}
	case wire.Wheel:
		if c.here {
			c.in.Wheel(v.DX, v.DY)
		}
	case wire.Key:
		if c.here {
			c.syncMods(v.Mods, v.Usage)
			c.key(v.Usage, v.Down)
		}
	case wire.Layout:
		c.arranjo.Store(v.Text)
	case wire.Reset:
		c.reset()
	case wire.Ping:
		conn.Write(wire.Pong{Stamp: v.Stamp})
	case wire.Bye:
		c.log.Info("the server said goodbye")
		return true
	}
	return false
}

// syncMods repairs the modifier state before a key lands, so a modifier that
// went missing while the pointer was on another screen cannot stick.
func (c *Client) syncMods(want hid.Modifier, u hid.Usage) {
	if hid.IsModifier(u) {
		return
	}
	for i := 0; i < 8; i++ {
		bit := hid.Modifier(1) << i
		mod := hid.LeftCtrl + hid.Usage(i)
		if (c.mods&bit != 0) != (want&bit != 0) {
			c.key(mod, want&bit != 0)
		}
	}
}

func (c *Client) key(u hid.Usage, down bool) {
	if bit := hid.ModifierOf(u); bit != 0 {
		if down {
			c.mods |= bit
		} else {
			c.mods &^= bit
		}
	}
	if to, ok := c.opts.Swaps[u]; ok {
		u = to
	}
	c.in.Key(u, down)
}

// medir writes down, a couple of times a second, what is arriving and what the
// pointer actually did about it. A movement that arrives and changes nothing
// is a different problem from a movement that never arrives.
func (c *Client) medir(v wire.MouseRel) {
	if time.Since(c.medidoEm) < 2*time.Second {
		return
	}
	c.medidoEm = time.Now()
	c.log.Debug("ritmo do cliente",
		"recebidos", c.recebidos, "andaram", c.aplicados, "presos_na_area", c.presos,
		"ultimo_delta", []int32{v.DX, v.DY},
		"cursor_antes", c.ultimoAntes, "cursor_depois", c.ultimoDepois,
		"area", c.area)
	c.recebidos, c.aplicados, c.presos = 0, 0, 0
}

// contarOnde tells the server where the pointer ended up. After this machine's
// own pointer speed has been applied, only this machine knows. When a single
// monitor was chosen, the pointer is kept on it, so that monitor behaves as if
// it were the whole desktop.
func (c *Client) contarOnde(conn *wire.Conn) {
	p := c.in.Cursor()
	if !c.area.Contains(p) {
		c.presos++
		p = c.area.Clamp(p)
		c.in.Move(p)
	}
	conn.Write(wire.Pos{X: p.X, Y: p.Y})
}

func (c *Client) leave() {
	if !c.here {
		return
	}
	c.here = false
	c.reset()
}

func (c *Client) reset() {
	c.in.Reset()
	c.mods = 0
}
