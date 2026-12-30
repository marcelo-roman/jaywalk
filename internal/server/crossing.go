package server

import (
	"time"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/platform"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

func (s *Server) justEntered(side geom.Side) bool {
	return side == s.enteredBy && time.Since(s.enteredAt) < grace
}

func (s *Server) dwelled(side geom.Side) bool {
	if s.opts.Rules.EdgeDelay <= 0 {
		return true
	}
	now := time.Now()
	if s.edgeSide != side || now.Sub(s.edgePushed) > grace {
		s.edgeSide, s.edgeSince = side, now
	}
	s.edgePushed = now
	return now.Sub(s.edgeSince) >= s.opts.Rules.EdgeDelay
}

func (s *Server) tapped(side geom.Side) bool {
	if !s.opts.Rules.DoubleTap {
		return true
	}
	if now := time.Now(); s.tapSide != side || s.tapLeft {
		s.tapOpen = s.tapSide == side && now.Sub(s.tapAt) < tapWithin
		s.tapSide, s.tapAt, s.tapLeft = side, now, false
	}
	return s.tapOpen
}

func (s *Server) letGo(b geom.Rect, p geom.Point) {
	if !onEdge(b, p, s.tapSide) {
		s.tapLeft = true
	}
	if !onEdge(b, p, s.edgeSide) {
		s.edgeSide = geom.NoSide
	}
}

func onEdge(b geom.Rect, p geom.Point, side geom.Side) bool {
	switch side {
	case geom.Left:
		return p.X <= b.X
	case geom.Right:
		return p.X >= b.Right()-1
	case geom.Up:
		return p.Y <= b.Y
	case geom.Down:
		return p.Y >= b.Bottom()-1
	}
	return false
}

func (s *Server) mayCross() bool {
	if s.locked || s.paused.Load() {
		return false
	}
	if s.opts.Rules.WithCtrl && s.mods(nil)&hid.ModCtrl == 0 {
		return false
	}
	return s.opts.Rules.SwitchWhileHeld || len(s.held) == 0
}

func (s *Server) reachable(name string) bool {
	if name == s.opts.Name {
		return true
	}
	if s.layout.Apart(name) {
		return false
	}
	ses := s.sessionOf(name)
	return ses != nil && !ses.paused
}

func (s *Server) beyond(side geom.Side, p geom.Point) (string, geom.Point, bool) {
	here, ok := s.layout.Place(s.active)
	if !ok {
		return "", geom.Point{}, false
	}
	name, at, ok := s.layout.Next(s.active, side, geom.Project(p, s.activeBounds(), here), s.reachable)
	if !ok {
		return "", geom.Point{}, false
	}
	there, _ := s.layout.Place(name)
	to := s.boundsOf(name)
	return name, geom.Inside(to, geom.Project(at, there, to), side), true
}

const cornerShare = 20

func (s *Server) inCorner(b geom.Rect, p geom.Point, side geom.Side) bool {
	if !s.opts.Rules.GuardCorners {
		return false
	}
	along, low, size := p.Y, b.Y, b.H
	if side == geom.Up || side == geom.Down {
		along, low, size = p.X, b.X, b.W
	}
	guard := size / cornerShare
	return along < low+guard || along >= low+size-guard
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
	case dx < 0 && onEdge(b, p, geom.Left):
		return geom.Left
	case dx > 0 && onEdge(b, p, geom.Right):
		return geom.Right
	case dy < 0 && onEdge(b, p, geom.Up):
		return geom.Up
	case dy > 0 && onEdge(b, p, geom.Down):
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
	s.edgeSide, s.tapSide, s.spare = geom.NoSide, geom.NoSide, [4]float64{}
	defer s.arrived(name)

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
	enter := wire.Enter{
		X: at.X, Y: at.Y,
		AreaX: area.X, AreaY: area.Y, AreaW: area.W, AreaH: area.H,
	}
	if l, ok := s.cap.(platform.Locker); ok {
		enter.Locks, enter.HasLocks = uint8(l.Locks()), true
	}
	ses.send(enter)
	s.replayHeld(ses)
	s.log.Info("pointer crossed", "from", from, "to", name, "at", at)
}

func (s *Server) arrived(name string) {
	if s.active != name {
		return
	}
	s.tellArrangement()
	if s.opts.Hub != nil {
		s.opts.Hub.Entered(s.machineOf(name))
	}
}

func (s *Server) replayHeld(ses *session) {
	for u := range s.keys {
		if k := s.treated(wire.Key{Usage: u, Down: true, Mods: s.mods(nil)}).(wire.Key); hid.IsModifier(k.Usage) {
			ses.send(k)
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
	s.crossTo(s.opts.Name, s.cap.Bounds().Center(), geom.NoSide)
}

func (s *Server) toActive(m wire.Message) {
	if ses := s.sessionOf(s.active); ses != nil {
		s.sent.Add(1)
		ses.send(s.treated(m))
	}
}

func (s *Server) atHome() bool { return s.active == s.opts.Name }

func (s *Server) activeBounds() geom.Rect { return s.boundsOf(s.active) }
