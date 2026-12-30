package server

import (
	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/platform"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

func (s *Server) handle(e platform.Event) {
	switch e.Kind {
	case platform.KeyStroke:
		s.onKey(e)
	case platform.MouseButton:
		if e.Down {
			s.held[e.Button] = true
		} else {
			delete(s.held, e.Button)
		}
		if !s.atHome() {
			s.toActive(wire.Button{Button: e.Button, Down: e.Down})
		}
	case platform.MouseWheel:
		if !s.atHome() {
			s.toActive(wire.Wheel{DX: e.WheelX, DY: e.WheelY})
		}
	case platform.MouseMove:
		s.onMove(e)
	}
}

func (s *Server) onKey(e platform.Event) {
	repeated := s.keys[e.Usage]
	if e.Down {
		s.keys[e.Usage] = true
	} else {
		delete(s.keys, e.Usage)
	}
	if e.Down && s.hotkey(s.opts.Rules.HomeHotkey) {
		if !s.atHome() {
			s.log.Info("hotkey: pointer called home")
			s.goHome()
		}
		return
	}
	if e.Down && s.hotkey(s.opts.Rules.PauseHotkey) {
		s.pause(!s.paused.Load())
		return
	}
	if e.Down && s.hotkey(s.opts.Rules.LockHotkey) {
		s.locked = !s.locked
		s.log.Info("hotkey: lock toggled", "locked", s.locked, "screen", s.active)
		return
	}
	if e.Down && s.jumped() {
		return
	}
	if !s.atHome() {
		k := wire.Key{Usage: e.Usage, Down: e.Down, Mods: s.mods(nil), Text: e.Text, Dead: e.Dead}
		s.toActive(k)
		if e.Down && !repeated {
			s.followLock(s.treated(k).(wire.Key).Usage)
		}
	}
}

func (s *Server) followLock(u hid.Usage) {
	lock := platform.LockOf(u)
	if l, ok := s.cap.(platform.Locker); ok && lock != 0 {
		l.SetLocks(l.Locks() ^ lock)
	}
}

func (s *Server) onMove(e platform.Event) {
	if s.atHome() {
		if !e.Away {
			s.moveAtHome(e)
		}
		return
	}

	s.lastDX, s.lastDY = e.DX, e.DY
	s.toActive(wire.MouseRel{DX: e.DX, DY: e.DY})
}

func (s *Server) hotkey(h config.Hotkey) bool {
	if len(h) == 0 {
		return false
	}
	held := map[hid.Usage]bool{}
	for u := range s.keys {
		held[normalizeSide(u)] = true
	}
	if len(held) != len(h) {
		return false
	}
	for _, u := range h {
		if !held[normalizeSide(u)] {
			return false
		}
	}
	return true
}

func (s *Server) mods(swaps map[hid.Usage]hid.Usage) hid.Modifier {
	var m hid.Modifier
	for u := range s.keys {
		if to, ok := swaps[u]; ok {
			u = to
		}
		m |= hid.ModifierOf(u)
	}
	return m
}

func normalizeSide(u hid.Usage) hid.Usage {
	if u >= hid.RightCtrl && u <= hid.RightMeta {
		return u - 4
	}
	return u
}

func (s *Server) wherePointerIs(p positionOf) {
	if s.atHome() || s.sessionOf(s.active) != p.ses {
		return
	}
	s.pos = p.at
	b := s.activeBounds()
	side := touchedEdge(b, p.at, s.lastDX, s.lastDY)
	if side == geom.NoSide || !s.mayCross() || s.justEntered(side) || s.inCorner(b, p.at, side) {
		return
	}
	if next, at, ok := s.beyond(side, p.at); ok {
		s.crossTo(next, at, side.Opposite())
	}
}

func (s *Server) moveAtHome(e platform.Event) {
	b := s.cap.Bounds()
	p := e.Pos
	side := touchedEdge(b, p, e.DX, e.DY)
	if side == geom.NoSide {
		s.letGo(b, p)
		return
	}
	if !s.mayCross() || s.inCorner(b, p, side) {
		s.offer(side, p)
		s.edgeSide = geom.NoSide
		return
	}
	next, at, ok := s.beyond(side, p)
	if !ok {
		s.edgeSide = geom.NoSide
		return
	}
	if !s.tapped(side) || !s.dwelled(side) {
		return
	}
	s.crossTo(next, at, side.Opposite())
}
