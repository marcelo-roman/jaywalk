package gui

import (
	"fmt"

	"github.com/marcelo-roman/jaywalk/internal/update"
)

const (
	topHeight   = 64
	topMargin   = 16
	topControl  = 36
	columnWidth = 820
	tipHeight   = 28
)

func (v *view) drawTop(c *canvas) {
	bar := box{v.px(topMargin), (v.px(topHeight) - v.px(topControl)) / 2, c.W - 2*v.px(topMargin), v.px(topControl)}
	if v.page == screensPage {
		room := v.drawTopButtons(c, bar)
		v.drawState(c, room)
		return
	}
	v.drawIcon(c, push{ID: fmt.Sprint(idPages, int(screensPage)), Name: v.words.Back, Glyph: glyphBack}, box{bar.X, bar.Y, bar.H, bar.H})
	v.drawPause(c, v.drawGear(c, bar))
	v.drawTabs(c, bar)
}

func (v *view) drawTopButtons(c *canvas, bar box) box {
	gap := v.px(6)
	bar = v.drawHelp(c, v.drawPause(c, v.drawGear(c, bar)))
	if v.state.Server && v.status.Link == Linked && !v.alone() {
		width := v.buttonWidth(glyphAdd, v.words.AddMachine)
		v.drawButton(c, push{ID: idAdd, Name: v.words.AddMachine, Glyph: glyphAdd, Label: v.words.AddMachine}, box{bar.right() - width, bar.Y, width, bar.H})
		bar.W -= width + gap
	}
	return bar
}

func (v *view) drawGear(c *canvas, bar box) box {
	gear := box{bar.right() - bar.H, bar.Y, bar.H, bar.H}
	p := push{ID: fmt.Sprint(idPages, int(settingsPage)), Name: v.words.Settings, Glyph: glyphSettings}
	if v.page != screensPage {
		p = push{ID: fmt.Sprint(idPages, int(screensPage), ":"), Name: v.words.Close, Glyph: glyphSettings, Primary: true}
	}
	v.drawIcon(c, p, gear)
	if phase := v.status.Update.Phase; phase == update.Found || phase == update.Ready {
		size := v.px(8)
		c.fill(box{gear.right() - size - v.px(4), gear.Y + v.px(4), size, size}, float64(size)/2, v.theme.Accent)
	}
	bar.W -= gear.W + v.px(6)
	return bar
}

func (v *view) drawHelp(c *canvas, bar box) box {
	v.drawIcon(c, push{ID: idTour, Name: v.words.SeeTour, Glyph: glyphHelp}, box{bar.right() - bar.H, bar.Y, bar.H, bar.H})
	bar.W -= bar.H + v.px(6)
	return bar
}

func (v *view) drawPause(c *canvas, bar box) box {
	if v.status.Link == NotRunning {
		return bar
	}
	width := bar.H
	if v.status.Paused {
		width = v.buttonWidth(glyphResume, v.words.Resume)
		v.drawButton(c, push{ID: idPause, Name: v.words.Resume, Glyph: glyphResume, Label: v.words.Resume, Primary: true}, box{bar.right() - width, bar.Y, width, bar.H})
	} else {
		name := v.words.Pause
		if key := hotkeyName(v.state.Hotkeys.Pause); v.state.Server && key != "" {
			name += " (" + key + ")"
		}
		v.drawIcon(c, push{ID: idPause, Name: name, Glyph: glyphPause}, box{bar.right() - width, bar.Y, width, bar.H})
	}
	bar.W -= width + v.px(6)
	return bar
}

func (v *view) drawState(c *canvas, room box) {
	text, on := v.statusText()
	f := v.face(13, true)
	wide, _ := v.letters.size(text, f)
	pill := box{room.X, room.Y, min(wide+v.px(48), room.W), room.H}
	id := fmt.Sprint(idPages, int(connectionPage))
	h := v.add(id, text+", "+v.words.Connection, pushButton, pill)
	radius := float64(pill.H) / 2
	c.fill(pill, radius, v.theme.Button)
	c.fill(pill, radius, v.theme.Hover.faded(v.motion.fade("over "+id, v.hover == id, quick)))
	c.outline(pill, radius, max(1, v.px(1)), v.theme.CardStroke)
	dot := mix(inactiveDot, activeDot, v.motion.fade("linked", on, calm))
	if v.status.Paused || v.problem() != nil {
		dot = warningMark
	}
	size := v.px(9)
	c.fill(box{pill.X + v.px(16), pill.Y + (pill.H-size)/2, size, size}, float64(size)/2, dot)
	c.write(v.letters, text, f, box{pill.X + v.px(33), pill.Y, pill.W - v.px(45), pill.H}, v.theme.Text, left)
	v.drawFocus(c, h, radius)
}

