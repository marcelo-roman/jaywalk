package layout

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/marcelo-roman/jaywalk/internal/geom"
)

type Size struct{ W, H int32 }

var Usual = Size{1920, 1080}

const (
	Snap = 90
	Away = 700

	farthest = 1200
)

type Desk struct {
	places map[string]geom.Rect
	apart  map[string]bool
}

func New() *Desk { return &Desk{places: map[string]geom.Rect{}, apart: map[string]bool{}} }

func (d *Desk) Put(name string, r geom.Rect) {
	if r.W <= 0 || r.H <= 0 {
		r.W, r.H = Usual.W, Usual.H
	}
	d.places[name] = r
}

func (d *Desk) Place(name string) (geom.Rect, bool) {
	r, ok := d.places[name]
	return r, ok
}

func (d *Desk) Has(name string) bool {
	_, ok := d.places[name]
	return ok
}

func (d *Desk) Remove(name string) {
	delete(d.places, name)
	delete(d.apart, name)
}

func (d *Desk) Apart(name string) bool { return d.apart[name] }

func (d *Desk) Part(name string, on bool) {
	if delete(d.apart, name); on && d.Has(name) {
		d.apart[name] = true
	}
}

func (d *Desk) Names() []string { return slices.Sorted(maps.Keys(d.places)) }

func (d *Desk) Places() map[string]geom.Rect { return maps.Clone(d.places) }

func (d *Desk) Clone() *Desk {
	return &Desk{places: maps.Clone(d.places), apart: maps.Clone(d.apart)}
}

func (d *Desk) Same(other *Desk) bool {
	if len(d.places) != len(other.places) || !maps.Equal(d.apart, other.apart) {
		return false
	}
	var shift geom.Point
	first := true
	for name, r := range d.places {
		o, ok := other.places[name]
		if !ok || o.W != r.W || o.H != r.H {
			return false
		}
		now := geom.Point{X: o.X - r.X, Y: o.Y - r.Y}
		if !first && now != shift {
			return false
		}
		shift, first = now, false
	}
	return true
}

func (d *Desk) Bounds() geom.Rect {
	var all geom.Rect
	for _, r := range d.places {
		all = all.Union(r)
	}
	return all
}

func (d *Desk) Next(from string, side geom.Side, at geom.Point, open func(string) bool) (string, geom.Point, bool) {
	here, ok := d.places[from]
	if !ok || d.apart[from] {
		return "", geom.Point{}, false
	}
	best, away := "", int64(0)
	for _, name := range d.Names() {
		r := d.places[name]
		if name == from || d.apart[name] || !open(name) {
			continue
		}
		gap, off, ok := ahead(here, r, side, at)
		if !ok {
			continue
		}
		cost := int64(off)<<32 + int64(gap)
		if best == "" || cost < away {
			best, away = name, cost
		}
	}
	if best == "" {
		return "", geom.Point{}, false
	}
	return best, d.places[best].Clamp(at), true
}

func ahead(here, r geom.Rect, side geom.Side, at geom.Point) (gap, off int32, ok bool) {
	along, low, high := at.Y, r.Y, r.Bottom()-1
	shared := min(here.Bottom(), r.Bottom()) - max(here.Y, r.Y)
	if side == geom.Up || side == geom.Down {
		along, low, high = at.X, r.X, r.Right()-1
		shared = min(here.Right(), r.Right()) - max(here.X, r.X)
	}
	switch side {
	case geom.Right:
		gap = r.X - here.Right()
	case geom.Left:
		gap = here.X - r.Right()
	case geom.Down:
		gap = r.Y - here.Bottom()
	case geom.Up:
		gap = here.Y - r.Bottom()
	}
	return max(gap, 0), max(low-along, along-high, 0), gap >= -1 && shared > 0
}

func touching(a, b geom.Rect) bool {
	wide := min(a.Right(), b.Right()) - max(a.X, b.X)
	tall := min(a.Bottom(), b.Bottom()) - max(a.Y, b.Y)
	return wide == 0 && tall > 0 || tall == 0 && wide > 0
}

func over(a, b geom.Rect) bool {
	return a.X < b.Right() && b.X < a.Right() && a.Y < b.Bottom() && b.Y < a.Bottom()
}

func (d *Desk) Dock(name string, want geom.Rect) geom.Rect { return dock(want, d.joined(name)) }

