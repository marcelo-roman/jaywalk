package gui

import (
	"fmt"
	"math"

	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"github.com/marcelo-roman/jaywalk/internal/setup"
)

type page uint8

const (
	screensPage page = iota
	connectionPage
	settingsPage
)

type kind uint8

const (
	pushButton kind = iota
	tabButton
	switchButton
	screenTile
)

type hot struct {
	ID   string
	Name string
	Kind kind
	Box  box
}

const (
	idPages       = "page:"
	idScreen      = "screen:"
	idRemove      = "remove:"
	idCopySecret  = "copy secret"
	idCopyAddress = "copy address"
	idAutostart   = "autostart"
	idFolder      = "folder"
	idSite        = "site"
)

type facts struct {
	Autostart bool
	Address   string
	HasSecret bool
	Hotkey    string
	Version   string
}

type drag struct {
	Name         string
	X, Y         int
	OffX, OffY   int
	CellX, CellY int
	Over         bool
}

type view struct {
	words   *i18n.Words
	theme   theme
	letters letters
	scale   float64

	state  setup.State
	status Status
	facts  facts

	page     page
	hover    string
	pressed  string
	focus    string
	keyboard bool
	drag     *drag

	note    string
	noteBad bool

	hots  []hot
	board box

	behind    *canvas
	behindFor behind
}

type behind struct {
	w, h, pane int
	page       page
	theme      theme
	scale      float64
}

func (v *view) px(dip float64) int { return int(math.Round(dip * v.scale)) }

func (v *view) face(size float64, bold bool) face {
	return face{Family: textFamily, Size: size * v.scale, Bold: bold}
}

func (v *view) title() face { return face{Family: displayFamily, Size: 28 * v.scale, Bold: true} }

func (v *view) icon(size float64) face { return face{Family: iconFamily, Size: size * v.scale} }

func (v *view) add(id, name string, k kind, b box) hot {
	h := hot{ID: id, Name: name, Kind: k, Box: b}
	v.hots = append(v.hots, h)
	return h
}

const (
	paneWidth    = 236
	compactPane  = 48
	compactBelow = 840
	margin       = 32
)

func (v *view) draw(c *canvas) {
	v.hots = v.hots[:0]
	pane := v.px(paneWidth)
	compact := c.W < v.px(compactBelow)
	if compact {
		pane = v.px(compactPane)
	}
	side := v.px(6)
	at := box{pane + 2*side, 0, c.W - pane - 2*side + v.px(16), c.H + v.px(16)}
	v.drawBehind(c, at)
	v.drawPane(c, box{side, v.px(4), pane, c.H - v.px(14)}, compact)

	inside := box{at.X + v.px(margin), v.px(20), c.W - at.X - 2*v.px(margin), c.H - v.px(20) - v.px(24)}
	switch v.page {
	case screensPage:
		v.drawScreens(c, inside)
	case connectionPage:
		v.drawConnection(c, inside)
	case settingsPage:
		v.drawSettings(c, inside)
	}
	v.drawNote(c, box{at.X, 0, c.W - at.X, c.H})
}

func (v *view) drawBehind(c *canvas, at box) {
	want := behind{c.W, c.H, at.X, v.page, v.theme, v.scale}
	if v.behind == nil || v.behindFor != want {
		b := newCanvas(c.W, c.H)
		b.clear(v.theme.Window)
		radius := float64(v.px(8))
		b.fill(at, radius, v.theme.Page)
		b.glow(at, radius, v.px(260), toneOf(v.pageGlyph(v.page)), 0.14)
		b.outline(at, radius, max(1, v.px(1)), v.theme.CardStroke)
		v.behind, v.behindFor = b, want
	}
	copy(c.Pix, v.behind.Pix)
}

func (v *view) pageGlyph(p page) string {
	return [...]string{glyphScreen, glyphConnection, glyphSettings}[p]
}

func (v *view) pageName(p page) string {
	return [...]string{v.words.Screens, v.words.Connection, v.words.Settings}[p]
}

