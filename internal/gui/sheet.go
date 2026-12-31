package gui

import (
	"errors"
	"fmt"
	"strings"

	"github.com/marcelo-roman/jaywalk/internal/pair"
)

const (
	idAdd       = "add"
	idInvite    = "invite:"
	idYes       = "yes"
	idNo        = "no"
	idDismiss   = "dismiss"
	idCloseAdd  = "close add"
	idDelete    = "delete"
	idKeep      = "keep"
	sheetWidth  = 520
	nearbyLine  = 52
	sheetMargin = 24
)

type sheet struct {
	glyph, title string
	tone         colour
	draw         func(c *canvas, b box) box
	buttons      []push
}

func (v *view) busy() bool {
	return v.status.Pairing.Phase != pair.Idle || v.adding || v.removing != "" || v.editing != nil || v.tour != nil || v.offering || v.leads()
}

func (v *view) sheet() *sheet {
	switch p := v.status.Pairing; {
	case p.Phase != pair.Idle && p.Guest:
		return v.guestSheet(p)
	case p.Phase != pair.Idle:
		return v.hostSheet(p)
	case v.leads():
		return v.leadSheet()
	case v.adding:
		return v.addSheet()
	case v.removing != "":
		return v.removeSheet()
	case v.editing != nil:
		return v.propertiesSheet()
	case v.offering:
		return v.offerSheet()
	}
	return nil
}

func (v *view) drawSheet(c *canvas) {
	s := v.sheet()
	share := v.motion.fade("sheet", s != nil, quick)
	c.fill(box{0, 0, c.W, c.H}, 0, colour(0xFF000000).faded(0.45*share))
	if s == nil {
		return
	}
	v.hots = v.hots[:0]
	edge := v.px(sheetMargin)
	width := min(v.px(sheetWidth), c.W-2*edge)
	inside := width - 2*edge
	icon := v.px(44)
	title := lines(v.letters, s.title, v.face(18, true), inside-icon-v.px(14))
	title = title[:min(len(title), 2)]
	head := max(icon, len(title)*v.px(26))
	foot := v.px(32)

	measure := *c
	measure.limit = box{}
	tall := s.draw(&measure, box{0, 0, inside, 0}).Y
	v.hots = v.hots[:0]
	h := edge + head + v.px(16) + tall + v.px(20) + foot + v.px(20)
	h = int(v.motion.slide("sheet height", float64(h), calm*1.4))
	at := box{(c.W - width) / 2, max((c.H-h)/2, 0) + int((1-share)*float64(v.px(16))), width, h}

	radius := float64(v.px(10))
	c.shadow(at, radius, v.px(30), 0.32*share)
	c.fill(at, radius, v.theme.Float)
	c.outline(at, radius, max(1, v.px(1)), v.theme.CardStroke)
	undo := c.within(at)
	defer undo()
	v.drawBadge(c, box{at.X + edge, at.Y + edge, icon, icon}, s.glyph, s.tone)
	y := at.Y + edge + (head-len(title)*v.px(26))/2
	for i, line := range title {
		c.write(v.letters, line, v.face(18, true), box{at.X + edge + icon + v.px(14), y + i*v.px(26), inside - icon - v.px(14), v.px(26)}, v.theme.Text, left)
	}
	s.draw(c, box{at.X + edge, at.Y + edge + head + v.px(16), inside, tall})

	x := at.right() - edge
	spots := make([]box, len(s.buttons))
	for i := len(s.buttons) - 1; i >= 0; i-- {
		width := max(v.buttonWidth(s.buttons[i].Glyph, s.buttons[i].Label), v.px(96))
		x -= width
		spots[i] = box{x, at.bottom() - v.px(20) - foot, width, foot}
		x -= v.px(8)
	}
	for i, p := range s.buttons {
		v.drawButton(c, p, spots[i])
	}
}

func (v *view) paragraph(c *canvas, b box, text string, col colour) box {
	f, line := v.face(14, false), v.px(20)
	for _, part := range strings.Split(text, "\n") {
		for _, s := range lines(v.letters, part, f, b.W) {
			c.write(v.letters, s, f, box{b.X, b.Y, b.W, line}, col, left)
			b.Y += line
		}
	}
	return b
}

func (v *view) picture(c *canvas, b box, how link) box {
	tall := v.px(76)
	v.drawLink(c, box{b.X, b.Y + v.px(4), b.W, tall}, how)
	b.Y += tall + v.px(22)
	return b
}

func (v *view) waitingLine(c *canvas, b box, text string) box {
	line := v.px(40)
	v.drawRadar(c, b.X+v.px(20), b.Y+line/2)
	c.write(v.letters, text, v.face(14, false), box{b.X + v.px(48), b.Y, b.W - v.px(48), line}, v.theme.Quiet, left)
	b.Y += line
	return b
}