func (d *Desk) joined(but string) []geom.Rect {
	out := make([]geom.Rect, 0, len(d.places))
	for _, name := range d.Names() {
		if name != but && !d.apart[name] {
			out = append(out, d.places[name])
		}
	}
	return out
}

type line struct {
	at      int32
	aligned bool
}

func dock(want geom.Rect, others []geom.Rect) geom.Rect {
	if len(others) == 0 {
		return want
	}
	xs, ys := []line{{want.X, false}}, []line{{want.Y, false}}
	for _, o := range others {
		wide, tall := min(want.W, o.W)/4, min(want.H, o.H)/4
		xs = append(xs, line{o.Right(), true}, line{o.X - want.W, true}, line{o.X, true}, line{o.Right() - want.W, true},
			line{o.X + (o.W-want.W)/2, true}, line{o.X - want.W + wide, false}, line{o.Right() - wide, false})
		ys = append(ys, line{o.Bottom(), true}, line{o.Y - want.H, true}, line{o.Y, true}, line{o.Bottom() - want.H, true},
			line{o.Y + (o.H-want.H)/2, true}, line{o.Y - want.H + tall, false}, line{o.Bottom() - tall, false})
	}
	best, cost := want, int64(-1)
	for _, x := range xs {
		for _, y := range ys {
			r := geom.Rect{X: x.at, Y: y.at, W: want.W, H: want.H}
			c := pull(x, want.X) + pull(y, want.Y)
			if cost >= 0 && c >= cost || !fits(r, others) {
				continue
			}
			best, cost = r, c
		}
	}
	return best
}

func pull(l line, want int32) int64 {
	far := int64(l.at - want)
	if l.aligned && far >= -Snap && far <= Snap {
		return max(far, -far)
	}
	return far*far + Snap + 1
}

func fits(r geom.Rect, others []geom.Rect) bool {
	held := false
	for _, o := range others {
		if over(r, o) {
			return false
		}
		if touching(r, o) {
			wide := min(r.Right(), o.Right()) - max(r.X, o.X)
			tall := min(r.Bottom(), o.Bottom()) - max(r.Y, o.Y)
			held = held || wide >= min(r.W, o.W)/4 || tall >= min(r.H, o.H)/4
		}
	}
	return held
}

func (d *Desk) Move(name string, want geom.Rect, start string) {
	if !d.Has(name) {
		return
	}
	delete(d.apart, name)
	d.places[name] = d.Dock(name, want)
	d.Gather(start)
}

func (d *Desk) Drag(name string, want geom.Rect, start string) {
	near := d.joined(name)
	if !d.Has(name) || name == start || len(near) == 0 || !far(want, near) {
		d.Move(name, want, start)
		return
	}
	d.places[name] = reel(want, near)
	d.apart[name] = true
	d.Gather(start)
}

func reel(r geom.Rect, others []geom.Rect) geom.Rect {
	var all geom.Rect
	for _, o := range others {
		all = all.Union(o)
	}
	r.X = min(max(r.X, all.X-farthest-r.W), all.Right()+farthest)
	r.Y = min(max(r.Y, all.Y-farthest-r.H), all.Bottom()+farthest)
	return r
}

func (d *Desk) Aside(name, start string) {
	r, near := d.places[name], d.joined(name)
	if !d.Has(name) || name == start || len(near) == 0 {
		return
	}
	var all geom.Rect
	for _, o := range near {
		all = all.Union(o)
	}
	r.X, r.Y = min(max(r.X, all.X), max(all.Right()-r.W, all.X)), all.Bottom()+Away
	d.places[name] = r
	d.apart[name] = true
	d.Gather(start)
}

func far(r geom.Rect, others []geom.Rect) bool {
	return !slices.ContainsFunc(others, func(o geom.Rect) bool { return distance(r, o) < Away*Away })
}

func (d *Desk) Gather(start string) {
	if len(d.places) < 2 {
		return
	}
	if !d.Has(start) || d.apart[start] {
		if start = d.first(); start == "" {
			return
		}
	}
	d.join(start)
	for _, name := range d.Names() {
		if d.apart[name] {
			d.places[name] = aside(d.places[name], d.only(d.settled(name)))
		}
	}
}

