package gui

import "strings"

type family uint8

const (
	textFamily family = iota
	displayFamily
	iconFamily
	codeFamily
)

type face struct {
	Family family
	Size   float64
	Bold   bool
}

type mask struct {
	W, H int
	Pix  []uint8
}

type letters interface {
	size(s string, f face) (w, h int)
	mask(s string, f face) *mask
}

type align uint8

const (
	left align = iota
	center
	right
)

func shorten(l letters, s string, f face, width int) string {
	if w, _ := l.size(s, f); w <= width {
		return s
	}
	runes := []rune(s)
	for n := len(runes) - 1; n > 0; n-- {
		short := strings.TrimRight(string(runes[:n]), " ") + "…"
		if w, _ := l.size(short, f); w <= width {
			return short
		}
	}
	return "…"
}

func lines(l letters, s string, f face, width int) []string {
	var out []string
	line := ""
	for _, word := range strings.Fields(s) {
		longer := word
		if line != "" {
			longer = line + " " + word
		}
		if w, _ := l.size(longer, f); w > width && line != "" {
			out = append(out, line)
			line = word
			continue
		}
		line = longer
	}
	return append(out, line)
}

func (c *canvas) write(l letters, s string, f face, b box, col colour, a align) {
	if s == "" || b.W <= 0 {
		return
	}
	s = shorten(l, s, f, b.W)
	m := l.mask(s, f)
	x := b.X
	switch a {
	case center:
		x += (b.W - m.W) / 2
	case right:
		x += b.W - m.W
	}
	c.stamp(m, x, b.Y+(b.H-m.H)/2, col, box{b.X - 2, b.Y - b.H, b.W + 4, 3 * b.H})
}
