package gui

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/layout"
	"github.com/marcelo-roman/jaywalk/internal/setup"
	"github.com/marcelo-roman/jaywalk/internal/share"
)

type drag struct {
	Name       string
	OffX, OffY float64
	Want       geom.Rect
	Desk       *layout.Desk
}

type fit struct{ zoom, x, y float64 }

type desk struct {
	area  box
	now   fit
	ready bool
	tiles []setup.Tile
}

const (
	largestZoom = 0.135
	barHeight   = 64
	tileGap     = 3
)

func (v *view) tiles() []setup.Tile {
	said := setup.OfText(v.status.Arrangement)
	if !v.state.Server {
		return said
	}
	places := v.state.Desk
	if v.drag != nil {
		places = v.drag.Desk
	}
	labels := map[string]string{}
	for machine, m := range v.state.Machines {
		if m.Label != "" {
			labels[machine] = m.Label
		}
	}
	var out []setup.Tile
	for _, name := range places.Names() {
		t := setup.Tile{Name: name}
		if i := slices.IndexFunc(said, func(s setup.Tile) bool { return s.Name == name }); i >= 0 {
			t = said[i]
		}
		t.Place, _ = places.Place(name)
		t.Apart, t.Label = places.Apart(name), setup.Called(name, labels, places.Has)
		if name == v.state.Name {
			t.Server, t.Online = true, true
		}
		out = append(out, t)
	}
	return out
}

func (v *view) machineOf(name string) string {
	return setup.MachineOf(name, func(other string) bool { return v.tile(other) != nil })
}

func (v *view) tile(name string) *setup.Tile {
	for i := range v.desk.tiles {
		if v.desk.tiles[i].Name == name {
			return &v.desk.tiles[i]
		}
	}
	return nil
}

func (v *view) labelOf(name string) string {
	if t := v.tile(name); t != nil {
		return t.Label
	}
	return name
}

func (v *view) mine(t setup.Tile) bool { return v.machineOf(t.Name) == v.state.Name }

func (v *view) takesFiles(t setup.Tile) bool {
	return t.Online && !t.Paused && !t.Apart && !v.mine(t) && !v.status.Paused && v.status.Link == Linked
}

func (v *view) visits(t setup.Tile) bool {
	return v.state.Server && t.Online && !t.Active && !t.Paused && !t.Apart && !v.status.Paused && v.status.Link == Linked
}

func (v *view) toneOf(t setup.Tile) colour {
	if v.mine(t) {
		return orange
	}
	machine, i := v.machineOf(t.Name), 0
	for _, o := range v.desk.tiles {
		if o.Name == machine {
			break
		}
		if o.Name != v.state.Name && v.machineOf(o.Name) == o.Name {
			i++
		}
	}
	return machineTones[i%len(machineTones)]
}

func bounds(tiles []setup.Tile) geom.Rect {
	all := tiles[0].Place
	for _, t := range tiles[1:] {
		all = all.Union(t.Place)
	}
	return all
}

func (v *view) drawScreens(c *canvas, b box) {
	if len(v.status.Others) > 0 {
		b = v.drawWarning(c, b, fmt.Sprintf(v.words.OtherServer, strings.Join(v.status.Others, ", ")))
	}
	hint := v.words.ClientHint
	switch {
	case v.status.Paused:
		hint = v.words.PausedHint
	case v.state.Server:
		hint = v.words.DeskHint
	}
	b = v.drawText(c, b, hint)
	b.Y += v.px(12)
	b.H -= v.px(12)

	bar := box{b.X, b.bottom() - v.px(barHeight), b.W, v.px(barHeight)}
	b.H -= bar.H + v.px(10)
	v.desk.area = b
	v.desk.tiles = v.tiles()
	v.drawTable(c, b)
	undo := c.within(b.inset(max(1, v.px(1))))
	if len(v.desk.tiles) == 0 {
		v.drawNobody(c, b)
	} else {
		v.drawDesk(c)
	}
	undo()
	v.drawBar(c, bar)
}

