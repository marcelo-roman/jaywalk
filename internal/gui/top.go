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

	captionsFrom = 920
)

func (v *view) drawTop(c *canvas) {
	bar := box{v.px(topMargin), (v.px(topHeight) - v.px(topControl)) / 2, c.W - 2*v.px(topMargin), v.px(topControl)}
	if v.page == screensPage {
		room := v.drawTopButtons(c, bar)
		v.drawState(c, room)
		return
	}
	v.drawIcon(c, push{ID: fmt.Sprint(idPages, int(screensPage)), Name: v.words.Back, Glyph: glyphBack}, box{bar.X, bar.Y, bar.H, bar.H})
	rest := v.drawPause(c, v.drawGear(c, bar))
	if v.page == filesPage {
		title := box{bar.X + bar.H + v.px(14), bar.Y, rest.right() - bar.X - bar.H - v.px(14), bar.H}
		c.write(v.letters, v.pageName(filesPage), v.face(18, true), title, v.theme.Text, left)
		return
	}
	v.drawTabs(c, bar)
}

func (v *view) drawTopButtons(c *canvas, bar box) box {
	bar = v.drawTools(c, v.drawPause(c, v.drawGear(c, bar)))
	if v.state.Server && v.status.Link == Linked && !v.alone() {
		bar = v.drawTool(c, push{ID: idAdd, Name: v.words.AddMachine, Glyph: glyphAdd, Label: v.words.AddMachine}, bar)
	}
	return bar
}

func (v *view) drawGear(c *canvas, bar box) box {
	p := push{ID: fmt.Sprint(idPages, int(settingsPage)), Name: v.words.Settings, Glyph: glyphSettings, Label: v.words.Settings}
	if v.page != screensPage && v.page != filesPage {
		p.ID, p.Name, p.Primary = fmt.Sprint(idPages, int(screensPage), ":"), v.words.Close, true
	}
	bar = v.drawTool(c, p, bar)
	if phase := v.status.Update.Phase; phase == update.Found || phase == update.Ready {
		size, gear := v.px(8), v.find(p.ID).Box
		c.fill(box{gear.right() - size - v.px(4), gear.Y + v.px(4), size, size}, float64(size)/2, v.theme.Accent)
	}
	return bar
}

func (v *view) drawTools(c *canvas, bar box) box {
	w := v.words
	bar = v.drawTool(c, push{ID: fmt.Sprint(idPages, int(aboutPage)), Name: w.About, Glyph: glyphInfo, Label: w.About}, bar)
	bar = v.drawTool(c, push{ID: fmt.Sprint(idPages, int(diagnosisPage)), Name: w.Diagnosis, Glyph: glyphDiagnosis, Label: w.Diagnosis}, bar)
	return v.drawTool(c, push{ID: idTour, Name: w.SeeTour, Glyph: glyphHelp, Label: w.Tutorial}, bar)
}

func (v *view) drawTool(c *canvas, p push, bar box) box {
	gap := v.px(4)
	if c.W < v.px(captionsFrom) {
		p.Label = ""
		v.drawIcon(c, p, box{bar.right() - bar.H, bar.Y, bar.H, bar.H})
		bar.W -= bar.H + v.px(6)
		return bar
	}
	f := v.face(11, false)
	wide, _ := v.letters.size(p.Label, f)
	wide = max(wide+v.px(16), v.px(58))
	at := box{bar.right() - wide, bar.Y - v.px(6), wide, bar.H + v.px(12)}
	h := v.add(p.ID, p.Name, pushButton, at)
	v.hots[len(v.hots)-1].Tip = p.Name
	radius := float64(v.px(8))
	over := v.motion.fade("over "+p.ID, v.hover == p.ID, quick)
	down := v.motion.fade("down "+p.ID, v.pressed == p.ID && v.hover == p.ID, quick)
	c.fill(at, radius, v.theme.Hover.faded(over))
	if p.Primary {
		c.fill(at, radius, v.theme.Accent.faded(0.14))
		c.outline(at, radius, max(1, v.px(1)), v.theme.Accent.faded(0.5))
	}
	c.write(v.letters, p.Glyph, v.icon(19), box{at.X, at.Y + v.px(5) - int(over*float64(v.px(1))), at.W, v.px(24)}, mix(v.theme.Text, toneOf(p.Glyph), 0.75).faded(1-0.3*down), center)
	c.write(v.letters, p.Label, f, box{at.X, at.Y + v.px(29), at.W, v.px(15)}, v.theme.Text, center)
	v.drawFocus(c, h, radius)
	bar.W -= wide + gap
	return bar
}

func (v *view) drawPause(c *canvas, bar box) box {
	w := v.words
	switch {
	case v.status.Link == NotRunning:
		return bar
	case !v.status.Paused:
		name := w.Pause
		if key := hotkeyName(v.state.Hotkeys.Pause); v.state.Server && key != "" {
			name += " (" + key + ")"
		}
		return v.drawTool(c, push{ID: idPause, Name: name, Glyph: glyphPause, Label: w.Pause}, bar)
	}
	resume := push{ID: idPause, Name: w.Resume, Glyph: glyphResume, Label: w.Resume, Primary: true}
	if v.page != screensPage {
		return v.drawTool(c, resume, bar)
	}
	width := v.buttonWidth(resume.Glyph, resume.Label)
	v.drawButton(c, resume, box{bar.right() - width, bar.Y, width, bar.H})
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
	pages := []page{connectionPage, settingsPage, privacyPage, diagnosisPage, aboutPage}
	names := []string{v.words.Connection, v.words.General, v.words.Privacy, v.words.Diagnosis, v.words.About}
	f, edge := v.face(13, false), v.px(3)
	widths, all := make([]int, len(pages)), 2*edge
	for i, name := range names {
		wide, _ := v.letters.size(name, f)
		widths[i] = wide + v.px(50)
		all += widths[i]
	}
	mark := v.px(24)
	if c.W < v.px(captionsFrom) {
		mark = 0
		for i := range widths {
			widths[i] -= v.px(28)
			all -= v.px(28)
		}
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
		if mark > 0 {
			c.write(v.letters, v.pageGlyph(p), v.icon(15), box{at.X + v.px(13), at.Y, v.px(18), at.H}, toneOf(v.pageGlyph(p)), center)
		}
		c.write(v.letters, names[i], f, box{at.X + v.px(11) + mark, at.Y, at.W - mark - v.px(13), at.H}, v.theme.Text, left)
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
