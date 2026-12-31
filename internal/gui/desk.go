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
	largestZoom = 0.2
	barHeight   = 64
	tileGap     = 3
	islandWidth = 760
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
		banner := b.centered(min(b.W, v.px(islandWidth)), b.H)
		used := v.drawWarning(c, banner, fmt.Sprintf(v.words.OtherServer, strings.Join(v.status.Others, ", "))+"\n"+v.words.OtherServerDetail).Y - b.Y
		b.Y += used
		b.H -= used
	}
	v.desk.tiles = v.tiles()
	if len(v.desk.tiles) == 0 {
		v.desk.area = b
		v.drawTrouble(c, b, v.unlinked())
		return
	}
	bar := box{b.X, b.bottom() - v.px(barHeight), b.W, v.px(barHeight)}
	b.H -= bar.H + v.px(12)
	v.desk.area = b
	v.drawDesk(c)
	v.drawBar(c, bar)
}

func (v *view) drawDots(c *canvas, b box) {
	step, size := v.px(24), max(1, v.px(1.5))
	cx, cy := float64(b.X)+float64(b.W)/2, float64(b.Y)+float64(b.H)/2
	for y := b.Y + step; y < b.bottom()-step/2; y += step {
		for x := b.X + step; x < b.right()-step/2; x += step {
			away := math.Hypot((float64(x)-cx)/cx, (float64(y)-cy)/cy)
			c.fill(box{x, y, size, size}, float64(size)/2, v.theme.Dot.faded(1.15-min(away, 1.1)))
		}
	}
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
	if v.alone() {
		all = all.Union(v.vacant())
	}
	room := v.desk.area.inset(v.px(12))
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
	if v.alone() {
		v.drawVacant(c)
	}
	v.drawFlight(c, places)
}

func (v *view) alone() bool {
	return v.state.Server && v.status.Link == Linked && len(v.desk.tiles) == 1
}

func (v *view) vacant() geom.Rect {
	r := v.desk.tiles[0].Place
	r.X += r.W
	return r
}

func (v *view) drawVacant(c *canvas) {
	r, gap := v.vacant(), float64(v.px(tileGap))
	x0, y0 := v.onScreen(float64(r.X), float64(r.Y))
	x1, y1 := v.onScreen(float64(r.X+r.W), float64(r.Y+r.H))
	b := box{int(x0 + gap), int(y0 + gap), int(x1 - x0 - 2*gap), int(y1 - y0 - 2*gap)}
	h := v.add(idAdd, v.words.AddMachine, pushButton, b)
	radius, over := float64(v.px(7)), v.motion.fade("over "+idAdd, v.hover == idAdd, quick)
	breath := 0.5 - 0.5*math.Cos(2*math.Pi*v.motion.loop(2.8))
	c.fill(b, radius, v.theme.Accent.faded(0.05+0.05*breath+0.06*over))
	c.outline(b, radius, v.px(2), v.theme.Accent.faded(0.35+0.25*breath+0.4*over))
	size, line := v.px(44)+int(over*float64(v.px(4))), v.px(20)
	y := b.Y + (b.H-v.px(44)-v.px(10)-line)/2
	badge := box{b.X + b.W/2, y + v.px(22), 0, 0}.inset(-size / 2)
	c.fill(badge, float64(badge.W)/2, v.theme.Accent)
	c.write(v.letters, glyphAdd, v.icon(18), badge, v.theme.OnAccent, center)
	c.write(v.letters, v.words.AddMachine, v.face(14, true), box{b.X + v.px(6), y + v.px(54), b.W - v.px(12), line}, v.theme.Text, center)
	v.drawFocus(c, h, radius)
}

