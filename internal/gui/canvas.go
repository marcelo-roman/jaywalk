package gui

import "math"

type colour uint32

func opaque(rgb uint32) colour { return colour(0xFF000000 | rgb) }

func (c colour) channels() (a, r, g, b uint32) {
	return uint32(c) >> 24, uint32(c) >> 16 & 0xFF, uint32(c) >> 8 & 0xFF, uint32(c) & 0xFF
}

func (c colour) faded(by float64) colour {
	a := math.Round(float64(uint32(c)>>24) * by)
	return colour(uint32(a)<<24 | uint32(c)&0xFFFFFF)
}

func (c colour) darker(by float64) colour {
	a, r, g, b := c.channels()
	return colour(a<<24 | uint32(float64(r)*by)<<16 | uint32(float64(g)*by)<<8 | uint32(float64(b)*by))
}

func mix(from, to colour, t float64) colour {
	t = min(max(t, 0), 1)
	fa, fr, fg, fb := from.channels()
	ta, tr, tg, tb := to.channels()
	part := func(f, to uint32) uint32 { return uint32(math.Round(float64(f) + (float64(to)-float64(f))*t)) }
	return colour(part(fa, ta)<<24 | part(fr, tr)<<16 | part(fg, tg)<<8 | part(fb, tb))
}

type box struct{ X, Y, W, H int }

func (b box) right() int  { return b.X + b.W }
func (b box) bottom() int { return b.Y + b.H }

func (b box) contains(x, y int) bool {
	return x >= b.X && x < b.right() && y >= b.Y && y < b.bottom()
}

func (b box) inset(d int) box { return box{b.X + d, b.Y + d, b.W - 2*d, b.H - 2*d} }

func (b box) centered(w, h int) box { return box{b.X + (b.W-w)/2, b.Y + (b.H-h)/2, w, h} }

type canvas struct {
	W, H int
	Pix  []uint32
}

func newCanvas(w, h int) *canvas { return &canvas{W: w, H: h, Pix: make([]uint32, w*h)} }

func (c *canvas) at(x, y int) colour { return colour(c.Pix[y*c.W+x]) }

func (c *canvas) blend(i int, col colour, cover float64) {
	a, r, g, b := col.channels()
	share := uint32(math.Round(float64(a) * cover * 257))
	if share == 0 {
		return
	}
	if share >= 65535 {
		c.Pix[i] = 0xFF000000 | uint32(col)&0xFFFFFF
		return
	}
	old, rest := c.Pix[i], 65535-share
	one := func(shift, to uint32) uint32 { return ((old>>shift&0xFF)*rest + to*share + 32767) / 65535 << shift }
	c.Pix[i] = 0xFF000000 | one(16, r) | one(8, g) | one(0, b)
}

func (c *canvas) span(y, x0, x1 int, col colour) {
	if x0 >= x1 {
		return
	}
	row := c.Pix[y*c.W+x0 : y*c.W+x1]
	a, r, g, b := col.channels()
	if a == 255 {
		for i := range row {
			row[i] = uint32(col)
		}
		return
	}
	rest := 255 - a
	r, g, b = r*a+127, g*a+127, b*a+127
	for i, old := range row {
		row[i] = 0xFF000000 | ((old>>16&0xFF)*rest+r)/255<<16 | ((old>>8&0xFF)*rest+g)/255<<8 | ((old&0xFF)*rest+b)/255
	}
}

func (c *canvas) clear(col colour) {
	for i := range c.Pix {
		c.Pix[i] = uint32(col)
	}
}

func cover(b box, radius float64, x, y int) float64 {
	hw, hh := float64(b.W)/2, float64(b.H)/2
	radius = min(radius, hw, hh)
	dx := math.Abs(float64(x)+0.5-float64(b.X)-hw) - hw + radius
	dy := math.Abs(float64(y)+0.5-float64(b.Y)-hh) - hh + radius
	distance := math.Hypot(max(dx, 0), max(dy, 0)) + min(max(dx, dy), 0) - radius
	return min(max(0.5-distance, 0), 1)
}

func (c *canvas) clip(b box) (x0, y0, x1, y1 int) {
	return max(b.X, 0), max(b.Y, 0), min(b.right(), c.W), min(b.bottom(), c.H)
}

func (c *canvas) paint(b box, radius float64, of func(x, y int) colour) {
	x0, y0, x1, y1 := c.clip(b)
	corner := int(math.Ceil(radius))
	for y := y0; y < y1; y++ {
		straight := y >= b.Y+corner && y < b.bottom()-corner
		for x := x0; x < x1; x++ {
			share := 1.0
			if !straight && (x < b.X+corner || x >= b.right()-corner) {
				share = cover(b, radius, x, y)
			}
			c.blend(y*c.W+x, of(x, y), share)
		}
	}
}