func (v *view) drawText(c *canvas, b box, text string) box {
	f, line := v.face(14, false), v.px(20)
	for _, s := range lines(v.letters, text, f, b.W) {
		c.write(v.letters, s, f, box{b.X, b.Y, b.W, line}, v.theme.Quiet, left)
		b.Y += line
		b.H -= line
	}
	return b
}

func (v *view) drawTable(c *canvas, b box) {
	want := table{v.behindFor, b}
	if v.table == nil || v.tableFor != want {
		t := newCanvas(c.W, c.H)
		copy(t.Pix, v.behind.Pix)
		v.drawCard(t, b, v.theme.CardStroke)
		v.drawDots(t, b)
		v.table, v.tableFor = t, want
	}
	c.paste(v.table, b)
}

func (v *view) drawDots(c *canvas, b box) {
	step, size := v.px(22), max(1, v.px(1.5))
	for y := b.Y + step; y < b.bottom()-step/2; y += step {
		for x := b.X + step; x < b.right()-step/2; x += step {
			c.fill(box{x, y, size, size}, float64(size)/2, v.theme.Dot)
		}
	}
}

func (v *view) drawNobody(c *canvas, b box) {
	hint := v.words.NoServerYet
	if v.status.Unpaired {
		hint = v.words.ToBeAddedHint
	}
	text := v.face(14, false)
	parts := lines(v.letters, hint, text, min(b.W-v.px(40), v.px(420)))
	line, screen, button := v.px(20), min(v.px(120), b.H-v.px(130)), v.px(32)
	if screen < v.px(48) {
		screen = 0
	}
	y := b.Y + (b.H-screen-len(parts)*line-v.px(32)-button)/2
	if screen > 0 {
		at := box{b.X + (b.W-screen*16/10)/2, y, screen * 16 / 10, screen}
		v.drawMonitor(c, at, orange, 1)
		c.write(v.letters, v.state.Name, v.face(14, true), box{at.X + v.px(8), at.Y + at.H/2 - v.px(24), at.W - v.px(16), v.px(20)}, 0xFFFFFFFF, center)
		v.drawWaves(c, at.X+at.W/2, at.Y+at.H/2+v.px(20), 0xFFFFFFFF)
	}
	y += screen + v.px(16)
	for _, s := range parts {
		c.write(v.letters, s, text, box{b.X, y, b.W, line}, v.theme.Quiet, center)
		y += line
	}
	width := v.buttonWidth(glyphConnection, v.words.SetUp)
	v.drawButton(c, push{ID: idPages + fmt.Sprint(connectionPage) + ":", Name: v.words.SetUp, Glyph: glyphConnection, Label: v.words.SetUp}, box{b.X + (b.W-width)/2, y + v.px(16), width, button})
}

func (v *view) drawDemo(c *canvas, b box) {
	h := min(b.H, v.px(120))
	w := h * 16 / 10
	gap := v.px(tileGap) * 2
	one := box{b.X + (b.W-2*w-gap)/2, b.Y + (b.H-h)/2, w, h}
	two := one.moved(w+gap, 0)
	t := v.motion.loop(5)
	if v.motion.still {
		t = 0.12
	}
	across := between(t, 0.15, 0.45) - between(t, 0.65, 0.95)
	carries := t > 0.5 && t < 0.97
	x := float64(one.X) + float64(w)*(0.45+across*1.05)
	y := float64(one.Y) + float64(h)*(0.52-0.18*math.Sin(across*math.Pi))
	for i, m := range []box{one, two} {
		tone := []colour{orange, blue}[i]
		near := across
		if i == 0 {
			near = 1 - across
		}
		v.drawMonitor(c, m, tone, 0.45+0.55*near)
		c.outline(m.inset(-v.px(2)), float64(v.px(9)), v.px(2), v.theme.Accent.faded(near*0.9))
	}
	size := float64(v.px(26))
	if carries {
		paper := v.px(20)
		c.write(v.letters, glyphFile, v.icon(18), box{int(x + size*0.55), int(y + size*0.35), paper, paper}, 0xFFFFFFFF, center)
	}
	c.cursor(x, y, size, 1)
}