func (v *view) drawFlight(c *canvas, places map[string]box) {
	going, ok := v.moving()
	if !ok {
		return
	}
	from, known := places[going.From]
	to, there := places[going.To]
	if !known || !there {
		return
	}
	t := v.motion.loop(1.5)
	if v.motion.still {
		t = 0.5
	}
	way, size := smooth(t), v.px(34)
	x := float64(from.X+from.W/2) + way*float64(to.X+to.W/2-from.X-from.W/2)
	y := float64(from.Y+from.H/2) + way*float64(to.Y+to.H/2-from.Y-from.H/2) - math.Sin(way*math.Pi)*float64(v.px(26))
	share := min(min(t, 1-t)*6, 1)
	at := box{int(x) - size/2, int(y) - size/2, size, size}
	c.shadow(at, float64(v.px(9)), v.px(8), 0.3*share)
	c.fill(at, float64(v.px(9)), colour(0xFFFFFFFF).faded(share))
	c.write(v.letters, glyphFile, v.icon(17), at, teal.faded(share), center)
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
			if at.empty() {
				continue
			}
			flash := 0.0
			if a.Active || b.Active {
				who := a.Name
				if b.Active {
					who = b.Name
				}
				flash = 1 - v.motion.appear("cross "+a.Name+"|"+b.Name+"|"+who, slow)
			}
			c.fill(at.inset(-int(flash*float64(v.px(4)))), wide/2+flash*float64(v.px(4)), v.theme.Accent.faded(0.35*flash*share))
			c.fill(at, wide/2, v.theme.Accent.faded((0.55+0.45*flash)*share))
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
	case t.Online && v.status.Link == Linked:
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
	awake := v.motion.fade("awake "+t.Name, t.Online && !t.Paused && !t.Apart && (v.mine(t) || !v.status.Paused && v.status.Link == Linked), calm)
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
	glyph, text string
	face        face
	tall        int
}

func (v *view) stateGlyph(t setup.Tile) string {
	switch {
	case t.Apart:
		return glyphPower
	case t.Paused || v.status.Paused && v.mine(t):
		return glyphPause
	case t.Active && v.status.Link == Linked:
		return glyphMouse
	case v.mine(t):
		return ""
	case t.Online && v.status.Link == Linked:
		return glyphSuccess
	}
	return glyphUnplugged
}

