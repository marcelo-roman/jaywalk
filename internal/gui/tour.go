package gui

import (
	"fmt"
	"math"
	"strings"
)

const (
	idTour     = "tour"
	idTourSkip = "tour skip"
	idTourBack = "tour back"
	idTourNext = "tour next"
	idTourStep = "tour step:"
	tourWidth  = 640
	sceneTall  = 236
)

type step uint8

const (
	crossStep step = iota
	addStep
	arrangeStep
	shareStep
	keysStep
	administratorStep
	roleStep
)

type tour struct {
	at    int
	since float64
	fresh bool
}

func (v *view) settled() bool {
	if v.state.Server {
		return len(v.state.Desk.Names()) > 1
	}
	return v.state.Paired != "" || v.state.HasSecret
}

func (v *view) startTour() { v.tour = &tour{fresh: true} }

func (v *view) welcomes() bool { return !v.state.TourSeen && !v.settled() }

func (v *view) steps() []step {
	all := []step{crossStep, addStep, arrangeStep, shareStep}
	if v.state.Hotkeys.Home != "" && v.state.Hotkeys.Pause != "" {
		all = append(all, keysStep)
	}
	if v.status.Administrator != NeverAsks {
		all = append(all, administratorStep)
	}
	if !v.settled() {
		all = append(all, roleStep)
	}
	return all
}

func (v *view) turnTo(at int) {
	if v.tour != nil {
		v.tour.at, v.tour.fresh = min(max(at, 0), len(v.steps())-1), true
	}
}

func (v *view) offersToAdd() bool {
	return v.tour != nil && v.state.Server && v.steps()[v.tour.at] == roleStep
}

func (v *view) touring() bool { return v.tour != nil && v.sheet() == nil }

func (v *view) stepText(s step) (title, detail string) {
	w := v.words
	text := [...]string{w.TourCross, w.TourAdd, w.TourArrange, w.TourShare, w.TourKeys, w.TourAdministrator, w.TourRole}[s]
	if s == keysStep {
		text = fmt.Sprintf(text, hotkeyName(v.state.Hotkeys.Home), hotkeyName(v.state.Hotkeys.Pause))
	}
	return headAndBody(text)
}

func (v *view) drawTour(c *canvas) {
	shown := v.touring()
	share := v.motion.fade("tour", shown, quick)
	if !shown {
		return
	}
	c.fill(box{0, 0, c.W, c.H}, 0, colour(0xFF000000).faded(0.45*share))
	v.hots = v.hots[:0]
	all := v.steps()
	v.tour.at = min(v.tour.at, len(all)-1)
	if v.tour.fresh {
		v.tour.since, v.tour.fresh = v.motion.clock, false
	}
	now := all[v.tour.at]

	edge, line, foot := v.px(24), v.px(20), v.px(34)
	width := min(v.px(tourWidth), c.W-2*edge)
	inside, f := width-2*edge, v.face(14, false)
	most := 0
	for _, s := range all {
		_, detail := v.stepText(s)
		most = max(most, len(lines(v.letters, detail, f, inside)))
	}
	rest := v.px(20+28+8) + most*line + v.px(18) + foot + v.px(20)
	scene := min(v.px(sceneTall), c.H-v.px(24)-rest)
	at := box{(c.W - width) / 2, (c.H-scene-rest)/2 + int((1-share)*float64(v.px(16))), width, scene + rest}

	radius := float64(v.px(14))
	c.shadow(at, radius, v.px(30), 0.32*share)
	c.fill(at, radius, v.theme.Float)
	undo := c.within(box{at.X, at.Y, at.W, scene})
	stage := box{at.X, at.Y, at.W, scene}
	c.gradient(box{at.X, at.Y, at.W, at.H}, radius, mix(v.theme.Float, toneOf(v.stepGlyph(now)), 0.3), mix(v.theme.Float, v.theme.Accent, 0.08), 1)
	v.drawStage(c, stage, now)
	undo()
	c.fill(box{at.X, at.Y + scene, at.W, max(1, v.px(1))}, 0, v.theme.Divider)
	c.outline(at, radius, max(1, v.px(1)), v.theme.CardStroke)

	title, detail := v.stepText(now)
	seen := smooth(v.motion.appear(fmt.Sprint("tour text ", now), calm))
	text := box{at.X + edge, at.Y + scene + v.px(20) + int((1-seen)*float64(v.px(8))), inside, v.px(28)}
	c.write(v.letters, title, v.face(20, true), text, v.theme.Text.faded(seen), center)
	text.Y += v.px(28 + 8)
	for _, s := range lines(v.letters, detail, f, inside) {
		c.write(v.letters, s, f, box{text.X, text.Y, inside, line}, v.theme.Quiet.faded(seen), center)
		text.Y += line
	}
	v.drawTourFoot(c, box{at.X + edge, at.bottom() - v.px(20) - foot, inside, foot}, len(all))
}

