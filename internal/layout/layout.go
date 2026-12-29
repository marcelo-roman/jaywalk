package layout

import (
	"fmt"
	"sort"

	"github.com/marcelo-roman/pointerdeck/internal/geom"
)

type Layout struct {
	links map[string]map[geom.Side]string
}

func New() *Layout { return &Layout{links: map[string]map[geom.Side]string{}} }

func (l *Layout) Declare(name string) {
	if _, ok := l.links[name]; !ok {
		l.links[name] = map[geom.Side]string{}
	}
}

func (l *Layout) Link(from string, side geom.Side, to string) {
	l.Declare(from)
	l.Declare(to)
	l.links[from][side] = to
}

func (l *Layout) Neighbor(from string, side geom.Side) (string, bool) {
	to, ok := l.links[from][side]
	return to, ok
}

func (l *Layout) Has(name string) bool {
	_, ok := l.links[name]
	return ok
}

func (l *Layout) Names() []string {
	out := make([]string, 0, len(l.links))
	for n := range l.links {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func (l *Layout) Links(from string) map[geom.Side]string {
	out := map[geom.Side]string{}
	for s, to := range l.links[from] {
		out[s] = to
	}
	return out
}

func (l *Layout) Config() map[string]map[string]string {
	out := map[string]map[string]string{}
	for from, sides := range l.links {
		named := map[string]string{}
		for side, to := range sides {
			named[side.String()] = to
		}
		out[from] = named
	}
	return out
}

func (l *Layout) Free(name string) (geom.Side, bool) {
	for _, s := range []geom.Side{geom.Right, geom.Left, geom.Up, geom.Down} {
		if _, taken := l.links[name][s]; !taken {
			return s, true
		}
	}
	return geom.NoSide, false
}

func (l *Layout) Remove(name string) {
	delete(l.links, name)
	for _, sides := range l.links {
		for side, to := range sides {
			if to == name {
				delete(sides, side)
			}
		}
	}
}

func (l *Layout) Mirror() {
	for from, sides := range l.links {
		for side, to := range sides {
			back := side.Opposite()
			l.Declare(to)
			if _, ok := l.links[to][back]; !ok {
				l.links[to][back] = from
			}
		}
	}
}

func (l *Layout) Validate(server string) error {
	if !l.Has(server) {
		return fmt.Errorf("layout: server screen %q is not in the layout", server)
	}
	for from, sides := range l.links {
		for side, to := range sides {
			if !l.Has(to) {
				return fmt.Errorf("layout: %s %s points at unknown screen %q", from, side, to)
			}
			if to == from {
				return fmt.Errorf("layout: %s %s points at itself", from, side)
			}
		}
	}
	seen := map[string]bool{server: true}
	queue := []string{server}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, to := range l.links[cur] {
			if !seen[to] {
				seen[to] = true
				queue = append(queue, to)
			}
		}
	}
	for _, n := range l.Names() {
		if !seen[n] {
			return fmt.Errorf("layout: no path from %s to %s, the pointer could never reach it", server, n)
		}
	}
	return nil
}
