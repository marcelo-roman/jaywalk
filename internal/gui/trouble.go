package gui

import (
	"fmt"
	"strings"

	"github.com/marcelo-roman/jaywalk/internal/client"
)

type link uint8

const (
	seeking link = iota
	broken
	joined
)

type trouble struct {
	title   string
	steps   []string
	link    link
	retries bool
	buttons []push
}

func stepsOf(text string) []string { return strings.Split(text, "\n") }

func headAndBody(text string) (head, body string) {
	head, body, _ = strings.Cut(text, "\n")
	return head, body
}

func (v *view) toPage(p page, name, glyph string) push {
	return push{ID: fmt.Sprint(idPages, int(p), ":"), Name: name, Glyph: glyph, Label: name}
}

func (v *view) problem() *trouble {
	w := v.words
	if v.state.Server || v.status.Link != Searching && v.status.Link != Starting {
		return nil
	}
	setUp := v.toPage(connectionPage, w.SetUp, glyphConnection)
	kind := v.status.Problem
	if kind == client.WrongSecret && v.state.Paired != "" {
		kind = client.Removed
	}
	switch kind {
	case client.Nobody:
		return &trouble{title: w.ProblemNobody, steps: stepsOf(w.ProblemNobodySteps), link: seeking, retries: true, buttons: []push{setUp, v.toPage(diagnosisPage, w.Diagnosis, glyphDiagnosis)}}
	case client.Several:
		t := &trouble{title: w.ProblemSeveral, steps: stepsOf(w.ProblemSeveralSteps), link: seeking}
		for _, f := range v.status.Found[:min(len(v.status.Found), 3)] {
			t.buttons = append(t.buttons, push{ID: idUse + f.Name, Name: w.Use + ": " + f.Name, Glyph: glyphMachine, Label: shorten(v.letters, f.Name, v.face(14, false), v.px(110))})
		}
		if len(v.status.Found) != len(t.buttons) || len(t.buttons) == 0 {
			t.buttons = []push{setUp}
		}
		return t
	case client.Unreachable:
		return &trouble{title: w.ProblemUnreachable, steps: stepsOf(w.ProblemUnreachableSteps), link: broken, retries: true, buttons: []push{setUp, v.toPage(diagnosisPage, w.Diagnosis, glyphDiagnosis)}}
	case client.WrongSecret:
		return &trouble{title: w.ProblemSecret, steps: stepsOf(w.ProblemSecretSteps), link: broken, buttons: []push{setUp}}
	case client.OtherVersion:
		return &trouble{title: w.ProblemVersion, steps: stepsOf(w.ProblemVersionSteps), link: broken, buttons: []push{v.toPage(aboutPage, w.Updates, glyphUpdate)}}
	case client.NameClash:
		return &trouble{title: w.ProblemName, steps: stepsOf(w.ProblemNameSteps), link: broken, buttons: []push{{ID: idFolder, Name: w.OpenIt + ": " + w.Folder, Glyph: glyphFolder, Label: w.Folder}}}
	case client.Removed:
		return &trouble{title: w.ProblemRemoved, steps: stepsOf(w.ProblemRemovedSteps), link: broken}
	}
	return nil
}

func (v *view) unlinked() *trouble {
	if t := v.problem(); t != nil {
		return t
	}
	w := v.words
	setUp := v.toPage(connectionPage, w.SetUp, glyphConnection)
	if v.status.Unpaired {
		return &trouble{title: w.ToBeAdded, steps: stepsOf(fmt.Sprintf(w.ToBeAddedSteps, v.state.Name)), link: seeking, buttons: []push{{ID: idTour, Name: w.SeeTour, Glyph: glyphHelp, Label: w.SeeTour}, setUp}}
	}
	title, _ := v.statusText()
	return &trouble{title: title, steps: []string{w.NoServerYet}, link: seeking, buttons: []push{setUp}}
}

