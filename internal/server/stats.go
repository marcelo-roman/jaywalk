package server

import (
	"github.com/marcelo-roman/jaywalk/internal/platform"
)

func (s *Server) measure() {
	if s.atHome() {
		s.seenBefore, s.sentBefore = 0, 0
		return
	}
	counter, ok := s.cap.(platform.Counted)
	if !ok {
		return
	}
	seen, dropped := counter.Seen(), counter.Dropped()
	sent := s.sent.Load()
	if s.seenBefore > 0 {
		seconds := pingEvery.Seconds()
		s.log.Debug("server pace",
			"hook/s", float64(seen-s.seenBefore)/seconds,
			"sent/s", float64(sent-s.sentBefore)/seconds,
			"dropped", dropped,
			"queued", s.queueActive())
	}
	s.seenBefore, s.sentBefore = seen, sent
}

func (s *Server) queueActive() int {
	if ses := s.sessionOf(s.active); ses != nil {
		return len(ses.out)
	}
	return 0
}

func (s *Server) Machines() int { return int(s.connected.Load()) }

func (s *Server) Active() string {
	name, _ := s.where.Load().(string)
	return name
}
