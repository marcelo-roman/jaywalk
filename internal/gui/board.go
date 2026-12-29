package gui

import (
	"fmt"
	"slices"

	"github.com/marcelo-roman/jaywalk/internal/setup"
)

func (v *view) drawScreens(c *canvas, b box) {
	b = v.drawHeader(c, b)
	if v.status.Others != "" {
		b = v.drawWarning(c, b, fmt.Sprintf(v.words.OtherServer, v.status.Others))
	}
	hint := v.words.ClientHint
	if v.state.Server() {
		hint = v.words.DragHint
	}
	text := v.face(14, false)
	for _, line := range lines(v.letters, hint, text, b.W) {
		c.write(v.letters, line, text, box{b.X, b.Y, b.W, v.px(20)}, v.theme.Quiet, left)
		b.Y += v.px(20)
		b.H -= v.px(20)
	}
	b.Y += v.px(12)
	b.H -= v.px(12)
	v.board = b.inset(v.px(12))
	v.board.H = min(v.board.H, setup.Rows*v.tallest()+(setup.Rows-1)*v.px(cellGap))
	b.H = v.board.H + 2*v.px(12)
	v.drawCard(c, b, v.theme.CardStroke)

	if len(v.state.Screens) == 0 {
		v.drawEmpty(c, b)
		return
	}
	for y := range setup.Rows {
		for x := range setup.Cols {
			c.fill(v.cell(x, y), float64(v.px(8)), v.theme.Slot)
		}
	}
	if v.drag != nil && v.drag.Over {
		target := v.cell(v.drag.CellX, v.drag.CellY)
		c.fill(target, float64(v.px(8)), v.theme.Accent.faded(0.12))
		c.outline(target, float64(v.px(8)), v.px(2), v.theme.Accent.faded(0.6))
	}
	for _, s := range v.state.Screens {
		if v.drag != nil && v.drag.Name == s.Name {
			v.add(idScreen+s.Name, v.screenName(s), screenTile, v.cell(s.X, s.Y))
			continue
		}
		v.drawScreen(c, s, v.cell(s.X, s.Y), false)
	}
	if d := v.drag; d != nil {
		at := v.cell(0, 0)
		at.X, at.Y = d.X-d.OffX, d.Y-d.OffY
		c.shadow(at, float64(v.px(8)), v.px(20), 0.28)
		for _, s := range v.state.Screens {
			if s.Name == d.Name {
				v.drawScreen(c, s, at, true)
			}
		}
	}
}

func (v *view) drawEmpty(c *canvas, b box) {
	size := v.px(56)
	text := v.face(14, false)
	parts := lines(v.letters, v.words.NoServerYet, text, min(b.W-v.px(40), v.px(380)))
	at := b.centered(size, size+v.px(16)+len(parts)*v.px(20))
	v.drawTinted(c, box{at.X, at.Y, size, size}, glyphScreen, 1)
	for i, s := range parts {
		c.write(v.letters, s, text, box{b.X, at.Y + size + v.px(16) + i*v.px(20), b.W, v.px(20)}, v.theme.Quiet, center)
	}
}

func (v *view) drawWarning(c *canvas, b box, message string) box {
	text := v.face(14, false)
	parts := lines(v.letters, message, text, b.W-v.px(64))
	card := box{b.X, b.Y, b.W, len(parts)*v.px(20) + v.px(24)}
	v.drawCard(c, card, warningMark)
	c.write(v.letters, glyphWarning, v.icon(16), box{card.X + v.px(14), card.Y, v.px(20), card.H}, warningMark, center)
	for i, s := range parts {
		c.write(v.letters, s, text, box{card.X + v.px(46), card.Y + v.px(12) + i*v.px(20), b.W - v.px(64), v.px(20)}, v.theme.Text, left)
	}
	used := card.H + v.px(12)
	return box{b.X, b.Y + used, b.W, b.H - used}
}

const cellGap = 8

func (v *view) cellWidth() int { return (v.board.W - (setup.Cols-1)*v.px(cellGap)) / setup.Cols }

func (v *view) tallest() int { return max(v.cellWidth()*4/5, v.px(100)) }

func (v *view) cell(x, y int) box {
	gap, w := v.px(cellGap), v.cellWidth()
	h := (v.board.H - (setup.Rows-1)*gap) / setup.Rows
	return box{v.board.X + (v.board.W-setup.Cols*w-(setup.Cols-1)*gap)/2 + x*(w+gap), v.board.Y + y*(h+gap), w, h}
}

func (v *view) cellAt(x, y int) (int, int, bool) {
	for row := range setup.Rows {
		for col := range setup.Cols {
			if v.cell(col, row).contains(x, y) {
				return col, row, true
			}
		}
	}
	return 0, 0, false
}

func (v *view) isHere(s setup.Screen) bool { return v.status.Active != "" && s.Name == v.status.Active }

func (v *view) online(s setup.Screen) bool {
	if s.Name == v.state.Name || !v.state.Server() || v.status.Link == NotRunning {
		return true
	}
	return slices.Contains(v.status.Connected, s.Name)
}

func (v *view) screenState(s setup.Screen) string {
	switch {
	case v.isHere(s):
		return v.words.PointerHere
	case s.Name == v.state.Name:
		return v.words.ThisMachine
	case v.status.Link == NotRunning:
		return ""
	case v.online(s):
		return v.words.Online
	}
	return v.words.Offline
}

func (v *view) screenName(s setup.Screen) string {
	name := s.Name
	if s.Name == v.state.Name {
		name += ", " + v.words.ThisMachine
	}
	if state := v.screenState(s); state != "" && state != v.words.ThisMachine {
		name += ", " + state
	}
	return name
}

