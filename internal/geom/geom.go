package geom

import "strings"

type Point struct{ X, Y int32 }

type Rect struct{ X, Y, W, H int32 }

func (r Rect) Right() int32  { return r.X + r.W }
func (r Rect) Bottom() int32 { return r.Y + r.H }

func (r Rect) Empty() bool { return r.W <= 0 || r.H <= 0 }

func (r Rect) Contains(p Point) bool {
	return p.X >= r.X && p.X < r.Right() && p.Y >= r.Y && p.Y < r.Bottom()
}

func (r Rect) Clamp(p Point) Point {
	if p.X < r.X {
		p.X = r.X
	}
	if p.X > r.Right()-1 {
		p.X = r.Right() - 1
	}
	if p.Y < r.Y {
		p.Y = r.Y
	}
	if p.Y > r.Bottom()-1 {
		p.Y = r.Bottom() - 1
	}
	return p
}

func (r Rect) Union(o Rect) Rect {
	if r.Empty() {
		return o
	}
	if o.Empty() {
		return r
	}
	x, y := min(r.X, o.X), min(r.Y, o.Y)
	return Rect{x, y, max(r.Right(), o.Right()) - x, max(r.Bottom(), o.Bottom()) - y}
}

func (r Rect) Center() Point { return Point{r.X + r.W/2, r.Y + r.H/2} }

type Side int

const (
	NoSide Side = iota
	Left
	Right
	Up
	Down
)

func (s Side) String() string {
	switch s {
	case Left:
		return "left"
	case Right:
		return "right"
	case Up:
		return "up"
	case Down:
		return "down"
	}
	return "none"
}

func (s Side) Opposite() Side {
	switch s {
	case Left:
		return Right
	case Right:
		return Left
	case Up:
		return Down
	case Down:
		return Up
	}
	return NoSide
}

func ParseSide(s string) (Side, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "left":
		return Left, true
	case "right":
		return Right, true
	case "up", "top", "above":
		return Up, true
	case "down", "bottom", "below":
		return Down, true
	}
	return NoSide, false
}

var Sides = []Side{Left, Right, Up, Down}

func Exit(r Rect, p Point) (Side, int32) {
	var side Side
	var over int32
	if d := r.X - p.X; d > 0 {
		side, over = Left, d
	} else if d := p.X - (r.Right() - 1); d > 0 {
		side, over = Right, d
	}
	if d := r.Y - p.Y; d > over {
		side, over = Up, d
	} else if d := p.Y - (r.Bottom() - 1); d > over {
		side, over = Down, d
	}
	return side, over
}

func Inside(r Rect, p Point, side Side) Point {
	inset := max(min(r.W, r.H)/100, 8)
	switch side {
	case Left:
		p.X = r.Right() - inset - 1
	case Right:
		p.X = r.X + inset
	case Up:
		p.Y = r.Bottom() - inset - 1
	case Down:
		p.Y = r.Y + inset
	}
	return r.Clamp(p)
}

func Project(p Point, from, to Rect) Point {
	return Point{project(p.X, from.X, from.W, to.X, to.W), project(p.Y, from.Y, from.H, to.Y, to.H)}
}

func project(v, fromOrigin, fromSize, toOrigin, toSize int32) int32 {
	if fromSize <= 1 {
		return toOrigin + toSize/2
	}
	rel := int64(v - fromOrigin)
	return toOrigin + int32(rel*int64(toSize-1)/int64(fromSize-1))
}
