package server

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/layout"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

type Member struct {
	Machine  string
	Screens  []string
	Address  string
	Version  string
	Keyboard string
	Paused   bool
	Delay    time.Duration

	ses *session
}

func (s *Server) join(ses *session) {
	if old, ok := s.clients[ses.name]; ok && old != ses {
		s.log.Info("replacing an earlier connection", "screen", ses.name)
		if t, exists := s.screens[s.active]; exists && t.machine == ses.name {
			s.goHome()
		}
		old.close()
	}
	s.clients[ses.name] = ses
	s.takeScreens(ses)
	s.log.Info("client joined", "screen", ses.name,
		"desktop", fmt.Sprintf("%dx%d", ses.bounds.W, ses.bounds.H),
		"monitors", len(ses.monitors),
		"from", ses.conn.RemoteAddr().String())

	go func() {
		<-ses.done
		select {
		case s.parts <- ses:
		case <-s.over:
		}
	}()
}

func (s *Server) attach(share wire.Share, conn *wire.Conn) {
	ses := s.clients[share.Name]
	if ses == nil || ses.ticket != share.Ticket || s.opts.Hub == nil {
		conn.Close()
		return
	}
	go s.opts.Hub.Join(ses.name, conn)
	go func() {
		<-ses.done
		conn.Close()
	}()
}

func (s *Server) takeScreens(ses *session) {
	mine := screensOf(ses)
	for name, t := range s.screens {
		if _, kept := mine[name]; !kept && t.machine == ses.name {
			if s.active == name {
				s.goHome()
			}
			delete(s.screens, name)
		}
	}
	for name, m := range mine {
		s.screens[name] = screen{machine: ses.name, area: m}
	}
	s.settle()
	s.notePresent()
}

func (s *Server) settle() {
	changed := s.placeEverybody()
	if s.measureDesk() || changed {
		s.keepDesk()
	}
	s.edgeSide = geom.NoSide
	if s.layout.Apart(s.active) {
		s.goHome()
	}
	s.tellArrangement()
}

func (s *Server) keepDesk() {
	if s.opts.OnLayout != nil {
		go s.opts.OnLayout(s.layout.Clone())
	}
}

func (s *Server) placeEverybody() bool {
	fresh := map[string]map[string]geom.Rect{}
	for name, t := range s.screens {
		if s.layout.Has(name) {
			continue
		}
		if fresh[t.machine] == nil {
			fresh[t.machine] = map[string]geom.Rect{}
		}
		fresh[t.machine][name] = t.area
	}
	machines := make([]string, 0, len(fresh))
	for machine := range fresh {
		machines = append(machines, machine)
	}
	sort.Strings(machines)
	for _, machine := range machines {
		beside := s.opts.Name
		if s.layout.Has(machine) {
			beside = machine
		}
		s.layout.Add(beside, fresh[machine])
		s.log.Info("new screen took a place", "machine", machine, "screens", len(fresh[machine]))
	}
	return len(machines) > 0
}

func (s *Server) measureDesk() bool {
	home := s.cap.Bounds()
	sizes := map[string]layout.Size{s.opts.Name: {W: home.W, H: home.H}}
	for name, t := range s.screens {
		sizes[name] = layout.Size{W: t.area.W, H: t.area.H}
	}
	return s.layout.Resize(s.opts.Name, sizes)
}