func (v *view) drawPane(c *canvas, pane box, compact bool) {
	height := v.px(36)
	item := func(p page, y int) {
		id := fmt.Sprint(idPages, p)
		h := v.add(id, v.pageName(p), tabButton, box{pane.X, y, pane.W, height})
		radius := float64(v.px(4))
		switch {
		case v.page == p:
			c.fill(h.Box, radius, v.theme.Hover)
			c.fill(box{h.Box.X, y + (height-v.px(16))/2, v.px(3), v.px(16)}, 1.5*v.scale, v.theme.Accent)
		case v.hover == id:
			c.fill(h.Box, radius, v.theme.Pressed)
		}
		glyph := v.pageGlyph(p)
		c.write(v.letters, glyph, v.icon(18), box{pane.X + v.px(9), y, v.px(26), height}, toneOf(glyph), center)
		if !compact {
			c.write(v.letters, v.pageName(p), v.face(14, false), box{pane.X + v.px(46), y, pane.W - v.px(54), height}, v.theme.Text, left)
		}
		v.drawFocus(c, h, radius)
	}
	item(screensPage, pane.Y)
	item(connectionPage, pane.Y+height+v.px(2))

	line := box{pane.X, pane.bottom() - v.px(20), pane.W, v.px(20)}
	item(settingsPage, line.Y-v.px(10)-height)
	text, on := v.statusText()
	dot := inactiveDot
	if on {
		dot = activeDot
	}
	size := v.px(8)
	c.fill(box{line.X + v.px(18), line.Y + (line.H-size)/2, size, size}, float64(size)/2, dot)
	if !compact {
		c.write(v.letters, text, v.face(12, false), box{line.X + v.px(46), line.Y, line.W - v.px(50), line.H}, v.theme.Quiet, left)
	}
}

func (v *view) statusText() (string, bool) {
	s := v.status
	switch {
	case s.Link == NotRunning:
		return v.words.NotRunning, false
	case s.Link == Starting:
		return v.words.Starting, false
	case v.state.Server():
		return v.machines(), s.Machines > 0
	case s.Link == Linked:
		return v.linkedTo(), true
	}
	return v.words.Searching, false
}

func (v *view) machines() string {
	switch n := v.status.Machines; n {
	case 0:
		return v.words.Waiting
	case 1:
		return v.words.OneMachine
	default:
		return fmt.Sprintf(v.words.ManyMachines, n)
	}
}

func (v *view) linkedTo() string {
	if v.status.Server == "" {
		return v.words.LinkedToSome
	}
	return fmt.Sprintf(v.words.LinkedTo, v.status.Server)
}

func (v *view) drawHeader(c *canvas, b box) box {
	size := v.px(46)
	glyph := v.pageGlyph(v.page)
	v.drawVivid(c, box{b.X, b.Y, size, size}, glyph)
	c.write(v.letters, v.pageName(v.page), v.title(), box{b.X + size + v.px(14), b.Y, b.W - size - v.px(14), size}, v.theme.Text, left)
	used := size + v.px(18)
	return box{b.X, b.Y + used, b.W, b.H - used}
}

func (v *view) drawVivid(c *canvas, b box, glyph string) {
	from := toneOf(glyph)
	to := from.darker(0.72)
	const cos, sin = 0.5, 0.866
	c.paint(b, 0.24*float64(b.W), func(x, y int) colour {
		t := (float64(x-b.X)*cos + float64(y-b.Y)*sin) / float64(b.W)
		return mix(from, to, t)
	})
	c.write(v.letters, glyph, face{Family: iconFamily, Size: float64(b.W) / 2}, b, 0xFFFFFFFF, center)
}

func (v *view) drawTinted(c *canvas, b box, glyph string, share float64) {
	tone := toneOf(glyph)
	c.fill(b, 0.24*float64(b.W), tone.faded(0.14*share))
	c.write(v.letters, glyph, face{Family: iconFamily, Size: float64(b.W) / 2}, b, tone.faded(share), center)
}

func (v *view) drawCard(c *canvas, b box, stroke colour) {
	radius := float64(v.px(8))
	c.fill(b, radius, v.theme.Card)
	c.outline(b, radius, max(1, v.px(1)), stroke)
}

func (v *view) drawFocus(c *canvas, h hot, radius float64) {
	if v.keyboard && v.focus == h.ID {
		c.outline(h.Box, radius, v.px(2), v.theme.Text)
	}
}

func (v *view) buttonWidth(glyph, label string) int {
	w, _ := v.letters.size(label, v.face(14, false))
	w += v.px(24)
	if glyph != "" {
		w += v.px(22)
	}
	return w
}

