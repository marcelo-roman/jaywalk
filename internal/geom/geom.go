// Package geom holds the desktop geometry shared by every other package.
package geom

import "strings"

// Point is a pixel position in a desktop's own coordinate space.
type Point struct{ X, Y int32 }

// Rect is a desktop, or the bounding box of several monitors.
type Rect struct{ X, Y, W, H int32 }

func (r Rect) Right() int32  { return r.X + r.W }
func (r Rect) Bottom() int32 { return r.Y + r.H }

func (r Rect) Empty() bool { return r.W <= 0 || r.H <= 0 }

func (r Rect) Contains(p Point) bool {
	return p.X >= r.X && p.X < r.Right() && p.Y >= r.Y && p.Y < r.Bottom()
}

// Clamp pulls a point inside the rect.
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

func (r Rect) Center() Point { return Point{r.X + r.W/2, r.Y + r.H/2} }

// Side names an edge of a desktop.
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

// ParseSide accepts the names used in the config file.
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

// Sides lists the edges in a stable order.
var Sides = []Side{Left, Right, Up, Down}

// Exit reports through which edge p left r, and how far past it went.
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

// Entry maps the point where the pointer left `from` through `side` onto the
// matching spot on `to`, keeping its relative position along the shared edge.
func Entry(from Rect, p Point, side Side, to Rect) Point {
	// Entrar colado na borda deixa o ponteiro preso na fronteira: dois pixels
	// de tremida no sentido contrario e ele volta. Entra-se um pouco para
	// dentro, proporcional ao tamanho da tela.
	inset := min(to.W, to.H) / 100
	if inset < 8 {
		inset = 8
	}
	var out Point
	switch side {
	case Left:
		out = Point{to.Right() - inset - 1, project(p.Y, from.Y, from.H, to.Y, to.H)}
	case Right:
		out = Point{to.X + inset, project(p.Y, from.Y, from.H, to.Y, to.H)}
	case Up:
		out = Point{project(p.X, from.X, from.W, to.X, to.W), to.Bottom() - inset - 1}
	case Down:
		out = Point{project(p.X, from.X, from.W, to.X, to.W), to.Y + inset}
	default:
		out = to.Center()
	}
	return to.Clamp(out)
}

func project(v, fromOrigin, fromSize, toOrigin, toSize int32) int32 {
	if fromSize <= 1 {
		return toOrigin + toSize/2
	}
	rel := int64(v - fromOrigin)
	return toOrigin + int32(rel*int64(toSize-1)/int64(fromSize-1))
}
