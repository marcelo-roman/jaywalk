package mdns

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"
)

type network struct {
	mu      sync.Mutex
	address string
	started int
	closed  int
}

func (n *network) move(address string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.address = address
}

func (n *network) where() string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.address
}

func (n *network) start() (io.Closer, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.address == "" {
		return nil, errors.New("no interface would join the multicast group")
	}
	n.started++
	return n, nil
}

func (n *network) Close() error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.closed++
	return nil
}

func (n *network) wait(t *testing.T, started, closed int) {
	t.Helper()
	var s, c int
	for range 400 {
		n.mu.Lock()
		s, c = n.started, n.closed
		n.mu.Unlock()
		if s == started && c == closed {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("started %d and closed %d times, want %d and %d", s, c, started, closed)
}

func keepOn(t *testing.T, n *network) (stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	k := keeper{every: 5 * time.Millisecond, where: n.where, start: n.start, again: func(io.Closer) {}, log: slog.New(slog.DiscardHandler)}
	go func() { defer close(done); k.run(ctx) }()
	stop = func() { cancel(); <-done }
	t.Cleanup(stop)
	return stop
}

func TestANetworkThatArrivesLateIsUsed(t *testing.T) {
	n := &network{}
	keepOn(t, n)
	time.Sleep(30 * time.Millisecond)
	n.wait(t, 0, 0)
	n.move("192.168.0.10 ")
	n.wait(t, 1, 0)
}

func TestAnotherAddressIsAnnouncedAgain(t *testing.T) {
	n := &network{address: "192.168.0.10 "}
	stop := keepOn(t, n)
	n.wait(t, 1, 0)
	time.Sleep(30 * time.Millisecond)
	n.wait(t, 1, 0)
	n.move("10.0.0.7 ")
	n.wait(t, 2, 1)
	n.move("")
	n.wait(t, 2, 2)
	n.move("10.0.0.7 ")
	n.wait(t, 3, 2)
	stop()
	n.wait(t, 3, 3)
}
