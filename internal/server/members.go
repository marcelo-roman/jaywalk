package server

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/layout"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

func (s *Server) join(ses *session) {
	if old, ok := s.clients[ses.name]; ok && old != ses {
		s.log.Info("replacing an earlier connection", "screen", ses.name)
		if t, exists := s.screens[s.active]; exists && t.machine == ses.name {
			s.goHome()
		}
		old.close()
	}
	s.clients[ses.name] = ses

	for name, area := range screensOf(ses) {
		s.screens[name] = screen{machine: ses.name, area: area}
	}
	s.placeEverybody()
	s.notePresent()
	s.log.Info("client joined", "screen", ses.name,
		"desktop", fmt.Sprintf("%dx%d", ses.bounds.W, ses.bounds.H),
		"monitors", len(ses.monitors),
		"from", ses.conn.RemoteAddr().String())
	s.countArrangement()

	go func() {
		<-ses.done
		select {
		case s.parts <- ses:
		case <-s.over:
		}
	}()
}

func (s *Server) placeEverybody() {
	changed := false
	for _, name := range s.connectedScreens() {
		if s.layout.Has(name) {
			continue
		}
		beside, side, ok := s.freePlace()
		if !ok {
			s.log.Warn("no place left for a new screen", "screen", name)
			continue
		}
		s.layout.Link(beside, side, name)
		s.layout.Mirror()
		s.log.Info("new screen took a place", "screen", name, "side", side)
		changed = true
	}
	if changed && s.opts.OnLayout != nil {
		go s.opts.OnLayout(s.layout.Config())
	}
}

func (s *Server) connectedScreens() []string {
	names := make([]string, 0, len(s.screens))
	for n := range s.screens {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func (s *Server) Arrange(l *layout.Layout) {
	select {
	case s.arranged <- l:
	case <-s.over:
	}
}

func (s *Server) arrange(l *layout.Layout) {
	s.layout = l
	s.edgeSide = geom.NoSide
	s.placeEverybody()
	s.countArrangement()
	s.log.Info("the screens were rearranged", "screens", l.Names())
}

func (s *Server) freePlace() (string, geom.Side, bool) {
	for _, name := range append([]string{s.opts.Name}, s.layout.Names()...) {
		if side, ok := s.layout.Free(name); ok {
			return name, side, true
		}
	}
	return "", geom.NoSide, false
}

func (s *Server) part(ses *session) {
	if s.clients[ses.name] != ses {
		return
	}
	delete(s.clients, ses.name)
	s.log.Info("client left", "screen", ses.name, "dropped", ses.dropped.Load())

	leftActive := false
	for name, t := range s.screens {
		if t.machine != ses.name {
			continue
		}
		if s.active == name {
			leftActive = true
		}
		delete(s.screens, name)
	}
	s.notePresent()
	if leftActive {
		s.goHome()
	}
}

func (s *Server) sweep() {
	for _, ses := range s.clients {
		if ses.stale() {
			s.log.Warn("client stopped answering", "screen", ses.name)
			ses.close()
			continue
		}
		ses.send(wire.Ping{Stamp: uint64(time.Now().UnixNano())})
	}
}

func (s *Server) sessionOf(name string) *session {
	t, ok := s.screens[name]
	if !ok {
		return nil
	}
	return s.clients[t.machine]
}

func (s *Server) Connected() []string {
	if v, ok := s.present.Load().([]string); ok {
		return v
	}
	return nil
}

func (s *Server) notePresent() {
	names := append(s.connectedScreens(), s.opts.Name)
	sort.Strings(names)
	s.present.Store(names)
	s.connected.Store(int32(len(s.clients)))
}

func screensOf(ses *session) map[string]geom.Rect {
	out := map[string]geom.Rect{}
	if len(ses.monitors) <= 1 {
		out[ses.name] = ses.bounds
		return out
	}
	for i, m := range ses.monitors {
		out[fmt.Sprintf("%s-%d", ses.name, i+1)] = m
	}
	return out
}

type screen struct {
	machine string
	area    geom.Rect
}

func (s *Server) countArrangement() {
	text := arrangementText(s.layout.Config())
	for _, ses := range s.clients {
		ses.send(wire.Layout{Text: text})
	}
}

func arrangementText(screens map[string]map[string]string) string {
	names := make([]string, 0, len(screens))
	for n := range screens {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	for _, from := range names {
		sides := screens[from]
		keys := make([]string, 0, len(sides))
		for k := range sides {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		if len(keys) == 0 {
			fmt.Fprintf(&b, "%s>>\n", from)
			continue
		}
		for _, side := range keys {
			fmt.Fprintf(&b, "%s>%s>%s\n", from, side, sides[side])
		}
	}
	return b.String()
}

func (s *Server) resize(c boundsChange) {
	if s.clients[c.ses.name] != c.ses {
		return
	}
	c.ses.bounds = c.bounds
	c.ses.monitors = c.monitors
	s.log.Info("a client desktop changed", "screen", c.ses.name,
		"desktop", fmt.Sprintf("%dx%d", c.bounds.W, c.bounds.H),
		"monitors", len(c.monitors))
	for name, area := range screensOf(c.ses) {
		s.screens[name] = screen{machine: c.ses.name, area: area}
	}
	if t, ok := s.screens[s.active]; ok && t.machine == c.ses.name {
		s.pos = t.area.Clamp(s.pos)
	}
}