func (c *canvas) fill(b box, radius float64, col colour) {
	if uint32(col)>>24 == 0 {
		return
	}
	x0, y0, x1, y1 := c.clip(b)
	corner := int(math.Ceil(radius))
	for y := y0; y < y1; y++ {
		if y >= b.Y+corner && y < b.bottom()-corner {
			c.span(y, x0, x1, col)
			continue
		}
		from, to := min(max(b.X+corner, x0), x1), min(max(b.right()-corner, x0), x1)
		for x := x0; x < from; x++ {
			c.blend(y*c.W+x, col, cover(b, radius, x, y))
		}
		c.span(y, from, to, col)
		for x := max(to, from); x < x1; x++ {
			c.blend(y*c.W+x, col, cover(b, radius, x, y))
		}
	}
}

func (c *canvas) outline(b box, radius float64, width int, col colour) {
	x0, y0, x1, y1 := c.clip(b)
	inner := b.inset(width)
	innerRadius := max(radius-float64(width), 0)
	corner := max(int(math.Ceil(radius)), width)
	left, right := b.X+corner, b.right()-corner
	for y := y0; y < y1; y++ {
		if y >= b.Y+corner && y < b.bottom()-corner {
			c.span(y, x0, min(b.X+width, x1), col)
			c.span(y, max(b.right()-width, x0), x1, col)
			continue
		}
		if y < b.Y+width || y >= b.bottom()-width {
			c.span(y, max(left, x0), min(right, x1), col)
		}
		for x := x0; x < x1; x++ {
			if x >= left && x < right {
				x = right - 1
				continue
			}
			if share := cover(b, radius, x, y) - cover(inner, innerRadius, x, y); share > 0 {
				c.blend(y*c.W+x, col, share)
			}
		}
	}
}

func (c *canvas) shadow(b box, radius float64, size int, strength float64) {
	b.Y += size / 4
	around := b.inset(-size)
	x0, y0, x1, y1 := c.clip(around)
	hw, hh := float64(b.W)/2, float64(b.H)/2
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			dx := math.Abs(float64(x)+0.5-float64(b.X)-hw) - hw + radius
			dy := math.Abs(float64(y)+0.5-float64(b.Y)-hh) - hh + radius
			away := math.Hypot(max(dx, 0), max(dy, 0)) + min(max(dx, dy), 0) - radius
			if t := 1 - away/float64(size); t > 0 {
				t = min(t, 1)
				c.blend(y*c.W+x, 0xFF000000, strength*t*t)
			}
		}
	}
}

func (c *canvas) glow(b box, radius float64, height int, col colour, strength float64) {
	cx, rx, ry := float64(b.X)+0.85*float64(b.W), 0.9*float64(b.W), float64(height)
	area := b
	area.H = min(b.H, height)
	x0, y0, x1, y1 := c.clip(area)
	alpha, _, _, _ := col.channels()
	corner := int(math.Ceil(radius))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			away := math.Hypot((float64(x)-cx)/rx, float64(y-b.Y)/ry)
			if away >= 1 {
				continue
			}
			share := (1 - away) * strength * float64(alpha) / 255
			if y < b.Y+corner && (x < b.X+corner || x >= b.right()-corner) {
				share *= cover(b, radius, x, y)
			}
			c.scatter(y*c.W+x, x, y, col, share)
		}
	}
}

func (c *canvas) scatter(i, x, y int, col colour, share float64) {
	_, r, g, b := col.channels()
	old := c.Pix[i]
	noise := float64(uint32(x*1973+y*9277+x*y*26699)>>3&0xFF)/255 - 0.5
	one := func(shift, to uint32) uint32 {
		from := float64(old >> shift & 0xFF)
		return uint32(min(max(math.Round(from+(float64(to)-from)*share+noise), 0), 255)) << shift
	}
	c.Pix[i] = 0xFF000000 | one(16, r) | one(8, g) | one(0, b)
}

func (c *canvas) stamp(m *mask, x, y int, col colour, limit box) {
	x0, y0, x1, y1 := c.clip(limit)
	for row := max(0, y0-y); row < m.H && y+row < y1; row++ {
		for i := max(0, x0-x); i < m.W && x+i < x1; i++ {
			if v := m.Pix[row*m.W+i]; v != 0 {
				c.blend((y+row)*c.W+x+i, col, float64(v)/255)
			}
		}
	}
}
