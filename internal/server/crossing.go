package server

import (
	"time"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

func (s *Server) justEntered(side geom.Side) bool {
	return side == s.enteredBy && time.Since(s.enteredAt) < grace
}

func (s *Server) dwelled(side geom.Side) bool {
	if s.opts.EdgeDelay <= 0 {
		return true
	}
	if s.edgeSide != side {
		s.edgeSide, s.edgeSince = side, time.Now()
		return false
	}
	return time.Since(s.edgeSince) >= s.opts.EdgeDelay
}

func (s *Server) mayCross() bool {
	if s.locked {
		return false
	}
	return s.opts.SwitchWhileHeld || len(s.held) == 0
}

func (s *Server) reachable(name string) bool {
	if name == s.opts.Name {
		return true
	}
	return s.sessionOf(name) != nil
}

func (s *Server) nearest(from string, side geom.Side) (string, bool) {
	passed := map[string]bool{from: true}
	for {
		next, ok := s.layout.Neighbor(from, side)
		if !ok || passed[next] {
			return "", false
		}
		if s.reachable(next) {
			return next, true
		}
		passed[next] = true
		from = next
	}
}

func (s *Server) boundsOf(name string) geom.Rect {
	if name == s.opts.Name {
		return s.cap.Bounds()
	}
	if t, ok := s.screens[name]; ok {
		return t.area
	}
	return s.cap.Bounds()
}

func touchedEdge(b geom.Rect, p geom.Point, dx, dy int32) geom.Side {
	switch {
	case p.X <= b.X && dx < 0:
		return geom.Left
	case p.X >= b.Right()-1 && dx > 0:
		return geom.Right
	case p.Y <= b.Y && dy < 0:
		return geom.Up
	case p.Y >= b.Bottom()-1 && dy > 0:
		return geom.Down
	}
	return geom.NoSide
}

func (s *Server) crossTo(name string, at geom.Point, inputFrom geom.Side) {
	if name == s.active {
		return
	}
	s.enteredBy, s.enteredAt = inputFrom, time.Now()
	from := s.active
	if prev := s.sessionOf(from); prev != nil {

		prev.send(wire.Leave{})
	}
	s.edgeSide = geom.NoSide

	if name == s.opts.Name {
		s.active = name
		s.where.Store(name)
		s.cap.Grab(false)
		s.cap.Warp(at)
		s.pos = at
		s.log.Info("pointer came home", "from", from, "at", at)
		return
	}

	ses := s.sessionOf(name)
	if ses == nil {
		return
	}
	if from == s.opts.Name {
		s.cap.Grab(true)
	}
	s.active = name
	s.where.Store(name)
	s.pos = at
	area := s.boundsOf(name)
	ses.send(wire.Enter{
		X: at.X, Y: at.Y,
		AreaX: area.X, AreaY: area.Y, AreaW: area.W, AreaH: area.H,
	})
	s.replayHeld(ses)
	s.log.Info("pointer crossed", "from", from, "to", name, "at", at)
}

func (s *Server) replayHeld(ses *session) {
	mods := s.mods()
	for u := range s.keys {
		if hid.IsModifier(u) {
			ses.send(wire.Key{Usage: u, Down: true, Mods: mods})
		}
	}
	for b := range s.held {
		ses.send(wire.Button{Button: b, Down: true})
	}
}

func (s *Server) goHome() {
	if s.atHome() {
		return
	}
	b := s.cap.Bounds()
	at := geom.Entry(s.activeBounds(), s.pos, geom.NoSide, b)
	s.crossTo(s.opts.Name, at, geom.NoSide)
}

func (s *Server) toActive(m wire.Message) {
	if ses := s.sessionOf(s.active); ses != nil {
		s.sent.Add(1)
		ses.send(m)
	}
}

func (s *Server) atHome() bool { return s.active == s.opts.Name }

func (s *Server) activeBounds() geom.Rect { return s.boundsOf(s.active) }