func (v *view) drawTrouble(c *canvas, room box, t *trouble) {
	edge, line := v.px(28), v.px(20)
	width := min(v.px(540), room.W)
	inside := width - 2*edge
	bold := v.face(20, true)
	title := lines(v.letters, t.title, bold, inside)
	title = title[:min(len(title), 2)]

	steps := v.drawSteps(c.unseen(), box{0, 0, inside, 0}, t.steps).Y
	button, retry := 0, 0
	if len(t.buttons) > 0 {
		button = v.px(20) + v.px(34)
	}
	if t.retries {
		retry = v.px(34)
	}
	rest := 2*edge + len(title)*v.px(28) + v.px(14) + steps + button + retry
	picture := min(room.H-rest-v.px(22), v.px(104))
	if picture < v.px(44) {
		picture = 0
	}
	if picture > 0 {
		rest += picture + v.px(22)
	}
	grown := smooth(v.motion.appear("trouble "+t.title, calm))
	at := box{room.X + (room.W-width)/2, room.Y + max((room.H-rest)/2, 0) + int((1-grown)*float64(v.px(14))), width, rest}
	radius := float64(v.px(14))
	c.shadow(at, radius, v.px(26), 0.12*grown)
	c.fill(at, radius, v.theme.Float)
	c.outline(at, radius, max(1, v.px(1)), v.theme.CardStroke)

	b := box{at.X + edge, at.Y + edge, inside, 0}
	if picture > 0 {
		v.drawLink(c, box{b.X, b.Y, inside, picture}, t.link)
		b.Y += picture + v.px(22)
	}
	for _, s := range title {
		c.write(v.letters, s, bold, box{b.X, b.Y, b.W, v.px(28)}, v.theme.Text, center)
		b.Y += v.px(28)
	}
	b.Y += v.px(14)
	b = v.drawSteps(c, b, t.steps)
	if len(t.buttons) > 0 {
		b.Y += v.px(20)
		all := -v.px(8)
		for _, p := range t.buttons {
			all += v.buttonWidth(p.Glyph, p.Label) + v.px(8)
		}
		x := b.X + (b.W-all)/2
		for i, p := range t.buttons {
			p.Primary = i == 0 && (len(t.buttons) == 1 || p.ID == idTour)
			wide := v.buttonWidth(p.Glyph, p.Label)
			v.drawButton(c, p, box{x, b.Y, wide, v.px(34)})
			x += wide + v.px(8)
		}
		b.Y += v.px(34)
	}
	if t.retries {
		f := v.face(12, false)
		wide, _ := v.letters.size(v.words.Retrying, f)
		x := b.X + (b.W-wide-v.px(24))/2
		v.drawSpinner(c, x+v.px(8), b.Y+v.px(14)+line/2, v.px(6), v.theme.Quiet)
		c.write(v.letters, v.words.Retrying, f, box{x + v.px(24), b.Y + v.px(14), wide + v.px(4), line}, v.theme.Quiet, left)
	}
}

func (v *view) drawSteps(c *canvas, b box, steps []string) box {
	f, line, mark := v.face(14, false), v.px(20), v.px(22)
	numbered := len(steps) > 1
	for i, step := range steps {
		if !numbered {
			for _, s := range lines(v.letters, step, f, b.W) {
				c.write(v.letters, s, f, box{b.X, b.Y, b.W, line}, v.theme.Quiet, center)
				b.Y += line
			}
			continue
		}
		if i > 0 {
			b.Y += v.px(8)
		}
		at := box{b.X, b.Y - v.px(1), mark, mark}
		c.fill(at, float64(mark)/2, v.theme.Accent.faded(0.14))
		c.write(v.letters, fmt.Sprint(i+1), v.face(12, true), at, v.theme.Text, center)
		for _, s := range lines(v.letters, step, f, b.W-mark-v.px(12)) {
			c.write(v.letters, s, f, box{b.X + mark + v.px(12), b.Y, b.W - mark - v.px(12), line}, v.theme.Text, left)
			b.Y += line
		}
	}
	return b
}