func (d *Desk) first() string {
	for _, name := range d.Names() {
		if !d.apart[name] {
			return name
		}
	}
	return ""
}

func (d *Desk) settled(name string) map[string]bool {
	out := map[string]bool{}
	for _, other := range d.Names() {
		if !d.apart[other] || other < name {
			out[other] = true
		}
	}
	return out
}

func aside(want geom.Rect, others []geom.Rect) geom.Rect {
	if !slices.ContainsFunc(others, func(o geom.Rect) bool { return over(want, o) }) {
		return want
	}
	return dock(want, others)
}

func (d *Desk) join(start string) {
	kept := map[string]bool{start: true}
	for len(kept) < len(d.places)-len(d.apart) {
		if d.spread(kept) {
			continue
		}
		name, near := "", int64(0)
		for _, n := range d.Names() {
			if kept[n] || d.apart[n] {
				continue
			}
			for k := range kept {
				if far := distance(d.places[n], d.places[k]); name == "" || far < near {
					name, near = n, far
				}
			}
		}
		d.places[name] = dock(d.places[name], d.only(kept))
		kept[name] = true
	}
}

func (d *Desk) spread(kept map[string]bool) bool {
	grew := false
	for _, n := range d.Names() {
		if kept[n] || d.apart[n] {
			continue
		}
		near := d.only(kept)
		if fits(d.places[n], near) {
			kept[n], grew = true, true
		}
	}
	return grew
}

func (d *Desk) only(names map[string]bool) []geom.Rect {
	out := make([]geom.Rect, 0, len(names))
	for _, n := range d.Names() {
		if names[n] {
			out = append(out, d.places[n])
		}
	}
	return out
}

func distance(a, b geom.Rect) int64 {
	x := int64(max(a.X-b.Right(), b.X-a.Right(), 0))
	y := int64(max(a.Y-b.Bottom(), b.Y-a.Bottom(), 0))
	return x*x + y*y
}

func (d *Desk) Add(beside string, group map[string]geom.Rect) {
	if len(group) == 0 {
		return
	}
	var all geom.Rect
	for _, r := range group {
		all = all.Union(r)
	}
	at := all
	if near, ok := d.places[beside]; ok && !d.apart[beside] {
		at.X, at.Y = near.Right(), near.Y+(near.H-all.H)/2
		at = d.Dock("", at)
	} else if len(d.places) > 0 {
		at = d.Dock("", at)
	}
	for name, r := range group {
		d.Put(name, geom.Rect{X: r.X - all.X + at.X, Y: r.Y - all.Y + at.Y, W: r.W, H: r.H})
	}
}

func (d *Desk) Split(name string, parts []geom.Rect) {
	r, ok := d.places[name]
	if !ok || len(parts) < 2 {
		return
	}
	var all geom.Rect
	for _, p := range parts {
		all = all.Union(p)
	}
	for i, p := range parts {
		d.Put(PartOf(name, i), geom.Rect{X: r.X + p.X - all.X, Y: r.Y + p.Y - all.Y, W: p.W, H: p.H})
	}
}

func PartOf(machine string, i int) string {
	if i == 0 {
		return machine
	}
	return fmt.Sprintf("%s-%d", machine, i+1)
}

func WholeOf(screen string) (machine string, part bool) {
	i := strings.LastIndex(screen, "-")
	if i <= 0 {
		return screen, false
	}
	if n, err := strconv.Atoi(screen[i+1:]); err != nil || n < 2 || PartOf(screen[:i], n-1) != screen {
		return screen, false
	}
	return screen[:i], true
}

func Clash(name string, machines []string) string {
	whole, part := WholeOf(name)
	for _, other := range machines {
		if other == name {
			continue
		}
		if part && other == whole {
			return other
		}
		if theirs, part := WholeOf(other); part && theirs == name {
			return other
		}
	}
	return ""
}

func (d *Desk) Merge(machine string, screens []string) {
	var all geom.Rect
	for _, name := range screens {
		all = all.Union(d.places[name])
		d.Remove(name)
	}
	d.Put(machine, all)
}