func (v *view) drawButton(c *canvas, id, name, glyph, label string, b box) {
	h := v.add(id, name, pushButton, b)
	radius := float64(v.px(4))
	face := v.theme.Button
	switch {
	case v.pressed == id && v.hover == id:
		face = v.theme.ButtonPressed
	case v.hover == id:
		face = v.theme.ButtonHover
	}
	c.fill(b, radius, face)
	thin := max(1, v.px(1))
	c.outline(b, radius, thin, v.theme.ButtonStroke)
	c.fill(box{b.X + v.px(3), b.bottom() - thin, b.W - 2*v.px(3), thin}, 0, v.theme.ButtonLip)
	inside := box{b.X + v.px(12), b.Y, b.W - 2*v.px(12), b.H}
	if glyph != "" {
		c.write(v.letters, glyph, v.icon(14), box{inside.X, inside.Y, v.px(16), inside.H}, v.theme.Text, left)
		inside.X += v.px(22)
		inside.W -= v.px(22)
	}
	c.write(v.letters, label, v.face(14, false), inside, v.theme.Text, left)
	v.drawFocus(c, h, radius)
}

func (v *view) drawSwitch(c *canvas, id, name string, on bool, b box) {
	word := v.words.Off
	if on {
		word = v.words.On
	}
	h := v.add(id, name+": "+word, switchButton, b)
	track := box{b.right() - v.px(40) - v.px(4), b.Y + (b.H-v.px(20))/2, v.px(40), v.px(20)}
	c.write(v.letters, word, v.face(14, false), box{b.X + v.px(4), b.Y, track.X - b.X - v.px(14), b.H}, v.theme.Text, right)

	size, round := v.px(12), float64(track.H)/2
	if v.hover == id {
		size = v.px(14)
	}
	knob := box{track.X + (track.H-size)/2, track.Y + (track.H-size)/2, size, size}
	if on {
		c.fill(track, round, v.theme.Accent)
		knob.X = track.right() - (track.H-size)/2 - size
		c.fill(knob, float64(size)/2, v.theme.OnAccent)
	} else {
		c.fill(track, round, v.theme.Hover)
		c.outline(track, round, max(1, v.px(1)), v.theme.SwitchStroke)
		c.fill(knob, float64(size)/2, v.theme.Quiet)
	}
	v.drawFocus(c, h, float64(v.px(4)))
}

func (v *view) pillWidth(text string) int {
	w, _ := v.letters.size(text, v.face(12, false))
	return w + v.px(16)
}

func (v *view) drawPill(c *canvas, text string, b box) {
	c.fill(b, float64(v.px(4)), v.theme.Hover)
	c.write(v.letters, text, v.face(12, false), b.inset(v.px(2)), v.theme.Quiet, center)
}

func (v *view) drawNote(c *canvas, b box) {
	if v.note == "" {
		return
	}
	text := v.face(14, false)
	longest := min(v.px(620), b.W-v.px(40)) - v.px(60)
	parts := lines(v.letters, v.note, text, longest)
	widest := 0
	for _, s := range parts {
		w, _ := v.letters.size(s, text)
		widest = max(widest, w)
	}
	line := v.px(20)
	size := box{W: min(widest, longest) + v.px(60), H: len(parts)*line + v.px(22)}
	at := box{b.X + (b.W-size.W)/2, b.bottom() - size.H - v.px(20), size.W, size.H}
	radius := float64(v.px(8))
	c.shadow(at, radius, v.px(18), 0.22)
	c.fill(at, radius, v.theme.Float)
	c.outline(at, radius, max(1, v.px(1)), v.theme.CardStroke)
	glyph, tone := glyphSuccess, activeDot
	if v.noteBad {
		glyph, tone = glyphWarning, warningMark
	}
	c.write(v.letters, glyph, v.icon(16), box{at.X + v.px(14), at.Y, v.px(20), at.H}, tone, center)
	for i, s := range parts {
		c.write(v.letters, s, text, box{at.X + v.px(44), at.Y + v.px(11) + i*line, longest, line}, v.theme.Text, left)
	}
}

func (v *view) hotAt(x, y int) *hot {
	for i := len(v.hots) - 1; i >= 0; i-- {
		if v.hots[i].Box.contains(x, y) {
			return &v.hots[i]
		}
	}
	return nil
}
