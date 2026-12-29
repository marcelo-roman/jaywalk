package server

import (
	"fmt"

	"github.com/marcelo-roman/pointerdeck/internal/platform"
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
	if ses, ok := s.clients[s.active]; ok {
		return len(ses.out)
	}
	return 0
}

func (s *Server) Status() string {
	n := s.connected.Load()
	switch n {
	case 0:
		return "waiting for screens on the network"
	case 1:
		return "1 screen connected"
	}
	return fmt.Sprintf("%d screens connected", n)
}