func (v *view) stepGlyph(s step) string {
	return [...]string{glyphMouse, glyphConnection, glyphScreen, glyphFile, glyphKeyboard, glyphShield, glyphScreen}[s]
}

func (v *view) drawTourFoot(c *canvas, b box, count int) {
	w, last := v.words, v.tour.at == count-1
	button := func(p push, x int, fromRight bool) int {
		wide := max(v.buttonWidth(p.Glyph, p.Label), v.px(84))
		if fromRight {
			x -= wide
		}
		v.drawButton(c, p, box{x, b.Y, wide, b.H})
		return x
	}
	end := push{ID: idTourSkip, Name: w.Skip, Label: w.Skip}
	next := push{ID: idTourNext, Name: w.Next, Label: w.Next, Primary: true}
	if last {
		next.Name, next.Label = w.Done, w.Done
		if v.offersToAdd() {
			next = push{ID: idAdd, Name: w.AddMachine, Glyph: glyphAdd, Label: w.AddMachine, Primary: true}
			end.Name, end.Label = w.Later, w.Later
		}
	}
	if !last || next.ID == idAdd {
		button(end, b.X, false)
	}
	x := button(next, b.right(), true)
	if v.tour.at > 0 {
		v.drawIcon(c, push{ID: idTourBack, Name: w.Back, Glyph: glyphBack}, box{x - v.px(8) - b.H, b.Y, b.H, b.H})
	}

	spot := v.px(18)
	x = b.X + (b.W-count*spot)/2
	for i := range count {
		id := fmt.Sprint(idTourStep, i)
		name := fmt.Sprintf(w.StepOf, i+1, count)
		h := v.add(id, name, pushButton, box{x + i*spot, b.Y + (b.H-spot)/2, spot, spot})
		v.hots[len(v.hots)-1].Tip = name
		on := v.motion.fade(id, i == v.tour.at, calm)
		over := v.motion.fade("over "+id, v.hover == id, quick)
		size := v.px(7) + int(over*float64(v.px(2)))
		dot := h.Box.centered(size+int(on*float64(v.px(7))), size)
		c.fill(dot, float64(size)/2, mix(v.theme.SwitchStroke.faded(0.5), v.theme.Accent, on))
		v.drawFocus(c, h, float64(spot)/2)
	}
}

func (v *view) playing(seconds, rest float64) float64 {
	if v.motion.still {
		return rest
	}
	v.motion.loops = true
	return math.Mod(max(v.motion.clock-v.tour.since, 0), seconds) / seconds
}

func (v *view) drawStage(c *canvas, b box, now step) {
	switch now {
	case crossStep:
		v.sceneCross(c, b)
	case addStep:
		v.sceneAdd(c, b)
	case arrangeStep:
		v.sceneArrange(c, b)
	case shareStep:
		v.sceneShare(c, b)
	case keysStep:
		v.sceneKeys(c, b)
	case administratorStep:
		v.sceneAdministrator(c, b)
	case roleStep:
		v.drawRoleChoice(c, b)
	}
}

func (v *view) couple(b box, tall int) (one, two box) {
	wide, gap := tall*16/10, v.px(tileGap)*2
	one = box{b.X + (b.W-2*wide-gap)/2, b.Y + (b.H-tall)/2, wide, tall}
	return one, one.moved(wide+gap, 0)
}

func (v *view) lit(c *canvas, b box, tone colour, share float64) {
	v.drawMonitor(c, b, tone, 0.55+0.45*share)
	c.outline(b.inset(-v.px(2)), float64(v.px(9)), v.px(2), v.theme.Accent.faded(share))
}

func (v *view) paper(c *canvas, b box, share float64) {
	c.shadow(b, float64(v.px(6)), v.px(8), 0.25*share)
	c.fill(b, float64(v.px(6)), colour(0xFFFFFFFF).faded(share))
}

const ink = colour(0xFF1B1F24)

func (v *view) token(c *canvas, x, y float64, glyph string, tone colour, share float64) {
	size := v.px(34)
	at := box{int(x) - size/2, int(y) - size/2, size, size}
	v.paper(c, at, share)
	c.write(v.letters, glyph, v.icon(17), at, tone.faded(share), center)
}

func along(from, to, t float64) float64 { return from + (to-from)*t }

