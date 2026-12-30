package client

import (
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

const shortcutKeys = hid.ModCtrl | hid.ModLeftAlt | hid.ModMeta

func (c *Client) stroke(v wire.Key) {
	bit := hid.ModifierOf(v.Usage)
	concealed := c.concealed&bit != 0
	if !v.Down {
		c.concealed &^= bit
	}
	if concealed {
		return
	}
	if !v.Down {
		c.syncMods(v.Mods&^c.concealed, v.Usage)
		c.lift(v.Usage)
		return
	}
	if c.typist == nil || v.Text == "" || bit != 0 {
		if bit == 0 {
			c.composing, c.concealed = false, 0
		}
		c.syncMods(v.Mods, v.Usage)
		c.key(v.Usage, true)
		return
	}
	mine, dead := c.typist.Produces(v.Usage, v.Mods)
	replaced := !c.composing && (mine != v.Text || dead != v.Dead)
	if replaced && v.Mods&shortcutKeys == 0 {
		c.syncMods(c.mods&^hid.ModShift|v.Mods&hid.ModShift, v.Usage)
		c.concealed = v.Mods &^ hid.ModShift
		c.typed[v.Usage] = hid.None
		if v.Dead {
			v.Text = ""
		}
		c.typist.Type(v.Text)
		c.mods &= hid.ModShift
		return
	}
	c.concealed = 0
	c.syncMods(v.Mods, v.Usage)
	if !replaced {
		c.composing = v.Dead && dead && !c.composing
		delete(c.typed, v.Usage)
		c.key(v.Usage, true)
		return
	}
	u, ok := c.typist.Locate(v.Text)
	if !ok {
		u = v.Usage
	}
	c.typed[v.Usage] = u
	c.key(u, true)
}

func (c *Client) lift(u hid.Usage) {
	was, replaced := c.typed[u]
	delete(c.typed, u)
	switch {
	case !replaced:
		c.key(u, false)
	case was != hid.None:
		c.key(was, false)
	}
}