func (v *view) drawTileText(c *canvas, t setup.Tile, m geom.Rect, main bool, b box, share float64) {
	inside := b.inset(v.px(5))
	white := colour(0xFFFFFFFF).faded(share)
	big := 0.0
	if inside.H > v.px(130) {
		big = 1
	}
	small, low := v.face(12+big, false), v.px(16+2*big)
	size := caption{"", resolution(m), small, low}
	all := []caption{size}
	if main {
		name := caption{"", t.Label, v.face(14+3*big, true), v.px(20 + 4*big)}
		if inside.H < name.tall {
			name.face = v.face(11, true)
		}
		all = []caption{name, size}
		if state := v.tileState(t); state != "" {
			all = append(all, caption{v.stateGlyph(t), state, small, low})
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
	y := inside.Y + (inside.H-tall)/2
	for i, l := range all[:fits] {
		col := white
		if i > 0 {
			col = white.faded(0.9)
		}
		at := box{inside.X, y, inside.W, l.tall}
		if icon := v.px(18); l.glyph != "" {
			wide, _ := v.letters.size(l.text, l.face)
			if wide+icon <= inside.W {
				at.X += (inside.W - wide - icon) / 2
				c.write(v.letters, l.glyph, v.icon(12), box{at.X, y, v.px(14), l.tall}, col, center)
				at.X, at.W = at.X+icon, wide+v.px(2)
			}
		}
		c.write(v.letters, l.text, l.face, at, col, center)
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

type fact struct{ glyph, text string }

type island struct {
	glyph   string
	tone    colour
	title   string
	facts   []fact
	buttons []push
	done    float64
}

func (v *view) drawBar(c *canvas, b box) {
	if i := v.island(); i != nil {
		v.drawIsland(c, b, i)
		return
	}
	if v.drag == nil {
		v.drawQuick(c, b)
	}
}

func (v *view) island() *island {
	w := v.words
	if d := v.drag; d != nil {
		if !d.Desk.Apart(d.Name) {
			return nil
		}
		return &island{glyph: glyphPower, tone: gray, title: fmt.Sprintf(w.SwitchedOffHint, v.labelOf(d.Name))}
	}
	if v.held {
		text := w.DropHint
		if t := v.tile(v.over); t != nil && v.takesFiles(*t) {
			text = fmt.Sprintf(w.DropHere, v.labelOf(v.machineOf(t.Name)))
		}
		return &island{glyph: glyphSend, tone: blue, title: text}
	}
	if going, ok := v.moving(); ok {
		return v.transferIsland(going)
	}
	if t := v.tile(v.chosen); t != nil {
		return v.details(*t)
	}
	if t := v.problem(); t != nil {
		return &island{glyph: glyphWarning, tone: warningMark, title: t.title, facts: []fact{{"", t.steps[0]}}, buttons: t.buttons}
	}
	if !v.state.Server && v.status.Link == Searching {
		return &island{glyph: glyphSearch, tone: blue, title: w.Searching, facts: []fact{{glyphUpdate, w.Retrying}}, buttons: v.unlinked().buttons}
	}
	if v.status.Paused {
		return &island{glyph: glyphPause, tone: amber, title: w.Paused, facts: []fact{{"", w.PausedHint}}}
	}
	if v.alone() {
		return &island{glyph: glyphInfo, tone: blue, title: w.AloneHint, buttons: []push{
			{ID: idCopyInstall, Name: w.CopyInstall, Glyph: glyphCopy, Label: w.CopyInstall},
		}}
	}
	if v.asks() {
		return &island{glyph: glyphChart, tone: green, title: w.StatisticsQuestion, buttons: []push{
			{ID: idPrivacy, Name: w.StatisticsMore, Label: w.StatisticsMore},
			{ID: idShareNothing, Name: w.StatisticsNo, Label: w.StatisticsNo},
			{ID: idShareUse, Name: w.StatisticsYes, Label: w.StatisticsYes},
		}}
	}
	if v.state.Invites(time.Now()) {
		return v.invitation()
	}
	return nil
}

func (v *view) drawHints(c *canvas, b box) {
	w := v.words
	hints := []fact{{glyphTouch, w.HintClick}, {glyphFile, w.HintFiles}, {glyphInfo, w.ClientHint}}
	if v.state.Server {
		hints = []fact{{glyphMove, w.HintDrag}, {glyphMouse, w.HintRight}, {glyphEdit, w.HintDouble}, {glyphFile, w.HintFiles}}
	}
	f, icon, gap := v.face(12, false), v.px(22), v.px(24)
	all, fits := -gap, 0
	for _, h := range hints {
		wide, _ := v.letters.size(h.text, f)
		if all+gap+icon+wide > b.W {
			break
		}
		all, fits = all+gap+icon+wide, fits+1
	}
	x := b.X + (b.W-all)/2
	for _, h := range hints[:fits] {
		wide, _ := v.letters.size(h.text, f)
		c.write(v.letters, h.glyph, v.icon(14), box{x, b.Y, v.px(16), b.H}, v.theme.Quiet, center)
		c.write(v.letters, h.text, f, box{x + icon, b.Y, wide + v.px(2), b.H}, v.theme.Quiet, left)
		x += icon + wide + gap
	}
}

func (v *view) islandButton(p push) int {
	if p.Label == "" {
		return v.px(34)
	}
	return v.buttonWidth(p.Glyph, p.Label)
}

func (v *view) drawIsland(c *canvas, b box, i *island) {
	side, icon, gap := v.px(14), v.px(38), v.px(8)
	title, small := v.face(14, len(i.facts) > 0), v.face(12, false)
	wide, _ := v.letters.size(i.title, title)
	second := 0
	for n, k := range i.facts {
		one, _ := v.letters.size(k.text, small)
		if second += one; k.glyph != "" {
			second += v.px(18)
		}
		if n > 0 {
			second += v.px(14)
		}
	}
	rest := 2*side + icon + v.px(12)
	for _, p := range i.buttons {
		rest += v.islandButton(p) + gap
	}
	if len(i.buttons) > 0 {
		rest += v.px(12)
	}
	most := min(b.W, max(v.px(islandWidth), rest+v.px(200)))
	want := min(max(wide, second)+v.px(6)+rest, most)
	want = int(v.motion.slide("island width", float64(want), calm*1.4))
	rise := smooth(v.motion.appear("island", calm))
	at := box{b.X + (b.W-want)/2, b.Y + int((1-rise)*float64(v.px(18))), want, b.H}
	radius := float64(v.px(14))
	c.shadow(at, radius, v.px(18), 0.16*rise)
	c.fill(at, radius, v.theme.Float)
	c.outline(at, radius, max(1, v.px(1)), v.theme.CardStroke)

	x := at.right() - side
	for _, p := range slices.Backward(i.buttons) {
		width, tall := v.islandButton(p), v.px(34)
		x -= width
		spot := box{x, at.Y + (at.H-tall)/2, width, tall}
		if p.Label == "" {
			v.drawIcon(c, p, spot)
		} else {
			v.drawButton(c, p, spot)
		}
		x -= gap
	}
	v.drawBadge(c, box{at.X + side, at.Y + (at.H-icon)/2, icon, icon}, i.glyph, i.tone)
	text := box{at.X + side + icon + v.px(12), at.Y, 0, at.H}
	text.W = x - text.X
	if len(i.facts) == 0 {
		parts := lines(v.letters, i.title, title, text.W)
		parts = parts[:min(len(parts), 2)]
		y := at.Y + (at.H-len(parts)*v.px(20))/2
		for n, s := range parts {
			c.write(v.letters, s, title, box{text.X, y + n*v.px(20), text.W, v.px(20)}, v.theme.Text, left)
		}
	} else {
		y := at.Y + (at.H-v.px(38))/2
		c.write(v.letters, i.title, title, box{text.X, y, text.W, v.px(20)}, v.theme.Text, left)
		v.drawFacts(c, box{text.X, y + v.px(21), text.W, v.px(17)}, i.facts)
	}
	if i.done > 0 {
		line := v.px(3)
		track := box{at.X + side, at.bottom() - line - v.px(3), at.W - 2*side, line}
		c.fill(track, float64(line)/2, v.theme.Hover)
		track.W = max(int(float64(track.W)*i.done), line)
		c.fill(track, float64(line)/2, v.theme.Accent)
	}
}

func (v *view) drawFacts(c *canvas, b box, facts []fact) {
	f, end := v.face(12, false), b.right()
	for i, k := range facts {
		wide, _ := v.letters.size(k.text, f)
		icon := 0
		if k.glyph != "" {
			icon = v.px(18)
		}
		if i > 0 && b.X+icon+wide > end {
			return
		}
		c.write(v.letters, k.glyph, v.icon(12), box{b.X, b.Y, v.px(14), b.H}, v.theme.Quiet, center)
		c.write(v.letters, k.text, f, box{b.X + icon, b.Y, min(wide+v.px(2), end-b.X-icon), b.H}, v.theme.Quiet, left)
		b.X += icon + wide + v.px(14)
	}
}

func (v *view) details(t setup.Tile) *island {
	w, machine := v.words, v.machineOf(t.Name)
	facts := []fact{{v.stateGlyph(t), v.tileState(t)}}
	if t.Server {
		facts = append([]fact{{glyphKeyboard, w.HasInput}}, facts...)
	}
	for _, m := range v.status.Machines {
		if m.Name != machine || !t.Online {
			continue
		}
		if m.Delay > 0 {
			facts = append(facts, fact{glyphSpeed, fmt.Sprintf("%d ms", max(m.Delay.Round(time.Millisecond).Milliseconds(), 1))})
		}
		if m.Address != "" {
			facts = append(facts, fact{glyphGlobe, m.Address})
		}
		if m.Version != "" {
			facts = append(facts, fact{glyphInfo, fmt.Sprintf(w.VersionOf, strings.TrimPrefix(m.Version, "v"))})
		}
	}
	if v.mine(t) {
		if v.facts.Address != "" {
			facts = append(facts, fact{glyphGlobe, v.facts.Address})
		}
		facts = append(facts, fact{glyphInfo, fmt.Sprintf(w.VersionOf, v.facts.Version)})
	}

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
	if v.state.Server {
		buttons = append(buttons, push{ID: idProps, Name: w.Properties, Glyph: glyphEdit})
	}
	if v.state.Server && !v.mine(t) {
		buttons = append(buttons, push{ID: idRemove, Name: fmt.Sprintf(w.RemoveName, v.labelOf(machine)), Glyph: glyphDelete, Tone: red})
	}
	if v.state.Server || t.Server || v.mine(t) {
		buttons = append(buttons, push{ID: idMore, Name: w.MoreActions, Glyph: glyphMore})
	}
	return &island{glyph: glyphScreen, tone: v.toneOf(t), title: t.Label, facts: facts, buttons: buttons}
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

func (v *view) transferIsland(t share.Transfer) *island {
	w := v.words
	i := &island{glyph: glyphSend, tone: blue, title: fmt.Sprintf(w.Sending, v.namesOf(t), t.To),
		buttons: []push{{ID: fmt.Sprint(idCancelSend, t.ID), Name: w.Cancel, Label: w.Cancel}}}
	if t.Incoming {
		i.glyph, i.tone, i.title, i.buttons = glyphReceive, teal, fmt.Sprintf(w.Receiving, v.namesOf(t), t.From), nil
	}
	i.facts = []fact{{"", fmt.Sprintf("%d%%", int(t.Share()*100))}, {"", bytesText(t.Moved) + " / " + bytesText(t.Size)}}
	i.done = max(v.motion.glide(fmt.Sprint("transfer ", t.ID), 0, t.Share(), calm, 0.003), 0.001)
	return i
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