func (v *view) sceneCross(c *canvas, b box) {
	one, two := v.couple(b, b.H*58/100)
	t := v.playing(6, 0.62)
	across := between(t, 0.08, 0.34) - between(t, 0.84, 0.98)
	there := between(across, 0.45, 0.6)
	v.lit(c, one, orange, 1-there)
	v.lit(c, two, blue, there)

	word := []rune(v.words.TourHello)
	typed := int(math.Round(between(t, 0.42, 0.62) * float64(len(word))))
	note := box{two.X + two.W*18/100, two.Y + two.H*20/100, two.W * 64 / 100, v.px(34)}
	open := between(t, 0.34, 0.4) * (1 - between(t, 0.82, 0.88))
	v.paper(c, note, open)
	text := string(word[:typed])
	if int(t*24)%2 == 0 || v.motion.still {
		text += "|"
	}
	c.write(v.letters, text, v.face(15, true), box{note.X + v.px(10), note.Y, note.W - v.px(16), note.H}, ink.faded(open), left)

	x := along(float64(one.X)+float64(one.W)*0.4, float64(two.X)+float64(two.W)*0.55, across)
	y := along(float64(one.Y)+float64(one.H)*0.45, float64(two.Y)+float64(two.H)*0.62, across)
	c.cursor(x, y, float64(v.px(28)), 1)
}

func (v *view) sceneAdd(c *canvas, b box) {
	one, two := v.couple(b, b.H*58/100)
	apart := v.px(26)
	one, two = one.moved(-apart, 0), two.moved(apart, 0)
	t := v.playing(6, 0.7)
	agreed := between(t, 0.58, 0.66)
	v.lit(c, one, orange, 1)
	v.lit(c, two, blue, agreed)

	digits := []rune("482915")
	size, gap := v.px(19), v.px(3)
	for i, m := range []box{one, two} {
		begin := 0.12 + 0.16*float64(i)
		all := len(digits)*size + (len(digits)-1)*gap + v.px(6)
		for n, d := range digits {
			x := m.X + (m.W-all)/2 + n*(size+gap)
			if n >= len(digits)/2 {
				x += v.px(6)
			}
			come := between(t, begin+0.03*float64(n), begin+0.03*float64(n)+0.05)
			at := box{x, m.Y + m.H/2 - v.px(16) + int((1-come)*float64(v.px(8))), size, v.px(30)}
			c.fill(at, float64(v.px(4)), colour(0xFFFFFFFF).faded(0.95*come))
			c.write(v.letters, string(d), v.face(16, true), at, ink.faded(come), center)
		}
	}
	middle := box{b.X + b.W/2, b.Y + b.H/2, 0, 0}
	for i := range 3 {
		beat := 0.5 + 0.5*math.Sin(2*math.Pi*(t*6-float64(i)*0.2))
		dot := box{middle.X + (i-1)*v.px(12), middle.Y, 0, 0}.inset(-v.px(3))
		c.fill(dot, float64(dot.W)/2, v.theme.Accent.faded((0.3+0.7*beat)*(1-agreed)))
	}
	badge := middle.inset(-int(float64(v.px(18)) * agreed))
	c.fill(badge, float64(badge.W)/2, green)
	if agreed > 0.5 {
		c.write(v.letters, glyphSuccess, v.icon(16), badge, 0xFFFFFFFF, center)
	}
}

func (v *view) sceneArrange(c *canvas, b box) {
	tall := b.H * 46 / 100
	wide, gap := tall*16/10, v.px(tileGap)*2
	main := box{b.X + (b.W-wide)/2, b.Y + (b.H-tall)/2 + v.px(8), wide, tall}
	small := box{0, 0, wide * 72 / 100, tall * 72 / 100}
	t := v.playing(6, 0.68)
	pulled := between(t, 0.2, 0.55) - between(t, 0.9, 1)
	from := box{main.right() + gap, main.bottom() - small.H, small.W, small.H}
	to := box{main.X - gap - small.W, main.bottom() - small.H, small.W, small.H}
	held := between(t, 0.12, 0.18) * (1 - between(t, 0.56, 0.62))
	c.fill(to, float64(v.px(7)), v.theme.Accent.faded(0.16*held))
	c.outline(to, float64(v.px(7)), v.px(2), v.theme.Accent.faded(0.8*held))
	v.lit(c, main, orange, 0)
	moving := box{int(along(float64(from.X), float64(to.X), pulled)), from.Y - int(math.Sin(pulled*math.Pi)*float64(main.H)*0.62), small.W, small.H}
	c.shadow(moving, float64(v.px(7)), v.px(6)+int(held*float64(v.px(18))), 0.12+0.2*held)
	v.lit(c, moving, blue, held)
	docked := between(t, 0.56, 0.62) * (1 - between(t, 0.86, 0.9))
	door := box{main.X - gap/2 - v.px(2), to.Y + v.px(10), v.px(4), to.H - v.px(20)}
	c.fill(door.inset(-int(docked*(1-between(t, 0.62, 0.72))*float64(v.px(3)))), float64(v.px(2)), v.theme.Accent.faded(docked))
	c.write(v.letters, glyphKeyboard, v.icon(26), main, 0xFFFFFFFF, center)
	c.write(v.letters, glyphScreen, v.icon(20), moving, 0xFFFFFFFF, center)
	c.cursor(float64(moving.X)+float64(moving.W)*0.62, float64(moving.Y)+float64(moving.H)*0.6, float64(v.px(28)), 1)
}