func (v *view) drawMonitor(c *canvas, b box, tone colour, share float64) {
	radius := float64(v.px(7))
	c.fill(b, radius, colour(0xFF14171C).faded(0.25+0.75*share))
	rim := max(2, v.px(2.5))
	c.gradient(b.inset(rim), max(radius-float64(rim), 0), tone.darker(0.82), tone.darker(0.46), share)
}

func (v *view) target() fit {
	all := bounds(v.desk.tiles)
	room := v.desk.area.inset(v.px(28))
	zoom := min(float64(room.W)/float64(all.W), float64(room.H)/float64(all.H), largestZoom*v.scale)
	return fit{max(zoom, 0.002), float64(all.X) + float64(all.W)/2, float64(all.Y) + float64(all.H)/2}
}

func (v *view) settleDesk() {
	if v.drag != nil && v.desk.ready {
		return
	}
	want := v.target()
	v.desk.now = fit{
		v.motion.glide("zoom", want.zoom, want.zoom, calm, want.zoom/400),
		v.motion.glide("desk x", want.x, want.x, calm, 1),
		v.motion.glide("desk y", want.y, want.y, calm, 1),
	}
	v.desk.ready = true
}

func (v *view) onScreen(x, y float64) (float64, float64) {
	a, f := v.desk.area, v.desk.now
	return float64(a.X) + float64(a.W)/2 + (x-f.x)*f.zoom, float64(a.Y) + float64(a.H)/2 + (y-f.y)*f.zoom
}

func (v *view) onDesk(x, y int) (float64, float64) {
	a, f := v.desk.area, v.desk.now
	return f.x + (float64(x)-float64(a.X)-float64(a.W)/2)/f.zoom, f.y + (float64(y)-float64(a.Y)-float64(a.H)/2)/f.zoom
}

func (v *view) glideTile(t setup.Tile) box {
	at := func(part string, target int32) float64 {
		return v.motion.glide("tile "+part+t.Name, float64(target), float64(target), calm, 2)
	}
	x, y, w, h := at("x", t.Place.X), at("y", t.Place.Y), at("w", t.Place.W), at("h", t.Place.H)
	if v.drag != nil && v.drag.Name == t.Name {
		x, y = float64(v.drag.Want.X), float64(v.drag.Want.Y)
		v.motion.put("tile x"+t.Name, x)
		v.motion.put("tile y"+t.Name, y)
	}
	x0, y0 := v.onScreen(x, y)
	x1, y1 := v.onScreen(x+w, y+h)
	grown := smooth(v.motion.appear("tile new "+t.Name, 9))
	mid := func(a, b float64) (int, int) {
		half := (b - a) / 2 * (0.7 + 0.3*grown)
		return int(math.Round((a+b)/2 - half)), int(math.Round((a+b)/2 + half))
	}
	l, r := mid(x0, x1)
	u, d := mid(y0, y1)
	gap := v.px(tileGap)
	return box{l + gap, u + gap, max(r-l-2*gap, 2*gap), max(d-u-2*gap, 2*gap)}
}

func (v *view) drawDesk(c *canvas) {
	v.settleDesk()
	places := map[string]box{}
	for _, t := range v.desk.tiles {
		places[t.Name] = v.glideTile(t)
	}
	v.drawDoors(c)
	if d := v.drag; d != nil {
		r, _ := d.Desk.Place(d.Name)
		x0, y0 := v.onScreen(float64(r.X), float64(r.Y))
		x1, y1 := v.onScreen(float64(r.X+r.W), float64(r.Y+r.H))
		gap := float64(v.px(tileGap))
		ghost := box{int(x0 + gap), int(y0 + gap), int(x1 - x0 - 2*gap), int(y1 - y0 - 2*gap)}
		tone := v.theme.Accent
		if d.Desk.Apart(d.Name) {
			tone = v.theme.Quiet
		}
		c.fill(ghost, float64(v.px(7)), tone.faded(0.14))
		c.outline(ghost, float64(v.px(7)), v.px(2), tone.faded(0.7))
	}
	var lifted *setup.Tile
	for i, t := range v.desk.tiles {
		if v.drag != nil && v.drag.Name == t.Name {
			lifted = &v.desk.tiles[i]
			continue
		}
		v.drawTile(c, t, places[t.Name])
	}
	if lifted != nil {
		v.drawTile(c, *lifted, places[lifted.Name])
	}
}