func (v *view) drawCode(c *canvas, b box, code string) box {
	b.Y += v.px(14)
	digit, gap, tall := v.px(44), v.px(8), v.px(56)
	all := len(code)*digit + (len(code)-1)*gap + v.px(12)
	x := b.X + (b.W-all)/2
	for i, r := range code {
		if i == len(code)/2 {
			x += v.px(12)
		}
		at := box{x, b.Y, digit, tall}
		c.fill(at, float64(v.px(8)), v.theme.Accent.faded(0.12))
		c.outline(at, float64(v.px(8)), max(1, v.px(1)), v.theme.Accent.faded(0.5))
		c.write(v.letters, string(r), v.face(28, true), at, v.theme.Text, center)
		x += digit + gap
	}
	b.Y += tall + v.px(14)
	return b
}

func (v *view) addSheet() *sheet {
	w := v.words
	return &sheet{glyph: glyphAdd, title: w.AddMachine, tone: green, draw: v.drawNearby, buttons: []push{v.toPage(diagnosisPage, w.Diagnosis, glyphDiagnosis), {ID: idCloseAdd, Name: w.Close, Label: w.Close}}}
}

func (v *view) drawNearby(c *canvas, b box) box {
	w := v.words
	b = v.paragraph(c, b, w.AddHint, v.theme.Quiet)
	b.Y += v.px(12)
	line := v.px(nearbyLine)
	most := max((v.tall-v.px(330))/line, 1)
	v.listAt = min(max(v.listAt, 0), max(len(v.status.Nearby)-most, 0))
	seen := v.status.Nearby[v.listAt:min(len(v.status.Nearby), v.listAt+most)]
	list := box{b.X, b.Y, b.W, line * (len(seen) + 1)}
	v.drawCard(c, list, v.theme.CardStroke)
	for i, p := range seen {
		v.drawPeer(c, box{list.X, list.Y + i*line, list.W, line}, p)
	}
	last := box{list.X, list.bottom() - line, list.W, line}
	v.drawRadar(c, last.X+v.px(30), last.Y+line/2)
	c.write(v.letters, w.LookingNow, v.face(12, false), box{last.X + v.px(60), last.Y, last.W - v.px(70), line}, v.theme.Quiet, left)
	b.Y += list.H + v.px(14)
	if v.facts.Address != "" {
		f := v.face(12, false)
		for _, s := range lines(v.letters, fmt.Sprintf(w.NotListed, v.facts.Address), f, b.W) {
			c.write(v.letters, s, f, box{b.X, b.Y, b.W, v.px(16)}, v.theme.Quiet, left)
			b.Y += v.px(16)
		}
	}
	return b
}

func (v *view) drawPeer(c *canvas, row box, p pair.Peer) {
	w := v.words
	share := v.motion.appear("nearby "+p.Name, 9)
	v.drawBadge(c, box{row.X + v.px(12), row.Y + (row.H-v.px(34))/2, v.px(34), v.px(34)}, glyphMachine, blue.faded(share))
	width := v.buttonWidth("", w.Add)
	v.drawButton(c, push{ID: idInvite + p.Name, Name: w.Add + ": " + p.Name, Label: w.Add, Primary: true},
		box{row.right() - v.px(12) - width, row.Y + (row.H-v.px(30))/2, width, v.px(30)})
	text := box{row.X + v.px(58), row.Y + v.px(8), row.W - v.px(58) - width - v.px(24), v.px(20)}
	c.write(v.letters, p.Name, v.face(14, true), text, v.theme.Text.faded(share), left)
	var facts []string
	if p.Address != "" {
		facts = append(facts, p.Address)
	}
	if p.Server {
		facts = append(facts, w.ControlsOthers)
	} else if p.Version != "" {
		facts = append(facts, fmt.Sprintf(w.VersionOf, strings.TrimPrefix(p.Version, "v")))
	}
	c.write(v.letters, strings.Join(facts, "  ·  "), v.face(12, false), box{text.X, text.Y + v.px(19), text.W, v.px(16)}, v.theme.Quiet.faded(share), left)
	c.fill(box{row.X + v.px(12), row.bottom() - 1, row.W - 2*v.px(12), 1}, 0, v.theme.Divider)
}

