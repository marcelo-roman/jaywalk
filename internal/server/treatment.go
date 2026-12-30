package server

import (
	"math"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/platform"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

type Jump struct {
	Machine string
	Keys    config.Hotkey
}

type Treatment struct {
	Label    string
	Pointer  float64
	Wheel    float64
	Physical bool
	Swaps    map[hid.Usage]hid.Usage
}

const (
	offerEvery     = 150 * time.Millisecond
	charactersNeed = hid.ModShift | hid.ModRightAlt
)

func (s *Server) readKeyboard() {
	if r, ok := s.cap.(platform.Reader); ok {
		r.ReadAs(s.opts.Rules.Layout)
	}
}

func (s *Server) treated(m wire.Message) wire.Message {
	t, ok := s.opts.Rules.Machines[s.machineOf(s.active)]
	if !ok {
		return m
	}
	switch v := m.(type) {
	case wire.MouseRel:
		return wire.MouseRel{DX: s.scaled(v.DX, t.Pointer, 0), DY: s.scaled(v.DY, t.Pointer, 1)}
	case wire.Wheel:
		return wire.Wheel{DX: s.scaled(v.DX, t.Wheel, 2), DY: s.scaled(v.DY, t.Wheel, 3)}
	case wire.Key:
		before := v.Mods
		v.Mods = s.mods(t.Swaps)
		to, swapped := t.Swaps[v.Usage]
		if swapped {
			v.Usage = to
		}
		if t.Physical || swapped || (v.Mods^before)&charactersNeed != 0 {
			v.Text, v.Dead = "", false
		}
		return v
	}
	return m
}

func (s *Server) scaled(by int32, speed float64, spare int) int32 {
	if speed == 0 || speed == 1 {
		return by
	}
	all := float64(by)*speed + s.spare[spare]
	whole := math.Trunc(all)
	s.spare[spare] = all - whole
	return int32(whole)
}

func (s *Server) jumped() bool {
	for _, j := range s.opts.Rules.Jumps {
		if s.hotkey(j.Keys) {
			s.log.Info("hotkey: straight to a machine", "machine", j.Machine)
			s.visit(j.Machine)
			return true
		}
	}
	return false
}

func (s *Server) offer(side geom.Side, p geom.Point) {
	if s.opts.Offered == nil || s.paused.Load() || len(s.held) != 1 || !s.held[platform.ButtonLeft] || time.Since(s.offeredAt) < offerEvery {
		return
	}
	if next, _, ok := s.beyond(side, p); ok {
		s.offeredAt = time.Now()
		s.opts.Offered(next, side, p)
	}
}

func (s *Server) Lead(machine string, plan []byte) {
	s.order(func() {
		if ses := s.clients[machine]; ses != nil {
			ses.send(wire.Lead{Plan: plan})
		}
	})
}

func (s *Server) Refuse(machine string) {
	s.order(func() {
		if ses := s.clients[machine]; ses != nil {
			ses.send(wire.Consent{})
		}
	})
}

func (s *Server) Move(to, address string) {
	s.order(func() {
		s.goHome()
		for name, ses := range s.clients {
			if name != to {
				ses.send(wire.Moved{Server: to, Address: address})
			}
		}
	})
}

func (s *Server) Lock(machine string) {
	s.order(func() {
		for name, ses := range s.clients {
			if machine == "" || machine == name {
				ses.send(wire.Lock{})
			}
		}
	})
}
