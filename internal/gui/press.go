package gui

import "time"

const (
	strayFor    = 500 * time.Millisecond
	strayWithin = 6
)

type press struct {
	id   string
	x, y int
	at   time.Time
}

func (p press) strays(last press, within int) bool {
	dx, dy := p.x-last.x, p.y-last.y
	return last.id != "" && p.id != last.id && p.at.Sub(last.at) < strayFor && max(dx, -dx, dy, -dy) <= within
}