func (v *view) hostSheet(p pair.State) *sheet {
	w, name := v.words, p.With.Name
	cancel := push{ID: idNo, Name: w.Cancel, Label: w.Cancel}
	switch p.Phase {
	case pair.Calling:
		return &sheet{glyph: glyphMachine, title: fmt.Sprintf(w.CallingIt, name), tone: blue, buttons: []push{cancel},
			draw: func(c *canvas, b box) box { return v.waitingLine(c, v.picture(c, b, seeking), w.WaitingAccept) }}
	case pair.Comparing:
		return &sheet{glyph: glyphMachine, title: fmt.Sprintf(w.CallingIt, name), tone: blue, buttons: []push{cancel},
			draw: func(c *canvas, b box) box {
				b = v.drawCode(c, v.paragraph(c, b, fmt.Sprintf(w.CompareCode, name), v.theme.Text), p.Code)
				return v.waitingLine(c, b, w.WaitingAccept)
			}}
	case pair.Agreed:
		return &sheet{glyph: glyphSuccess, title: fmt.Sprintf(w.ItAccepted, name), tone: green,
			buttons: []push{cancel, {ID: idYes, Name: w.Add + ": " + name, Label: w.Add, Primary: true}},
			draw:    func(c *canvas, b box) box { return v.drawCode(c, v.paragraph(c, b, w.SameCode, v.theme.Text), p.Code) }}
	}
	return v.endSheet(p, push{ID: idDismiss, Name: w.Back, Label: w.Back})
}

func (v *view) guestSheet(p pair.State) *sheet {
	w, name := v.words, p.With.Name
	title := fmt.Sprintf(w.WantsThis, name)
	switch p.Phase {
	case pair.Asked:
		return &sheet{glyph: glyphKeyboard, title: title, tone: blue,
			buttons: []push{{ID: idNo, Name: w.Refuse, Label: w.Refuse}, {ID: idYes, Name: w.Accept + ": " + name, Label: w.Accept, Primary: true}},
			draw: func(c *canvas, b box) box {
				b = v.drawCode(c, v.paragraph(c, b, fmt.Sprintf(w.AcceptHint, name), v.theme.Text), p.Code)
				if p.With.Address != "" {
					b = v.paragraph(c, b, fmt.Sprintf(w.AskedFrom, p.With.Address), v.theme.Quiet)
				}
				if v.state.Server {
					b = v.paragraph(c, b, w.StopsControlling, warningMark)
				}
				return b
			}}
	case pair.Trusting:
		return &sheet{glyph: glyphKeyboard, title: title, tone: blue, buttons: []push{{ID: idNo, Name: w.Cancel, Label: w.Cancel}},
			draw: func(c *canvas, b box) box {
				return v.waitingLine(c, v.drawCode(c, b, p.Code), fmt.Sprintf(w.NowConfirm, name))
			}}
	}
	return v.endSheet(p, push{ID: idDismiss, Name: w.Close, Label: w.Close})
}

func (v *view) endSheet(p pair.State, button push) *sheet {
	w, name := v.words, p.With.Name
	s := &sheet{glyph: glyphWarning, title: w.AddMachine, tone: warningMark, buttons: []push{button}}
	text, how := "", broken
	switch {
	case p.Phase == pair.Added:
		s.glyph, s.tone, text, how = glyphSuccess, green, fmt.Sprintf(w.WasAdded, name), joined
	case p.Phase == pair.Joined:
		s.glyph, s.tone, text, how = glyphSuccess, green, fmt.Sprintf(w.JoinedIt, name), joined
	case p.Phase == pair.Refused:
		text = fmt.Sprintf(w.ItRefused, name)
	case p.Phase == pair.Cancelled:
		text = fmt.Sprintf(w.ItCancelled, name)
	case errors.Is(p.Err, pair.ErrGone):
		text = fmt.Sprintf(w.PairGone, name)
	case errors.Is(p.Err, pair.ErrLate):
		text = fmt.Sprintf(w.PairLate, name)
	case errors.Is(p.Err, pair.ErrTaken):
		text = fmt.Sprintf(w.PairTaken, name)
	default:
		text = fmt.Sprintf(w.PairFailed, p.Err)
	}
	s.draw = func(c *canvas, b box) box { return v.paragraph(c, v.picture(c, b, how), text, v.theme.Text) }
	return s
}

func (v *view) removeSheet() *sheet {
	w := v.words
	return &sheet{glyph: glyphDelete, title: fmt.Sprintf(w.RemoveTitle, v.removing), tone: red,
		buttons: []push{{ID: idKeep, Name: w.Cancel, Label: w.Cancel}, {ID: idDelete, Name: fmt.Sprintf(w.RemoveName, v.removing), Label: w.Remove, Primary: true, Tone: red}},
		draw:    func(c *canvas, b box) box { return v.paragraph(c, b, w.RemoveDetail, v.theme.Text) }}
}
