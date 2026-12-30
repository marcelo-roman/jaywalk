package client

import (
	"time"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/platform"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

func (c *Client) apply(conn *wire.Conn, m wire.Message) bool {
	switch v := m.(type) {
	case wire.Welcome:
		c.log.Info("connected", "server", v.Server)
		c.now(Connected, v.Server)
	case wire.Enter:
		c.enter(conn, v)
	case wire.Leave:
		c.leave()
	case wire.Layout:
		c.arrangement.Store(v.Text)
	case wire.Reset:
		c.reset()
	case wire.Ping:
		conn.Write(wire.Pong(v))
	case wire.Bye:
		c.log.Info("the server said goodbye")
		return true
	default:
		c.replay(conn, m)
	}
	return false
}

func (c *Client) enter(conn *wire.Conn, v wire.Enter) {
	if c.paused.Load() {
		return
	}
	c.here = true
	c.pointer.Store(true)
	if v.AreaW > 0 && v.AreaH > 0 {
		c.area = geom.Rect{X: v.AreaX, Y: v.AreaY, W: v.AreaW, H: v.AreaH}
		area := c.area
		c.allowed.Store(&area)
	}
	if l, ok := c.in.(platform.Locker); ok && v.HasLocks {
		l.SetLocks(platform.Locks(v.Locks))
	}
	c.freeTheCursor()
	c.in.Move(geom.Point{X: v.X, Y: v.Y})
	c.toldAt = time.Time{}
	c.tellWhere(conn, c.in.Cursor())
}

func (c *Client) freeTheCursor() {
	box, held := platform.Confinement()
	if !held {
		return
	}
	c.log.Warn("the cursor was held by another program, releasing it", "box", box)
	platform.Release()
}

func (c *Client) replay(conn *wire.Conn, m wire.Message) {
	if !c.here || c.paused.Load() {
		return
	}
	switch v := m.(type) {
	case wire.Mouse:
		c.in.Move(geom.Point{X: v.X, Y: v.Y})
		c.tellWhere(conn, c.in.Cursor())
	case wire.MouseRel:
		c.moveBy(conn, v)
	case wire.Button:
		c.in.Button(v.Button, v.Down)
		if v.Button == platform.ButtonLeft {
			c.pulling = v.Down
		}
	case wire.Wheel:
		c.in.Wheel(v.DX, v.DY)
	case wire.Key:
		c.stroke(v)
	}
}

func (c *Client) moveBy(conn *wire.Conn, v wire.MouseRel) {
	c.received++
	before, after := c.lastAfter, c.in.MoveBy(v.DX, v.DY)
	if before != after {
		c.applied++
	}
	c.lastBefore, c.lastAfter = before, after
	c.tellWhere(conn, after)
	c.measure(v)
}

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
		c.setModifier(bit, down)
	}
	if to, ok := c.opts.Swaps[u]; ok {
		u = to
	}
	c.in.Key(u, down)
}

func (c *Client) setModifier(bit hid.Modifier, down bool) {
	if !down {
		c.mods &^= bit
		return
	}
	c.mods |= bit
}

func (c *Client) measure(v wire.MouseRel) {
	if time.Since(c.measuredAt) < 2*time.Second {
		return
	}
	c.measuredAt = time.Now()
	c.log.Debug("client pace",
		"received", c.received, "applied", c.applied, "held_in_area", c.held,
		"last_delta", []int32{v.DX, v.DY},
		"cursor_before", c.lastBefore, "cursor_after", c.lastAfter,
		"area", c.area)
	c.received, c.applied, c.held = 0, 0, 0
}

func (c *Client) tellWhere(conn *wire.Conn, p geom.Point) {
	if !c.area.Contains(p) {
		c.held++
		p = c.area.Clamp(p)
		c.in.Move(p)
	}
	if !onEdge(c.area, p) && time.Since(c.toldAt) < tellEvery {
		return
	}
	c.toldAt = time.Now()
	c.offer(p)
	conn.Write(wire.Pos{X: p.X, Y: p.Y})
}

func (c *Client) offer(p geom.Point) {
	if !c.pulling || c.opts.Offered == nil || !onEdge(c.area, p) || time.Since(c.offeredAt) < offerEvery {
		return
	}
	c.offeredAt = time.Now()
	side := geom.Down
	switch {
	case p.X <= c.area.X:
		side = geom.Left
	case p.X >= c.area.Right()-1:
		side = geom.Right
	case p.Y <= c.area.Y:
		side = geom.Up
	}
	c.opts.Offered(side, p)
}

func onEdge(b geom.Rect, p geom.Point) bool {
	return p.X <= b.X || p.X >= b.Right()-1 || p.Y <= b.Y || p.Y >= b.Bottom()-1
}

func (c *Client) leave() {
	if !c.here {
		return
	}
	c.here = false
	c.pointer.Store(false)
	c.reset()
}

func (c *Client) reset() {
	c.pulling = false
	c.in.Reset()
	clear(c.typed)
	c.composing = false
	c.mods, c.concealed = 0, 0
}