func (v *view) drawSpinner(c *canvas, x, y, radius int, col colour) {
	turn := v.motion.loop(1.1)
	c.ring(float64(x), float64(y), float64(radius), float64(v.px(2)), col, turn, turn+0.75)
}

func (v *view) drawLink(c *canvas, b box, how link) {
	tall := b.H
	wide := tall * 16 / 10
	apart := min(wide, b.W-2*wide)
	x := b.X + (b.W-2*wide-apart)/2
	here, there := box{x, b.Y, wide, tall}, box{x + wide + apart, b.Y, wide, tall}
	lit := 0.35
	if how == joined {
		lit = 1
	}
	v.drawMonitor(c, here, orange, 1)
	v.drawMonitor(c, there, blue, lit)
	glyph := face{Family: iconFamily, Size: float64(tall) * 0.3}
	mine, other := glyphScreen, glyphKeyboard
	if v.state.Server {
		mine, other = other, mine
	}
	c.write(v.letters, mine, glyph, here, 0xFFFFFFFF, center)
	c.write(v.letters, other, glyph, there, colour(0xFFFFFFFF).faded(0.35+0.65*lit), center)

	const dots = 7
	size := max(v.px(5), 2)
	from, room := float64(here.right()), float64(apart)
	t := v.motion.loop(1.8)
	y := b.Y + tall/2
	for i := range dots {
		at := (float64(i) + 1) / (dots + 1)
		if how == broken && at > 0.35 && at < 0.65 {
			continue
		}
		reach := t * 1.4
		if how == broken {
			reach = t * 0.7
		}
		near := max(1-6*max(at-reach, reach-at), 0)
		tone := v.theme.Accent
		if how == joined {
			tone, near = activeDot, max(near, 0.6)
		}
		grow := int(near * float64(v.px(3)))
		dot := box{int(from + room*at), y, 0, 0}.inset(-(size + grow) / 2)
		c.fill(dot, float64(dot.W)/2, tone.faded(0.25+0.75*near))
	}
	middle, mark := box{int(from + room/2), y, 0, 0}, v.px(15)
	switch how {
	case broken:
		beat := 0.0
		if t > 0.5 {
			beat = between(t, 0.5, 0.6) - between(t, 0.6, 0.9)
		}
		halo := middle.inset(-mark - int(beat*float64(v.px(6))))
		c.fill(halo, float64(halo.W)/2, red.faded(0.16+0.1*beat))
		at := middle.inset(-mark)
		c.fill(at, float64(at.W)/2, red)
		c.write(v.letters, glyphRemove, v.icon(13), at, 0xFFFFFFFF, center)
	case joined:
		at := middle.inset(-int(float64(mark) * smooth(v.motion.appear("link joined", calm))))
		c.fill(at, float64(at.W)/2, green)
		c.write(v.letters, glyphSuccess, v.icon(13), at, 0xFFFFFFFF, center)
	}
}

func (v *view) drawTroubleCard(c *canvas, b box, t *trouble) box {
	icon, side := v.px(38), v.px(16)
	inside := b.W - icon - 3*side
	text := v.px(22) + v.px(8) + v.drawSteps(c.unseen(), box{0, 0, inside, 0}, t.steps).Y
	card := box{b.X, b.Y, b.W, text + 2*side}
	v.drawCard(c, card, warningMark.faded(0.7))
	glyph, tone := glyphWarning, warningMark
	if t.link == seeking {
		glyph, tone = glyphSearch, blue
	}
	v.drawBadge(c, box{card.X + side, card.Y + side, icon, icon}, glyph, tone)
	at := box{card.X + 2*side + icon, card.Y + side, inside, v.px(22)}
	c.write(v.letters, t.title, v.face(15, true), at, v.theme.Text, left)
	at.Y += v.px(30)
	v.drawSteps(c, at, t.steps)
	b.Y += card.H + v.px(12)
	return b
}
