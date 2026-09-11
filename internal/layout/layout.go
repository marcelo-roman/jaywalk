// Package layout is the map of which desktop sits next to which.
package layout

import (
	"fmt"
	"sort"

	"flit/internal/geom"
)

// Layout is a directed graph of screens: from a screen, through an edge, to
// the screen the pointer should land on.
type Layout struct {
	links map[string]map[geom.Side]string
}

func New() *Layout { return &Layout{links: map[string]map[geom.Side]string{}} }

// Declare registers a screen with no links yet.
func (l *Layout) Declare(name string) {
	if _, ok := l.links[name]; !ok {
		l.links[name] = map[geom.Side]string{}
	}
}

// Link says that leaving `from` through `side` arrives at `to`.
func (l *Layout) Link(from string, side geom.Side, to string) {
	l.Declare(from)
	l.Declare(to)
	l.links[from][side] = to
}

// Neighbor resolves one link.
func (l *Layout) Neighbor(from string, side geom.Side) (string, bool) {
	to, ok := l.links[from][side]
	return to, ok
}

// Has reports whether the screen was declared.
func (l *Layout) Has(name string) bool {
	_, ok := l.links[name]
	return ok
}

// Names lists every declared screen, sorted.
func (l *Layout) Names() []string {
	out := make([]string, 0, len(l.links))
	for n := range l.links {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Links reports the edges leaving a screen.
func (l *Layout) Links(from string) map[geom.Side]string {
	out := map[geom.Side]string{}
	for s, to := range l.links[from] {
		out[s] = to
	}
	return out
}

// Config renders the graph the way the configuration file holds it.
func (l *Layout) Config() map[string]map[string]string {
	out := map[string]map[string]string{}
	for from, sides := range l.links {
		lados := map[string]string{}
		for side, to := range sides {
			lados[side.String()] = to
		}
		out[from] = lados
	}
	return out
}

// Free reports the first side of a screen with nobody beside it, which is
// where a machine that just turned up can be put without asking anybody.
func (l *Layout) Free(name string) (geom.Side, bool) {
	for _, s := range []geom.Side{geom.Right, geom.Left, geom.Up, geom.Down} {
		if _, taken := l.links[name][s]; !taken {
			return s, true
		}
	}
	return geom.NoSide, false
}

// Remove takes a screen off the map, and with it every way in or out. A
// machine that is gone should not keep a place beside the keyboard.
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

// Mirror fills in the way back for every link that has none, so a config only
// has to state each neighbour once.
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

// Validate rejects a graph that points at screens nobody declared, or that
// leaves a screen unreachable from the server.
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
