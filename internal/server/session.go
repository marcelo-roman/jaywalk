package server

import (
	"crypto/rand"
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
	mostArriving = 64
	acceptAgain  = 100 * time.Millisecond
)

type session struct {
	conn     *wire.Conn
	name     string
	bounds   geom.Rect
	monitors []geom.Rect
	keyboard string
	version  string
	ticket   string
	key      string
	paused   bool
	log      *slog.Logger

	out  chan wire.Message
	done chan struct{}
	once sync.Once

	lastPong atomic.Int64
	delay    atomic.Int64
	dropped  atomic.Uint64
}

func newSession(conn *wire.Conn, hello wire.Hello, log *slog.Logger) *session {
	s := &session{
		conn:     conn,
		name:     hello.Name,
		bounds:   geom.Rect{X: hello.X, Y: hello.Y, W: hello.W, H: hello.H},
		monitors: monitorsOf(hello),
		keyboard: hello.Keyboard,
		version:  hello.Version,
		ticket:   rand.Text(),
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

func (s *session) send(m wire.Message) {
	select {
	case s.out <- m:
	case <-s.done:
	default:
		s.dropped.Add(1)
		if !isMove(m) {
			s.log.Warn("the client is not keeping up, its connection starts over", "lost", m.Type().String())
			s.close()
		}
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
		if m == (wire.Removed{}) {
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

func (s *session) readLoop(srv *Server) {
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
			case srv.positions <- positionOf{s, geom.Point{X: v.X, Y: v.Y}}:
			case <-s.done:
				return
			default:
			}
		case wire.Pong:
			now := time.Now().UnixNano()
			s.lastPong.Store(now)
			s.delay.Store(max(now-int64(v.Stamp), 1))
		case wire.Hello:
			select {
			case srv.sized <- boundsChange{s, v}:
			case <-s.done:
				return
			}
		case wire.State:
			srv.order(func() { srv.rest(s, v.Paused) })
		case wire.Ask:
			if srv.opts.Asked != nil {
				srv.opts.Asked(s.name)
			}
		case wire.Ready:
			if srv.opts.Ready != nil {
				srv.opts.Ready(s.name, v)
			}
		case wire.Bye:
			s.log.Info("client said goodbye")
			return
		}
	}
}

type boundsChange struct {
	ses   *session
	hello wire.Hello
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