func (v *view) drawDoors(c *canvas) {
	for i, a := range v.desk.tiles {
		for _, b := range v.desk.tiles[i+1:] {
			open := a.Online && b.Online && !a.Paused && !b.Paused && !a.Apart && !b.Apart && (v.drag == nil || v.drag.Name != a.Name && v.drag.Name != b.Name)
			x0, x1 := max(a.Place.X, b.Place.X), min(a.Place.X+a.Place.W, b.Place.X+b.Place.W)
			y0, y1 := max(a.Place.Y, b.Place.Y), min(a.Place.Y+a.Place.H, b.Place.Y+b.Place.H)
			touch := x1 == x0 && y1 > y0 || y1 == y0 && x1 > x0
			share := v.motion.fade("door "+a.Name+"|"+b.Name, open && touch, slow)
			if share == 0 || !touch {
				continue
			}
			sx, sy := v.onScreen(float64(x0), float64(y0))
			ex, ey := v.onScreen(float64(x1), float64(y1))
			wide, short := float64(v.px(4)), float64(v.px(12))
			at := box{int(sx - wide/2), int(sy + short), int(wide), int(ey - sy - 2*short)}
			if y1 == y0 {
				at = box{int(sx + short), int(sy - wide/2), int(ex - sx - 2*short), int(wide)}
			}
			if !at.empty() {
				c.fill(at, wide/2, v.theme.Accent.faded(0.55*share))
			}
		}
	}
}

func (v *view) tileState(t setup.Tile) string {
	w := v.words
	switch {
	case t.Apart:
		return w.ScreenOff
	case t.Paused || v.status.Paused && v.mine(t):
		return w.Paused
	case t.Active && v.status.Link == Linked:
		return w.PointerHere
	case v.mine(t):
		return w.ThisMachine
	case v.status.Link == NotRunning:
		return ""
	case t.Online:
		return w.Online
	}
	return w.Offline
}

func (v *view) tileName(t setup.Tile) string {
	name := t.Label
	if t.Label != t.Name {
		name += " (" + t.Name + ")"
	}
	if t.Name == v.state.Name {
		name += ", " + v.words.ThisMachine
	}
	if state := v.tileState(t); state != "" && state != v.words.ThisMachine {
		name += ", " + state
	}
	if t.Server {
		name += ", " + v.words.HasInput
	}
	return name
}