func (d *Desk) Resize(start string, sizes map[string]Size) bool {
	changed := false
	next := d.Clone()
	for name, size := range sizes {
		if r, ok := d.places[name]; ok && size.W > 0 && size.H > 0 && (r.W != size.W || r.H != size.H) {
			next.places[name] = geom.Rect{X: r.X, Y: r.Y, W: size.W, H: size.H}
			changed = true
		}
	}
	if !changed {
		return false
	}
	if !d.Has(start) || d.apart[start] {
		if start = d.first(); start == "" {
			d.places = next.places
			return true
		}
	}
	placed := map[string]bool{start: true}
	queue := []string{start}
	for len(queue) > 0 {
		from := queue[0]
		queue = queue[1:]
		for _, name := range d.Names() {
			if placed[name] || d.apart[name] || !touching(d.places[from], d.places[name]) {
				continue
			}
			want := follow(d.places[from], d.places[name], next.places[from], next.places[name])
			next.places[name] = settle(want, next.only(placed))
			placed[name] = true
			queue = append(queue, name)
		}
	}
	d.places = next.places
	d.Gather(start)
	return true
}

func settle(want geom.Rect, others []geom.Rect) geom.Rect {
	if fits(want, others) {
		return want
	}
	return dock(want, others)
}

func follow(from, was, now, r geom.Rect) geom.Rect {
	slide := func(a, asize, b, bsize, na, nasize, nbsize int32) int32 {
		if a == b {
			return na
		}
		if a+asize == b+bsize {
			return na + nasize - nbsize
		}
		share := float64(b-a+bsize) / float64(asize+bsize)
		return na - nbsize + int32(share*float64(nasize+nbsize)+0.5)
	}
	equal := func(a, asize, b, bsize, na, nasize, nbsize int32) int32 {
		if a == b && asize == bsize {
			return na + (nasize-nbsize)/2
		}
		return slide(a, asize, b, bsize, na, nasize, nbsize)
	}
	switch {
	case was.X == from.Right():
		r.X, r.Y = now.Right(), equal(from.Y, from.H, was.Y, was.H, now.Y, now.H, r.H)
	case was.Right() == from.X:
		r.X, r.Y = now.X-r.W, equal(from.Y, from.H, was.Y, was.H, now.Y, now.H, r.H)
	case was.Y == from.Bottom():
		r.Y, r.X = now.Bottom(), equal(from.X, from.W, was.X, was.W, now.X, now.W, r.W)
	default:
		r.Y, r.X = now.Y-r.H, equal(from.X, from.W, was.X, was.W, now.X, now.W, r.W)
	}
	return r
}

func FromLinks(links map[string]map[string]string, start string) (*Desk, error) {
	d := New()
	d.Put(start, geom.Rect{})
	sides := map[string]map[geom.Side]string{start: {}}
	link := func(from string, side geom.Side, to string) {
		if sides[from] == nil {
			sides[from] = map[geom.Side]string{}
		}
		if _, taken := sides[from][side]; !taken {
			sides[from][side] = to
		}
	}
	for _, name := range slices.Sorted(maps.Keys(links)) {
		if sides[name] == nil {
			sides[name] = map[geom.Side]string{}
		}
		for word, to := range links[name] {
			side, ok := geom.ParseSide(word)
			if !ok {
				return nil, fmt.Errorf("screen %s: %q is not a side, use left, right, up or down", name, word)
			}
			if to == name {
				return nil, fmt.Errorf("screen %s: it cannot be beside itself", name)
			}
			sides[name][side] = to
		}
	}
	for _, name := range slices.Sorted(maps.Keys(links)) {
		for _, side := range geom.Sides {
			if to, ok := sides[name][side]; ok {
				link(to, side.Opposite(), name)
			}
		}
	}
	queue := []string{start}
	for len(queue) > 0 {
		from := queue[0]
		queue = queue[1:]
		for _, side := range geom.Sides {
			to, ok := sides[from][side]
			if !ok || d.Has(to) {
				continue
			}
			d.Put(to, d.Dock(to, beside(d.places[from], side)))
			queue = append(queue, to)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(sides)) {
		if !d.Has(name) {
			d.Add(start, map[string]geom.Rect{name: {W: Usual.W, H: Usual.H}})
		}
	}
	return d, nil
}

func beside(r geom.Rect, side geom.Side) geom.Rect {
	switch side {
	case geom.Left:
		r.X -= r.W
	case geom.Right:
		r.X += r.W
	case geom.Up:
		r.Y -= r.H
	case geom.Down:
		r.Y += r.H
	}
	return r
}