func (v *view) sceneShare(c *canvas, b box) {
	one, two := v.couple(b, b.H*58/100)
	apart := v.px(30)
	one, two = one.moved(-apart, 0), two.moved(apart, 0)
	t := v.playing(6, 0.26)
	v.lit(c, one, orange, 0)
	v.lit(c, two, blue, 0)
	ax, bx := float64(one.X)+float64(one.W)/2, float64(two.X)+float64(two.W)/2
	y := float64(one.Y) + float64(one.H)/2
	fly := func(from, to, begin, end float64, glyph string, tone colour, name string) {
		way := between(t, begin+0.06, end-0.1)
		share := between(t, begin, begin+0.05) * (1 - between(t, end-0.03, end))
		x := along(from, to, way)
		up := math.Sin(way*math.Pi) * float64(one.H) * 0.42
		v.token(c, x, y-up, glyph, tone, share)
		if name != "" {
			f := v.face(12, true)
			wide, _ := v.letters.size(name, f)
			c.write(v.letters, name, f, box{int(x) - wide/2 - v.px(4), int(y-up) + v.px(22), wide + v.px(8), v.px(18)}, colour(0xFFFFFFFF).faded(share*max(1-6*way, 6*way-5, 0)), center)
		}
	}
	fly(ax, bx, 0.02, 0.5, glyphFile, teal, v.words.Files)
	fly(bx, ax, 0.52, 1, glyphClipboard, purple, "Ctrl+C  Ctrl+V")
}

func (v *view) sceneKeys(c *canvas, b box) {
	upper := box{b.X, b.Y + v.px(8), b.W, b.H * 60 / 100}
	one, two := v.couple(upper, upper.H*74/100)
	t := v.playing(5, 0.5)
	pressed := between(t, 0.36, 0.42) * (1 - between(t, 0.56, 0.62))
	home := between(t, 0.44, 0.6) - between(t, 0.92, 1)
	v.lit(c, one, orange, home)
	v.lit(c, two, blue, 1-home)
	x := along(float64(two.X)+float64(two.W)*0.5, float64(one.X)+float64(one.W)*0.45, home)
	c.cursor(x, float64(one.Y)+float64(one.H)*0.4, float64(v.px(26)), 1)

	f := v.face(14, true)
	keys := strings.Split(hotkeyName(v.state.Hotkeys.Home), "+")
	widths, all, gap := make([]int, len(keys)), -v.px(10), v.px(10)
	for i, k := range keys {
		wide, _ := v.letters.size(k, f)
		widths[i] = max(wide+v.px(26), v.px(44))
		all += widths[i] + gap
	}
	left, top := b.X+(b.W-all)/2, upper.bottom()+v.px(6)
	for i, k := range keys {
		down := int(math.Round(pressed * float64(v.px(4))))
		base := box{left, top + v.px(5), widths[i], v.px(40)}
		c.fill(base, float64(v.px(7)), mix(gray, v.theme.Accent, pressed))
		cap := box{left, top + down, widths[i], v.px(40)}
		c.fill(cap, float64(v.px(7)), 0xFFFFFFFF)
		c.outline(cap, float64(v.px(7)), max(1, v.px(1)), mix(gray.faded(0.6), v.theme.Accent, pressed))
		c.write(v.letters, k, f, cap, ink, center)
		left += widths[i] + gap
	}
}

