package pair

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/marcelo-roman/jaywalk/internal/wire"
)

const (
	pingEvery   = 5 * time.Second
	silentFor   = 15 * time.Second
	answerFor   = 10 * time.Second
	dialFor     = 3 * time.Second
	dialApart   = 200 * time.Millisecond
	longestName = 60
)

var (
	ErrGone     = errors.New("the other machine hung up")
	ErrLate     = errors.New("nobody answered in time")
	errCanceled = errors.New("cancelled on the other machine")
	errName     = errors.New("the other machine has no usable name")
)

type link struct {
	conn    *wire.Conn
	peer    Peer
	address string
	in      chan wire.Message
	orders  chan func()
	gone    chan struct{}
	once    sync.Once
}

func newLink(conn *wire.Conn, address string) *link {
	l := &link{conn: conn, address: address, in: make(chan wire.Message, 8), orders: make(chan func()), gone: make(chan struct{})}
	go l.listen()
	go l.ping()
	return l
}

func (l *link) listen() {
	defer l.close()
	for {
		l.conn.SetReadDeadline(time.Now().Add(silentFor))
		m, err := l.conn.Read()
		if err != nil {
			return
		}
		switch v := m.(type) {
		case wire.Ping:
			l.conn.Write(wire.Pong{Stamp: v.Stamp})
			continue
		case wire.Pong:
			continue
		}
		select {
		case l.in <- m:
		case <-l.gone:
			return
		}
	}
}

func (l *link) ping() {
	t := time.NewTicker(pingEvery)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			l.conn.Write(wire.Ping{})
		case <-l.gone:
			return
		}
	}
}

func (l *link) close() {
	l.once.Do(func() {
		close(l.gone)
		l.conn.Close()
	})
}

func next[M wire.Message](ctx context.Context, l *link, limit time.Duration, stop <-chan bool) (M, error) {
	var none M
	late := time.NewTimer(limit)
	defer late.Stop()
	for {
		select {
		case m := <-l.in:
			if got, ok := m.(M); ok {
				return got, nil
			}
			switch m {
			case wire.Bye{}:
				return none, errCanceled
			case wire.Consent{}:
				return none, errRefused
			}
		case yes := <-stop:
			if !yes {
				return none, context.Canceled
			}
		case <-l.gone:
			return none, ErrGone
		case <-late.C:
			return none, ErrLate
		case <-ctx.Done():
			return none, ctx.Err()
		}
	}
}

func hostOf(conn *wire.Conn) string {
	host, _, err := net.SplitHostPort(conn.RemoteAddr().String())
	if err != nil {
		return conn.RemoteAddr().String()
	}
	return host
}

func UsableName(name string) bool {
	return name != "" && len(name) <= longestName && utf8.ValidString(name) && strings.TrimSpace(name) == name &&
		!strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsPrint(r) })
}

func knock(ctx context.Context, addrs []string) (*wire.Conn, string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type try struct {
		conn *wire.Conn
		addr string
		err  error
	}
	tries := make(chan try)
	for i, addr := range addrs {
		go func() {
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Duration(i) * dialApart):
			}
			conn, err := wire.Knock(addr, dialFor)
			select {
			case tries <- try{conn, addr, err}:
			case <-ctx.Done():
				if conn != nil {
					conn.Close()
				}
			}
		}()
	}
	err := ErrGone
	for range addrs {
		select {
		case t := <-tries:
			if t.err == nil {
				return t.conn, t.addr, nil
			}
			err = t.err
		case <-ctx.Done():
			return nil, "", ctx.Err()
		}
	}
	return nil, "", err
}
