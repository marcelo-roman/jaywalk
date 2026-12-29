package share

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"

	"github.com/marcelo-roman/jaywalk/internal/wire"
)

type Kind string

const (
	clipData  Kind = "clip"
	clipFiles Kind = "clip files"
	fetch     Kind = "fetch"
	paste     Kind = "paste"
	drop      Kind = "drop"
)

type Header struct {
	Kind  Kind     `json:"kind"`
	From  string   `json:"from,omitempty"`
	To    string   `json:"to,omitempty"`
	Names []string `json:"names,omitempty"`
	Count int      `json:"count,omitempty"`
	Size  int64    `json:"size,omitempty"`
}

type Sink interface {
	io.Writer
	Close(failure error) error
}

const (
	pieceSize = 32 << 10
	mostOpen  = 8
)

var (
	errGone      = errors.New("the connection is gone")
	errCrowded   = errors.New("too many transfers at once")
	ErrCancelled = errors.New("cancelled")
)

type Link struct {
	conn *wire.Conn
	take func(Header) (Sink, error)

	mu      sync.Mutex
	last    uint32
	waiting map[uint32]chan wire.Answer

	sinks map[uint32]Sink
	over  chan struct{}
}

func NewLink(conn *wire.Conn, take func(Header) (Sink, error)) *Link {
	return &Link{conn: conn, take: take, waiting: map[uint32]chan wire.Answer{}, sinks: map[uint32]Sink{}, over: make(chan struct{})}
}

func (l *Link) Run() error {
	defer func() {
		close(l.over)
		l.conn.Close()
		for _, s := range l.sinks {
			s.Close(errGone)
		}
	}()
	for {
		m, err := l.conn.Read()
		if err != nil {
			return err
		}
		switch v := m.(type) {
		case wire.Offer:
			l.offered(v)
		case wire.Chunk:
			if s := l.sinks[v.ID]; s != nil {
				if _, err := s.Write(v.Data); err != nil {
					l.finish(v.ID, err)
				}
			}
		case wire.Done:
			var failure error
			if v.Error != "" {
				failure = errors.New(v.Error)
			}
			if l.sinks[v.ID] != nil {
				l.finish(v.ID, failure)
			}
		case wire.Answer:
			l.mu.Lock()
			to := l.waiting[v.ID]
			l.mu.Unlock()
			if to != nil {
				select {
				case to <- v:
				default:
				}
			}
		}
	}
}

func (l *Link) offered(v wire.Offer) {
	var h Header
	err := json.Unmarshal(v.Header, &h)
	var s Sink
	if err == nil && (l.sinks[v.ID] != nil || len(l.sinks) >= mostOpen) {
		err = errCrowded
	}
	if err == nil {
		s, err = l.take(h)
	}
	if err != nil {
		l.conn.Write(wire.Answer{ID: v.ID, Final: true, Error: err.Error()})
		return
	}
	l.sinks[v.ID] = s
	l.conn.Write(wire.Answer{ID: v.ID})
}

func (l *Link) finish(id uint32, failure error) {
	s := l.sinks[id]
	delete(l.sinks, id)
	err := s.Close(failure)
	if failure != nil {
		err = failure
	}
	a := wire.Answer{ID: id, Final: true}
	if err != nil {
		a.Error = err.Error()
	}
	l.conn.Write(a)
}

func (l *Link) Send(ctx context.Context, h Header, body io.Reader, moved func(int64)) error {
	answers := make(chan wire.Answer, 2)
	l.mu.Lock()
	l.last++
	id := l.last
	l.waiting[id] = answers
	l.mu.Unlock()
	defer func() {
		l.mu.Lock()
		delete(l.waiting, id)
		l.mu.Unlock()
	}()

	head, err := json.Marshal(h)
	if err != nil {
		return err
	}
	if err := l.conn.Write(wire.Offer{ID: id, Header: head}); err != nil {
		return err
	}
	if err := l.await(ctx, id, answers, false); err != nil {
		return err
	}
	if body != nil {
		if err := l.pour(ctx, id, body, answers, moved); err != nil {
			return err
		}
	}
	if err := l.conn.Write(wire.Done{ID: id}); err != nil {
		return err
	}
	return l.await(ctx, id, answers, true)
}

func (l *Link) pour(ctx context.Context, id uint32, body io.Reader, answers <-chan wire.Answer, moved func(int64)) error {
	buf := make([]byte, pieceSize)
	for {
		select {
		case a := <-answers:
			return refusal(a)
		case <-ctx.Done():
			l.conn.Write(wire.Done{ID: id, Error: ErrCancelled.Error()})
			return ErrCancelled
		case <-l.over:
			return errGone
		default:
		}
		n, err := body.Read(buf)
		if n > 0 {
			if err := l.conn.Write(wire.Chunk{ID: id, Data: buf[:n]}); err != nil {
				return err
			}
			if moved != nil {
				moved(int64(n))
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			l.conn.Write(wire.Done{ID: id, Error: err.Error()})
			return err
		}
	}
}

func refusal(a wire.Answer) error {
	if a.Error != "" {
		return fmt.Errorf("the other machine answered: %s", a.Error)
	}
	return nil
}

func (l *Link) await(ctx context.Context, id uint32, answers <-chan wire.Answer, final bool) error {
	select {
	case a := <-answers:
		if a.Error != "" || a.Final == final {
			return refusal(a)
		}
		return errors.New("the other machine answered out of order")
	case <-l.over:
		return errGone
	case <-ctx.Done():
		l.conn.Write(wire.Done{ID: id, Error: ErrCancelled.Error()})
		return ErrCancelled
	}
}