func (v *view) drawScreen(c *canvas, s setup.Screen, b box, floating bool) {
	id := idScreen + s.Name
	var h hot
	if !floating {
		h = v.add(id, v.screenName(s), screenTile, b)
	}
	here, online := v.isHere(s), v.online(s)
	radius := float64(v.px(8))
	c.fill(b, radius, v.theme.Float)
	if !floating && v.hover == id && v.state.Server() {
		c.fill(b, radius, v.theme.Hover)
	}
	switch {
	case here || floating:
		c.outline(b, radius, v.px(2), v.theme.Accent)
	default:
		c.outline(b, radius, max(1, v.px(1)), v.theme.ButtonLip)
	}

	share := 1.0
	if !online {
		share = 0.45
	}
	tile, name, state := v.px(38), v.px(20), v.px(16)
	gap := v.px(8)
	tall := b.H >= tile+gap+name+state+v.px(8)
	content := name + state
	if tall {
		content += tile + gap
	}
	y := b.Y + (b.H-content)/2
	if tall {
		at := box{b.X + (b.W-tile)/2, y, tile, tile}
		if s.Name == v.state.Name {
			v.drawVivid(c, at, glyphMachine)
		} else {
			v.drawTinted(c, at, glyphScreen, share)
		}
		y += tile + gap
	}
	inside := box{b.X + v.px(8), y, b.W - 2*v.px(8), name}
	c.write(v.letters, s.Name, v.face(14, true), inside, v.theme.Text.faded(share), center)

	v.drawScreenState(c, s, box{inside.X, y + name, inside.W, state}, here, online)
	if !online && v.state.Server() && !floating && v.drag == nil {
		v.drawRemove(c, s.Name, b)
	}
	if !floating {
		v.drawFocus(c, h, radius)
	}
}

func (v *view) drawScreenState(c *canvas, s setup.Screen, b box, here, online bool) {
	text := v.screenState(s)
	if text == "" {
		return
	}
	small := v.face(12, false)
	tone, mark := v.theme.Quiet, v.px(12)
	text = shorten(v.letters, text, small, b.W-mark)
	w, _ := v.letters.size(text, small)
	x := b.X + (b.W-w-mark)/2
	switch {
	case here:
		tone = v.theme.Accent
		c.write(v.letters, glyphMouse, v.icon(12), box{x - v.px(2), b.Y, mark, b.H}, tone, left)
	default:
		dot := inactiveDot
		if online {
			dot = activeDot
		}
		size := v.px(6)
		c.fill(box{x, b.Y + (b.H-size)/2 + max(1, v.px(1)), size, size}, float64(size)/2, dot)
	}
	c.write(v.letters, text, small, box{x + mark, b.Y, w + v.px(2), b.H}, tone, left)
}

func (v *view) drawRemove(c *canvas, name string, b box) {
	size := v.px(24)
	at := box{b.right() - size - v.px(4), b.Y + v.px(4), size, size}
	id := idRemove + name
	h := v.add(id, fmt.Sprintf(v.words.Remove, name), pushButton, at)
	if v.hover == id {
		c.fill(at, float64(v.px(4)), v.theme.Hover)
	}
	c.write(v.letters, glyphRemove, v.icon(10), at, v.theme.Quiet, center)
	v.drawFocus(c, h, float64(v.px(4)))
}

func (v *view) take(name string, x, y int) {
	if !v.state.Server() {
		return
	}
	for _, s := range v.state.Screens {
		if s.Name == name {
			at := v.cell(s.X, s.Y)
			v.drag = &drag{Name: name, X: x, Y: y, OffX: x - at.X, OffY: y - at.Y, CellX: s.X, CellY: s.Y, Over: true}
		}
	}
}

func (v *view) pull(x, y int) {
	if v.drag == nil {
		return
	}
	v.drag.X, v.drag.Y = x, y
	v.drag.CellX, v.drag.CellY, v.drag.Over = v.cellAt(x, y)
}

func (v *view) drop() bool {
	d := v.drag
	v.drag = nil
	if d == nil || !d.Over {
		return false
	}
	return v.move(d.Name, d.CellX, d.CellY)
}

func (v *view) move(name string, x, y int) bool {
	next := v.state
	next.Screens = slices.Clone(v.state.Screens)
	next.Move(name, x, y)
	if slices.Equal(next.Screens, v.state.Screens) {
		return false
	}
	if !next.Joined() {
		v.say(v.words.KeepTogether, true)
		return false
	}
	changed := !setup.SameArrangement(next.Screens, v.state.Screens)
	v.state.Screens = next.Screens
	return changed
}

func (v *view) step(name string, dx, dy int) bool {
	if !v.state.Server() {
		return false
	}
	i := slices.IndexFunc(v.state.Screens, func(s setup.Screen) bool { return s.Name == name })
	if i < 0 {
		return false
	}
	from := v.state.Screens[i]
	for x, y := from.X+dx, from.Y+dy; x >= 0 && x < setup.Cols && y >= 0 && y < setup.Rows; x, y = x+dx, y+dy {
		next := v.state
		next.Screens = slices.Clone(v.state.Screens)
		if next.Move(name, x, y); next.Joined() {
			return v.move(name, x, y)
		}
	}
	return false
}

func (v *view) remove(name string) {
	v.state.Screens = slices.Clone(v.state.Screens)
	v.state.Remove(name)
	if !v.state.Joined() {
		v.state.Gather()
	}
	v.state.Screens = setup.Center(v.state.Screens)
}

func (v *view) say(text string, bad bool) { v.note, v.noteBad = text, bad }