func (v *view) drawTile(c *canvas, t setup.Tile, b box) {
	id := idScreen + t.Name
	dragged := v.drag != nil && v.drag.Name == t.Name
	lift := v.motion.fade("lift "+t.Name, dragged, quick)
	hover := v.motion.fade("over "+t.Name, v.hover == id && v.drag == nil, quick)
	held := v.motion.fade("held "+t.Name, v.held && v.over == t.Name, quick)
	b = b.inset(-int(math.Round(float64(v.px(4))*lift + float64(v.px(2))*max(hover, held))))
	h := v.add(id, v.tileName(t), screenTile, b)
	radius := float64(v.px(7))

	if len(monitorsOf(t)) == 1 {
		c.shadow(b, radius, v.px(6+18*lift), 0.12+0.2*lift)
	}
	awake := v.motion.fade("awake "+t.Name, t.Online && !t.Paused && !t.Apart && !(v.status.Paused && !v.mine(t)), calm)
	dim := 1 - 0.45*v.motion.fade("apart "+t.Name, t.Apart, calm)
	tone := mix(gray.darker(0.8), v.toneOf(t), awake)
	parts, gap := monitorsOf(t), v.px(3)
	for _, m := range parts {
		at := within(t, b, m, gap)
		v.drawMonitor(c, at, tone, (0.5+0.5*max(awake, 0.3))*dim)
		c.fill(at, radius, colour(0xFFFFFFFF).faded(0.08*hover))
	}

	active := t.Active && v.status.Link == Linked
	glow := v.motion.fade("active "+t.Name, active, calm)
	chosen := v.motion.fade("chosen "+t.Name, v.chosen == t.Name, quick)
	if edge := max(glow, chosen, held); edge > 0 {
		for _, m := range parts {
			c.outline(within(t, b, m, gap).inset(-v.px(2)), radius+float64(v.px(2)), v.px(2), v.theme.Accent.faded(edge))
		}
	}
	if active {
		if ripple := 1 - v.motion.appear("ripple "+t.Name, slow); ripple > 0 && !v.motion.still {
			far := v.px(2) + int((1-ripple)*float64(v.px(16)))
			c.outline(b.inset(-far), radius+float64(far), v.px(3), v.theme.Accent.faded(ripple*0.7))
		}
	}
	for i, m := range parts {
		v.drawTileText(c, t, m, i == 0, within(t, b, m, gap), (0.6+0.4*awake)*dim)
	}
	v.drawTileProgress(c, t, b)
	v.drawFocus(c, h, radius)
}

func monitorsOf(t setup.Tile) []geom.Rect {
	if len(t.Monitors) > 1 {
		return t.Monitors
	}
	return []geom.Rect{{W: t.Place.W, H: t.Place.H}}
}

func within(t setup.Tile, b box, m geom.Rect, gap int) box {
	wide, tall := float64(b.W)/float64(max(t.Place.W, 1)), float64(b.H)/float64(max(t.Place.H, 1))
	x0, y0 := int(math.Round(float64(m.X)*wide)), int(math.Round(float64(m.Y)*tall))
	x1, y1 := int(math.Round(float64(m.X+m.W)*wide)), int(math.Round(float64(m.Y+m.H)*tall))
	if m.X > 0 {
		x0 += gap
	}
	if m.Y > 0 {
		y0 += gap
	}
	if m.X+m.W < t.Place.W {
		x1 -= gap
	}
	if m.Y+m.H < t.Place.H {
		y1 -= gap
	}
	return box{b.X + x0, b.Y + y0, max(x1-x0, 1), max(y1-y0, 1)}
}

func resolution(r geom.Rect) string { return fmt.Sprintf("%d × %d", r.W, r.H) }

type caption struct {
	text string
	face face
	tall int
}

func (v *view) drawTileText(c *canvas, t setup.Tile, m geom.Rect, main bool, b box, share float64) {
	inside := b.inset(v.px(5))
	white := colour(0xFFFFFFFF).faded(share)
	small := v.face(12, false)
	size := caption{resolution(m), small, v.px(16)}
	all := []caption{size}
	if main {
		name := caption{t.Label, v.face(14, true), v.px(20)}
		if inside.H < name.tall {
			name.face = v.face(11, true)
		}
		all = []caption{name, size}
		if state := v.tileState(t); state != "" {
			all = append(all, caption{state, small, v.px(16)})
		}
	}
	fits, tall := 0, 0
	for i, l := range all {
		if i > 0 && tall+l.tall > inside.H {
			break
		}
		fits, tall = i+1, tall+l.tall
	}
	mark := v.px(markHeight) + v.px(3)
	for marked := main && t.Server; marked && fits > 1 && (inside.H-tall)/2 < mark; {
		fits--
		tall -= all[fits].tall
	}
	if main && t.Server && (inside.H-tall)/2 >= mark {
		v.drawMark(c, inside, glyphKeyboard, v.words.HasInput, share)
	}
	if main && t.Apart && !t.Server && (inside.H-tall)/2 >= mark {
		v.drawMark(c, inside, glyphPower, "", share)
	}
	y := inside.Y + (inside.H-tall)/2
	for i, l := range all[:fits] {
		col := white
		if i > 0 {
			col = white.faded(0.9)
		}
		c.write(v.letters, l.text, l.face, box{inside.X, y, inside.W, l.tall}, col, center)
		y += l.tall
	}
}