func (s *Server) followDesktop() {
	if s.measureDesk() || s.arrangement() != s.Arrangement() {
		s.log.Info("the desktop of this machine changed", "desktop", fmt.Sprintf("%dx%d", s.cap.Bounds().W, s.cap.Bounds().H))
		s.keepDesk()
		s.tellArrangement()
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

func (s *Server) order(do func()) {
	select {
	case s.orders <- do:
	case <-s.over:
	}
}

func (s *Server) Arrange(l *layout.Desk) {
	next := l.Clone()
	s.order(func() {
		s.layout = next
		if !next.Has(s.opts.Name) {
			next.Add("", map[string]geom.Rect{s.opts.Name: {}})
		}
		s.settle()
		s.log.Info("the screens were rearranged", "screens", next.Names())
	})
}

func (s *Server) Rule(r Rules) {
	s.order(func() {
		s.opts.Rules = r
		s.readKeyboard()
		if s.arrangement() != s.Arrangement() {
			s.tellArrangement()
		}
	})
}

func (s *Server) Pause(on bool) { s.order(func() { s.pause(on) }) }

func (s *Server) Paused() bool { return s.paused.Load() }

func (s *Server) pause(on bool) {
	if s.paused.Load() == on {
		return
	}
	if on {
		s.goHome()
	}
	s.paused.Store(on)
	s.log.Info("sharing paused", "paused", on)
	s.tellArrangement()
}

func (s *Server) Visit(name string) {
	s.order(func() { s.visit(name) })
}

func (s *Server) visit(name string) {
	if name == s.opts.Name {
		s.goHome()
		return
	}
	if t, ok := s.screens[name]; ok && s.reachable(name) && !s.paused.Load() {
		s.crossTo(name, t.area.Center(), geom.NoSide)
	}
}

func (s *Server) rest(ses *session, paused bool) {
	if s.clients[ses.name] != ses || ses.paused == paused {
		return
	}
	ses.paused = paused
	if t, ok := s.screens[s.active]; ok && paused && t.machine == ses.name {
		s.goHome()
	}
	s.log.Info("a client paused", "screen", ses.name, "paused", paused)
	s.notePresent()
	s.tellArrangement()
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
	s.tellArrangement()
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

func (s *Server) machineOf(name string) string {
	if t, ok := s.screens[name]; ok {
		return t.machine
	}
	return name
}

func (s *Server) Members() []Member {
	all := s.members.Load()
	if all == nil {
		return nil
	}
	out := make([]Member, len(*all))
	for i, m := range *all {
		m.Delay = time.Duration(m.ses.delay.Load())
		out[i] = m
	}
	return out
}

func (s *Server) notePresent() {
	out := make([]Member, 0, len(s.clients))
	for name, ses := range s.clients {
		m := Member{Machine: name, Version: ses.version, Keyboard: ses.keyboard, Paused: ses.paused, ses: ses}
		if ses.conn != nil {
			m.Address = ses.conn.RemoteAddr().String()
		}
		for _, screen := range s.connectedScreens() {
			if s.screens[screen].machine == name {
				m.Screens = append(m.Screens, screen)
			}
		}
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Machine < out[j].Machine })
	s.members.Store(&out)
	s.connected.Store(int32(len(s.clients)))
}

func screensOf(ses *session) map[string]geom.Rect {
	if len(ses.monitors) <= 1 {
		return map[string]geom.Rect{ses.name: ses.bounds}
	}
	out := map[string]geom.Rect{}
	for i, m := range ses.monitors {
		out[layout.PartOf(ses.name, i)] = m
	}
	return out
}

type screen struct {
	machine string
	area    geom.Rect
}

func (s *Server) tellArrangement() {
	text := s.arrangement()
	s.told.Store(text)
	for _, ses := range s.clients {
		ses.send(wire.Layout{Text: text})
	}
}

func (s *Server) Arrangement() string {
	text, _ := s.told.Load().(string)
	return text
}

func (s *Server) arrangement() string {
	var b strings.Builder
	for _, name := range s.layout.Names() {
		marks := ""
		if name == s.active {
			marks += "a"
		}
		if ses := s.sessionOf(name); ses != nil {
			marks += "o"
			if ses.paused {
				marks += "p"
			}
		}
		if name == s.opts.Name {
			marks += "os"
			if s.paused.Load() {
				marks += "p"
			}
		}
		if s.layout.Apart(name) {
			marks += "x"
		}
		if marks == "" {
			marks = "-"
		}
		r, _ := s.layout.Place(name)
		fmt.Fprintf(&b, "%s %d %d %d %d %s\n", marks, r.X, r.Y, r.W, r.H, name)
	}
	for _, machine := range slices.Sorted(maps.Keys(s.opts.Rules.Machines)) {
		if label := s.opts.Rules.Machines[machine].Label; label != "" {
			fmt.Fprintf(&b, "n %s\t%s\n", label, machine)
		}
	}
	if parts := s.monitors(); len(parts) > 1 {
		home := s.cap.Bounds()
		for _, m := range parts {
			fmt.Fprintf(&b, "m %d %d %d %d %s\n", m.X-home.X, m.Y-home.Y, m.W, m.H, s.opts.Name)
		}
	}
	return b.String()
}

func (s *Server) resize(c boundsChange) {
	if s.clients[c.ses.name] != c.ses {
		return
	}
	h := c.hello
	c.ses.bounds = geom.Rect{X: h.X, Y: h.Y, W: h.W, H: h.H}
	c.ses.monitors = monitorsOf(h)
	c.ses.keyboard = h.Keyboard
	s.log.Info("a client desktop changed", "screen", c.ses.name,
		"desktop", fmt.Sprintf("%dx%d", h.W, h.H),
		"monitors", len(c.ses.monitors))
	s.takeScreens(c.ses)
	if t, ok := s.screens[s.active]; ok && t.machine == c.ses.name {
		s.pos = t.area.Clamp(s.pos)
	}
}