func (v *view) sceneAdministrator(c *canvas, b box) {
	tall := b.H * 80 / 100
	m := box{b.X + (b.W-tall*17/10)/2, b.Y + (b.H-tall)/2, tall * 17 / 10, tall}
	t := v.playing(6, 0.4)
	allowed := between(t, 0.56, 0.64)
	v.lit(c, m, blue, allowed)
	window := box{m.X + m.W*10/100, m.Y + m.H*14/100, m.W * 50 / 100, m.H * 52 / 100}
	v.paper(c, window, 1)
	c.fill(box{window.X, window.Y + v.px(16), window.W, max(1, v.px(1))}, 0, 0x22000000)
	mark := box{window.X + window.W/2, window.Y + window.H/2 + v.px(8), 0, 0}.inset(-v.px(18))
	tone := mix(amber, green, allowed)
	c.fill(mark, float64(mark.W)/2, tone.faded(0.16))
	glyph := glyphShield
	if allowed > 0.5 {
		glyph = glyphSuccess
	}
	c.write(v.letters, glyph, v.icon(19), mark, tone, center)

	come := between(t, 0.12, 0.22) * (1 - between(t, 0.56, 0.62))
	say := box{m.right() - m.W*48/100 - v.px(8) + int((1-come)*float64(v.px(24))), m.bottom() - v.px(56), m.W * 48 / 100, v.px(46)}
	v.paper(c, say, come)
	v.drawBadge(c, box{say.X + v.px(8), say.Y + v.px(9), v.px(28), v.px(28)}, glyphShield, v.theme.Accent.faded(come))
	for i, wide := range []int{82, 60} {
		c.fill(box{say.X + v.px(44), say.Y + v.px(float64(14+12*i)), (say.W - v.px(54)) * wide / 100, v.px(5)}, float64(v.px(2)), ink.faded([]float64{0.7, 0.3}[i]*come))
	}
	way := between(t, 0.26, 0.48)
	x := along(float64(window.X)+float64(window.W)*0.7, float64(say.X)+float64(say.W)*0.6, way)
	y := along(float64(window.Y)+float64(window.H)*0.7, float64(say.Y)+float64(say.H)*0.5, way)
	if click := between(t, 0.5, 0.58); click > 0 && click < 1 {
		c.ring(x, y, float64(v.px(8))+click*float64(v.px(14)), float64(v.px(2)), v.theme.Accent.faded(1-click), 0, 1)
	}
	c.cursor(x, y, float64(v.px(26)), 1)
}

func (v *view) drawRoleChoice(c *canvas, b box) {
	w, gap, edge := v.words, v.px(14), v.px(24)
	wide := (b.W - 2*edge - gap) / 2
	for i, r := range []struct {
		id, glyph, title, detail string
		tone                     colour
		on                       bool
	}{
		{idServerRole, glyphKeyboard, w.HasThem, w.HasThemDetail, orange, v.state.Server},
		{idClientRole, glyphScreen, w.HasNot, w.HasNotDetail, blue, !v.state.Server},
	} {
		at := box{b.X + edge + i*(wide+gap), b.Y + edge, wide, b.H - 2*edge}
		name := r.title
		if r.on {
			name += ": " + w.On
		}
		h := v.add(r.id, name, pushButton, at)
		on, over := v.motion.fade("choose "+r.id, r.on, calm), v.motion.fade("over "+r.id, v.hover == r.id, quick)
		radius := float64(v.px(12))
		c.shadow(at, radius, v.px(8)+int(over*float64(v.px(8))), 0.12)
		c.fill(at, radius, v.theme.Float)
		c.fill(at, radius, v.theme.Hover.faded(over))
		c.fill(at, radius, v.theme.Accent.faded(0.08*on))
		c.outline(at, radius, max(1, v.px(1)), v.theme.CardStroke)
		c.outline(at, radius, v.px(2), v.theme.Accent.faded(on))
		tall := min(at.H-v.px(104), v.px(74))
		m := box{at.X + (at.W-tall*16/10)/2, at.Y + v.px(18), tall * 16 / 10, tall}
		if tall > v.px(24) {
			v.drawMonitor(c, m, r.tone, 0.55+0.45*max(on, over))
			c.write(v.letters, r.glyph, face{Family: iconFamily, Size: float64(tall) * 0.4}, m, 0xFFFFFFFF, center)
		}
		y := at.bottom() - v.px(74)
		c.write(v.letters, r.title, v.face(15, true), box{at.X + v.px(8), y, at.W - v.px(16), v.px(22)}, v.theme.Text, center)
		y += v.px(24)
		small := v.face(12, false)
		parts := lines(v.letters, r.detail, small, at.W-v.px(20))
		for _, s := range parts[:min(len(parts), 2)] {
			c.write(v.letters, s, small, box{at.X + v.px(10), y, at.W - v.px(20), v.px(17)}, v.theme.Quiet, center)
			y += v.px(17)
		}
		v.drawFocus(c, h, radius)
	}
}