const markHeight = 18

func (v *view) drawMark(c *canvas, inside box, glyph, text string, share float64) {
	f, h := v.face(11, true), v.px(markHeight)
	wide, _ := v.letters.size(text, f)
	pill := box{inside.X, inside.Y, wide + v.px(30), h}
	if text == "" || pill.W > inside.W {
		pill.W, text = v.px(24), ""
	}
	if pill.W > inside.W {
		return
	}
	ink := colour(0xFF1B1F24)
	c.fill(pill, float64(h)/2, colour(0xFFFFFFFF).faded(0.94*share))
	c.write(v.letters, glyph, v.icon(11), box{pill.X + v.px(6), pill.Y, v.px(14), h}, ink, center)
	c.write(v.letters, text, f, box{pill.X + v.px(23), pill.Y, pill.W - v.px(28), h}, ink, left)
}

func (v *view) moving() (share.Transfer, bool) {
	for _, t := range slices.Backward(v.status.Transfers) {
		if t.Ended.IsZero() && time.Since(t.Started) > 300*time.Millisecond {
			return t, true
		}
	}
	return share.Transfer{}, false
}

func (v *view) drawTileProgress(c *canvas, t setup.Tile, b box) {
	going, ok := v.moving()
	other := going.To
	if going.Incoming {
		other = going.From
	}
	ok = ok && other == t.Name
	share := v.motion.fade("sending "+t.Name, ok, calm)
	if share == 0 {
		return
	}
	done := 1.0
	if ok {
		done = going.Share()
	}
	done = v.motion.glide("sent "+t.Name, 0, done, calm, 0.003)
	track := box{b.X + v.px(12), b.bottom() - v.px(14), b.W - 2*v.px(12), v.px(4)}
	c.fill(track, float64(track.H)/2, colour(0x55FFFFFF).faded(share))
	track.W = max(int(float64(track.W)*done), track.H)
	c.fill(track, float64(track.H)/2, colour(0xFFFFFFFF).faded(share))
}

func (v *view) drawBar(c *canvas, b box) {
	v.drawCard(c, b, v.theme.CardStroke)
	w := v.words
	if d := v.drag; d != nil && d.Desk.Apart(d.Name) {
		v.drawBarText(c, b, glyphPower, gray, fmt.Sprintf(w.SwitchedOffHint, v.labelOf(d.Name)), "", nil)
		return
	}
	if v.held {
		text := w.PickHint
		if t := v.tile(v.over); t != nil && v.takesFiles(*t) {
			text = fmt.Sprintf(w.DropHere, v.labelOf(v.machineOf(t.Name)))
		}
		v.drawBarText(c, b, glyphSend, blue, text, "", nil)
		return
	}
	if going, ok := v.moving(); ok {
		v.drawTransfer(c, b, going)
		return
	}
	if t := v.tile(v.chosen); t != nil {
		v.drawDetails(c, b, *t)
		return
	}
	if v.state.Server && len(v.desk.tiles) == 1 {
		v.drawBarText(c, b, glyphAdd, green, w.AloneHint, "", nil)
		return
	}
	if len(v.desk.tiles) > 0 && v.asks() {
		v.drawBarText(c, b, glyphChart, green, w.StatisticsQuestion, "", []push{
			{ID: idPrivacy, Name: w.StatisticsMore, Label: w.StatisticsMore},
			{ID: idShareNothing, Name: w.StatisticsNo, Label: w.StatisticsNo},
			{ID: idShareUse, Name: w.StatisticsYes, Label: w.StatisticsYes},
		})
		return
	}
	if len(v.desk.tiles) > 0 {
		v.drawBarText(c, b, glyphTouch, blue, w.PickHint, "", nil)
	} else {
		text, _ := v.statusText()
		v.drawBarText(c, b, glyphSearch, blue, text, v.problem(), nil)
	}
}

