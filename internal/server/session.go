package server

import (
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

const (
	sendQueue    = 512
	pingEvery    = 2 * time.Second
	pingTimeout  = 8 * time.Second
	helloTimeout = 5 * time.Second
)

type session struct {
	conn     *wire.Conn
	name     string
	bounds   geom.Rect
	monitors []geom.Rect
	log      *slog.Logger

	out  chan wire.Message
	done chan struct{}
	once sync.Once

	lastPong atomic.Int64
	dropped  atomic.Uint64
}

func newSession(conn *wire.Conn, hello wire.Hello, log *slog.Logger) *session {
	s := &session{
		conn:     conn,
		name:     hello.Name,
		bounds:   geom.Rect{X: hello.X, Y: hello.Y, W: hello.W, H: hello.H},
		monitors: monitorsOf(hello),
		log:      log.With("screen", hello.Name),
		out:      make(chan wire.Message, sendQueue),
		done:     make(chan struct{}),
	}
	s.lastPong.Store(time.Now().UnixNano())
	return s
}

func monitorsOf(h wire.Hello) []geom.Rect {
	out := make([]geom.Rect, 0, len(h.Monitors))
	for _, m := range h.Monitors {
		if m[2] > 0 && m[3] > 0 {
			out = append(out, geom.Rect{X: m[0], Y: m[1], W: m[2], H: m[3]})
		}
	}
	return out
}

func greet(conn *wire.Conn) (wire.Hello, error) {
	conn.SetReadDeadline(time.Now().Add(helloTimeout))
	m, err := conn.Read()
	if err != nil {
		return wire.Hello{}, err
	}
	conn.SetReadDeadline(time.Time{})
	h, ok := m.(wire.Hello)
	if !ok {
		return wire.Hello{}, fmt.Errorf("expected hello, got %s", m.Type())
	}
	if h.Name == "" {
		return wire.Hello{}, errors.New("client sent an empty screen name")
	}
	if h.W <= 0 || h.H <= 0 {
		return wire.Hello{}, fmt.Errorf("client %s reports an empty desktop", h.Name)
	}
	return h, nil
}

func (s *session) send(m wire.Message) {
	select {
	case s.out <- m:
	case <-s.done:
	default:
		s.dropped.Add(1)
	}
}

func (s *session) writeLoop() {
	defer s.close()
	var carry wire.Message
	for {
		var m wire.Message
		if carry != nil {
			m, carry = carry, nil
		} else {
			select {
			case <-s.done:
				return
			case m = <-s.out:
			}
		}
		m, carry = s.freshest(m)
		if err := s.conn.Write(m); err != nil {
			s.log.Info("client write failed", "err", err)
			return
		}
	}
}

func (s *session) freshest(m wire.Message) (send, carry wire.Message) {
	for {
		if !isMove(m) {
			return m, nil
		}
		select {
		case next := <-s.out:
			joined, ok := join(m, next)
			if !ok {
				return m, next
			}
			m = joined
		default:
			return m, nil
		}
	}
}

func isMove(m wire.Message) bool {
	switch m.(type) {
	case wire.Mouse, wire.MouseRel:
		return true
	}
	return false
}

func join(m, next wire.Message) (wire.Message, bool) {
	switch v := next.(type) {
	case wire.Mouse:
		_, ok := m.(wire.Mouse)
		return v, ok
	case wire.MouseRel:
		before, ok := m.(wire.MouseRel)
		return wire.MouseRel{DX: before.DX + v.DX, DY: before.DY + v.DY}, ok
	}
	return nil, false
}

func (s *session) readLoop(bounds chan<- boundsChange, positions chan<- positionOf) {
	defer s.close()
	for {
		s.conn.SetReadDeadline(time.Now().Add(pingTimeout))
		m, err := s.conn.Read()
		if err != nil {
			s.log.Info("client gone", "err", err)
			return
		}
		switch v := m.(type) {
		case wire.Pos:
			select {
			case positions <- positionOf{s, geom.Point{X: v.X, Y: v.Y}}:
			case <-s.done:
				return
			default:
			}
		case wire.Pong:
			s.lastPong.Store(time.Now().UnixNano())
		case wire.Hello:
			select {
			case bounds <- boundsChange{s, geom.Rect{X: v.X, Y: v.Y, W: v.W, H: v.H}, monitorsOf(v)}:
			case <-s.done:
				return
			}
		case wire.Bye:
			s.log.Info("client said goodbye")
			return
		}
	}
}

type boundsChange struct {
	ses      *session
	bounds   geom.Rect
	monitors []geom.Rect
}

type positionOf struct {
	ses *session
	at  geom.Point
}

func (s *session) stale() bool {
	return time.Since(time.Unix(0, s.lastPong.Load())) > pingTimeout
}

func (s *session) close() {
	s.once.Do(func() {
		close(s.done)
		s.conn.Close()
	})
}