func (v *view) drawTabs(c *canvas, bar box) {
	pages := []page{connectionPage, settingsPage, aboutPage}
	names := []string{v.words.Connection, v.words.General, v.words.About}
	f, edge := v.face(13, false), v.px(3)
	widths, all := make([]int, len(pages)), 2*edge
	for i, name := range names {
		wide, _ := v.letters.size(name, f)
		widths[i] = wide + v.px(50)
		all += widths[i]
	}
	track := bar.centered(all, bar.H)
	radius := float64(track.H) / 2
	c.fill(track, radius, v.theme.Hover)
	c.outline(track, radius, max(1, v.px(1)), v.theme.CardStroke)
	spots, x := make([]box, len(pages)), track.X+edge
	for i, wide := range widths {
		spots[i] = box{x, track.Y + edge, wide, track.H - 2*edge}
		x += wide
	}
	for i, p := range pages {
		if p == v.page {
			at := spots[i]
			at.X = track.X + int(v.motion.slide("tab", float64(at.X-track.X), calm*1.2))
			at.W = int(v.motion.slide("tab width", float64(at.W), calm*1.2))
			c.shadow(at, float64(at.H)/2, v.px(4), 0.1)
			lit := v.theme.Float
			if v.theme.Dark {
				lit = 0x26FFFFFF
			}
			c.fill(at, float64(at.H)/2, lit)
		}
	}
	for i, p := range pages {
		id, at := fmt.Sprint(idPages, int(p)), spots[i]
		name := v.pageName(p)
		if p == v.page {
			name += ": " + v.words.On
		}
		h := v.add(id, name, pushButton, at)
		c.fill(at, float64(at.H)/2, v.theme.Hover.faded(v.motion.fade("over "+id, v.hover == id && p != v.page, quick)))
		c.write(v.letters, v.pageGlyph(p), v.icon(15), box{at.X + v.px(13), at.Y, v.px(18), at.H}, toneOf(v.pageGlyph(p)), center)
		c.write(v.letters, names[i], f, box{at.X + v.px(37), at.Y, at.W - v.px(45), at.H}, v.theme.Text, left)
		v.drawFocus(c, h, float64(at.H)/2)
	}
}

func (v *view) drawIcon(c *canvas, p push, b box) {
	h := v.add(p.ID, p.Name, pushButton, b)
	v.hots[len(v.hots)-1].Tip = p.Name
	radius := float64(v.px(8))
	over := v.motion.fade("over "+p.ID, v.hover == p.ID, quick)
	down := v.motion.fade("down "+p.ID, v.pressed == p.ID && v.hover == p.ID, quick)
	c.fill(b, radius, v.theme.Button)
	c.fill(b, radius, v.theme.Hover.faded(over))
	c.outline(b, radius, max(1, v.px(1)), v.theme.CardStroke)
	if p.Primary {
		c.fill(b, radius, v.theme.Accent.faded(0.14))
		c.outline(b, radius, max(1, v.px(1)), v.theme.Accent.faded(0.5))
	}
	tone := v.theme.Text
	if p.Tone != 0 {
		tone = p.Tone
	}
	c.write(v.letters, p.Glyph, v.icon(16), b, tone.faded(1-0.3*down), center)
	v.drawFocus(c, h, radius)
}

func (v *view) drawTip(c *canvas) {
	for _, h := range v.hots {
		if h.Tip == "" {
			continue
		}
		pointed := v.pressed == "" && (v.hover == h.ID || v.keyboard && v.focus == h.ID)
		if !pointed {
			continue
		}
		share := between(v.motion.appear("tip "+h.ID, slow), 0.8, 0.98)
		if share == 0 {
			return
		}
		f := v.face(12, false)
		wide, _ := v.letters.size(h.Tip, f)
		at := box{0, h.Box.bottom() + v.px(6), min(wide+v.px(20), c.W-v.px(16)), v.px(tipHeight)}
		if h.Box.Y > c.H/2 {
			at.Y = h.Box.Y - v.px(6) - at.H
		}
		at.X = min(max(h.Box.X+(h.Box.W-at.W)/2, v.px(8)), c.W-at.W-v.px(8))
		radius := float64(v.px(6))
		c.shadow(at, radius, v.px(8), 0.16*share)
		c.fill(at, radius, v.theme.Float.faded(share))
		c.outline(at, radius, max(1, v.px(1)), v.theme.CardStroke.faded(share))
		c.write(v.letters, h.Tip, f, at.inset(v.px(2)), v.theme.Text.faded(share), center)
		return
	}
}