func (v *view) drawBarText(c *canvas, b box, glyph string, tone colour, title, detail string, buttons []push) {
	side, icon := v.px(14), v.px(36)
	x := b.right() - side
	for _, p := range slices.Backward(buttons) {
		width := v.buttonWidth(p.Glyph, p.Label)
		x -= width
		v.drawButton(c, p, box{x, b.Y + (b.H-v.px(32))/2, width, v.px(32)})
		x -= v.px(8)
	}
	v.drawBadge(c, box{b.X + side, b.Y + (b.H-icon)/2, icon, icon}, glyph, tone)
	text := box{b.X + side + icon + v.px(12), b.Y, 0, b.H}
	text.W = x - text.X
	if detail == "" {
		f := v.face(14, false)
		parts := lines(v.letters, title, f, text.W)
		parts = parts[:min(len(parts), 2)]
		y := b.Y + (b.H-len(parts)*v.px(20))/2
		for i, s := range parts {
			c.write(v.letters, s, f, box{text.X, y + i*v.px(20), text.W, v.px(20)}, v.theme.Text, left)
		}
		return
	}
	y := b.Y + (b.H-v.px(38))/2
	c.write(v.letters, title, v.face(14, true), box{text.X, y, text.W, v.px(20)}, v.theme.Text, left)
	c.write(v.letters, detail, v.face(12, false), box{text.X, y + v.px(21), text.W, v.px(17)}, v.theme.Quiet, left)
}

func (v *view) drawDetails(c *canvas, b box, t setup.Tile) {
	w, machine := v.words, v.machineOf(t.Name)
	var facts []string
	for _, m := range v.status.Machines {
		if m.Name != machine || !t.Online {
			continue
		}
		if m.Delay > 0 {
			facts = append(facts, fmt.Sprintf("%d ms", max(m.Delay.Round(time.Millisecond).Milliseconds(), 1)))
		}
		if m.Address != "" {
			facts = append(facts, m.Address)
		}
		if m.Version != "" {
			facts = append(facts, fmt.Sprintf(w.VersionOf, strings.TrimPrefix(m.Version, "v")))
		}
	}
	if v.mine(t) {
		if v.facts.Address != "" {
			facts = append(facts, v.facts.Address)
		}
		facts = append(facts, fmt.Sprintf(w.VersionOf, v.facts.Version))
	}
	if t.Server {
		facts = append([]string{w.HasInput}, facts...)
	}
	facts = append([]string{v.tileState(t)}, facts...)

	var buttons []push
	if v.takesFiles(t) {
		buttons = append(buttons, push{ID: idSend, Name: w.SendFiles + ": " + v.labelOf(machine), Glyph: glyphSend, Label: w.SendFiles})
	}
	if v.visits(t) {
		label := w.TakeMouse
		if t.Name == v.state.Name {
			label = w.BringMouse
		}
		buttons = append(buttons, push{ID: idVisit, Name: label + ": " + t.Label, Glyph: glyphMouse, Label: label})
	}
	if v.state.Server && t.Apart {
		buttons = append(buttons, push{ID: idSwitch, Name: w.SwitchOn + ": " + t.Label, Glyph: glyphPower, Label: w.SwitchOn})
	}
	if v.state.Server && !v.mine(t) {
		buttons = append(buttons, push{ID: idRemove, Name: fmt.Sprintf(w.RemoveName, v.labelOf(machine)), Glyph: glyphDelete, Label: w.Remove})
	}
	v.drawBarText(c, b, glyphScreen, v.toneOf(t), t.Label, strings.Join(facts, "  ·  "), buttons)
}

func (v *view) namesOf(t share.Transfer) string {
	if len(t.Names) == 0 {
		return v.words.Files
	}
	if t.Count > 1 {
		return fmt.Sprintf(v.words.AndMore, t.Names[0], t.Count-1)
	}
	return t.Names[0]
}

