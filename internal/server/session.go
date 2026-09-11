package server

import (
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"flit/internal/geom"
	"flit/internal/wire"
)

const (
	sendQueue    = 512
	pingEvery    = 2 * time.Second
	pingTimeout  = 8 * time.Second
	helloTimeout = 5 * time.Second
)

// session is one connected client screen.
type session struct {
	conn      *wire.Conn
	name      string
	bounds    geom.Rect
	monitores []geom.Rect
	log       *slog.Logger

	out  chan wire.Message
	done chan struct{}
	once sync.Once

	lastPong atomic.Int64
	dropped  atomic.Uint64
}

func newSession(conn *wire.Conn, hello wire.Hello, log *slog.Logger) *session {
	s := &session{
		conn:      conn,
		name:      hello.Name,
		bounds:    geom.Rect{X: hello.X, Y: hello.Y, W: hello.W, H: hello.H},
		monitores: monitoresDe(hello),
		log:       log.With("screen", hello.Name),
		out:       make(chan wire.Message, sendQueue),
		done:      make(chan struct{}),
	}
	s.lastPong.Store(time.Now().UnixNano())
	return s
}

func monitoresDe(h wire.Hello) []geom.Rect {
	out := make([]geom.Rect, 0, len(h.Monitores))
	for _, m := range h.Monitores {
		if m[2] > 0 && m[3] > 0 {
			out = append(out, geom.Rect{X: m[0], Y: m[1], W: m[2], H: m[3]})
		}
	}
	return out
}

// greet reads the client's hello, which must be the first thing it says.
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

// send queues a message. A client that cannot keep up loses events rather than
// stalling the pointer on every other screen.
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

// freshest drops pointer positions that are already out of date. Only the
// newest one matters: writing the older ones would make the pointer trail
// behind the hand whenever the link cannot keep up with the mouse. Anything
// that is not a position keeps its place in the queue.
func (s *session) freshest(m wire.Message) (send, carry wire.Message) {
	if _, ok := m.(wire.Mouse); !ok {
		return m, nil
	}
	for {
		select {
		case next := <-s.out:
			if _, ok := next.(wire.Mouse); ok {
				m = next
				continue
			}
			return m, next
		default:
			return m, nil
		}
	}
}

// readLoop consumes what the client says back: pongs, where its pointer ended
// up, and the occasional hello when its desktop changed size.
func (s *session) readLoop(bounds chan<- boundsChange, posicoes chan<- posicaoDe) {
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
			case posicoes <- posicaoDe{s, geom.Point{X: v.X, Y: v.Y}}:
			case <-s.done:
				return
			default:
			}
		case wire.Pong:
			s.lastPong.Store(time.Now().UnixNano())
		case wire.Hello:
			select {
			case bounds <- boundsChange{s, geom.Rect{X: v.X, Y: v.Y, W: v.W, H: v.H}, monitoresDe(v)}:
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
	ses       *session
	bounds    geom.Rect
	monitores []geom.Rect
}

// posicaoDe is where a client says its pointer is now.
type posicaoDe struct {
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