func (v *view) drawTransfer(c *canvas, b box, t share.Transfer) {
	w := v.words
	text, glyph, tone := fmt.Sprintf(w.Sending, v.namesOf(t), t.To), glyphSend, blue
	var buttons []push
	if t.Incoming {
		text, glyph, tone = fmt.Sprintf(w.Receiving, v.namesOf(t), t.From), glyphReceive, teal
	} else {
		buttons = []push{{ID: fmt.Sprint(idCancelSend, t.ID), Name: w.Cancel, Label: w.Cancel}}
	}
	done := v.motion.glide(fmt.Sprint("transfer ", t.ID), 0, t.Share(), calm, 0.003)
	v.drawBarText(c, b, glyph, tone, text, fmt.Sprintf("%d%%  ·  %s / %s", int(t.Share()*100), bytesText(t.Moved), bytesText(t.Size)), buttons)
	line := v.px(3)
	track := box{b.X + v.px(8), b.bottom() - line - v.px(1), b.W - 2*v.px(8), line}
	track.W = max(int(float64(track.W)*done), line)
	c.fill(track, float64(line)/2, v.theme.Accent)
}

func bytesText(n int64) string {
	units := []string{"B", "KB", "MB", "GB", "TB"}
	size, i := float64(n), 0
	for size >= 1000 && i < len(units)-1 {
		size /= 1000
		i++
	}
	if i < 2 || size >= 100 {
		return fmt.Sprintf("%.0f %s", size, units[i])
	}
	return fmt.Sprintf("%.1f %s", size, units[i])
}

func (v *view) take(name string, x, y int) {
	t := v.tile(name)
	if t == nil || !v.state.Server || !v.desk.ready {
		return
	}
	at, up := v.onDesk(x, y)
	v.drag = &drag{Name: name, OffX: at - float64(t.Place.X), OffY: up - float64(t.Place.Y), Want: t.Place, Desk: v.state.Desk}
	v.chosen = name
}

func (v *view) pull(x, y int) {
	d := v.drag
	if d == nil {
		return
	}
	at, up := v.onDesk(x, y)
	d.Want.X, d.Want.Y = int32(math.Round(at-d.OffX)), int32(math.Round(up-d.OffY))
	next := v.state.Desk.Clone()
	next.Drag(d.Name, d.Want, v.state.Name)
	d.Desk = next
}

func (v *view) switchOff(name string, off bool) bool {
	t := v.tile(name)
	if t == nil || !v.state.Server || v.mine(*t) || !v.state.Desk.Has(name) {
		return false
	}
	next := v.state.Desk.Clone()
	if off {
		next.Aside(name, v.state.Name)
	} else {
		next.Move(name, t.Place, v.state.Name)
	}
	if next.Same(v.state.Desk) {
		return false
	}
	v.state.Desk = next
	return true
}

func (v *view) drop() bool {
	d := v.drag
	v.drag = nil
	if d == nil || d.Desk.Same(v.state.Desk) {
		return false
	}
	v.state.Desk = d.Desk
	return true
}

func (v *view) step(name string, dx, dy int32) bool {
	if !v.state.Server || !v.state.Desk.Has(name) {
		return false
	}
	from, _ := v.state.Desk.Place(name)
	for far := int32(60); far <= 12000; far += 60 {
		want := from
		want.X += dx * far
		want.Y += dy * far
		next := v.state.Desk.Clone()
		next.Move(name, want, v.state.Name)
		to, _ := next.Place(name)
		if (to.X-from.X)*dx+(to.Y-from.Y)*dy > 0 && !next.Same(v.state.Desk) {
			v.state.Desk = next
			return true
		}
	}
	return false
}

func (v *view) tileAt(x, y int) string {
	for i := len(v.hots) - 1; i >= 0; i-- {
		if name, ok := strings.CutPrefix(v.hots[i].ID, idScreen); ok && v.hots[i].Box.contains(x, y) {
			return name
		}
	}
	return ""
}
