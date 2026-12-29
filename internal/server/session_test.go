package server

import (
	"io"
	"log/slog"
	"net"
	"reflect"
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/wire"
)

func TestWaitingMovesLeaveTogetherAndInOrder(t *testing.T) {
	s := &session{out: make(chan wire.Message, 16), done: make(chan struct{})}
	press := wire.Button{Button: 1, Down: true}
	for _, m := range []wire.Message{
		wire.MouseRel{DX: 3, DY: -1}, wire.MouseRel{DX: 4, DY: 2},
		press,
		wire.MouseRel{DX: 1}, wire.Mouse{X: 5, Y: 6}, wire.Mouse{X: 7, Y: 8},
	} {
		s.send(m)
	}

	var got []wire.Message
	carry := <-s.out
	for carry != nil {
		var m wire.Message
		m, carry = s.freshest(carry)
		got = append(got, m)
		if carry == nil && len(s.out) > 0 {
			carry = <-s.out
		}
	}
	want := []wire.Message{wire.MouseRel{DX: 7, DY: 1}, press, wire.MouseRel{DX: 1}, wire.Mouse{X: 7, Y: 8}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("sent %+v, want %+v", got, want)
	}
}

func TestAClientThatDoesNotKeepUpStartsOver(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		if far, err := ln.Accept(); err == nil {
			wire.Server(far, []byte("s"))
		}
	}()
	conn, err := wire.Dial(ln.Addr().String(), []byte("s"), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	s := &session{conn: conn, out: make(chan wire.Message, 4), done: make(chan struct{}), log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	gone := func() bool {
		select {
		case <-s.done:
			return true
		default:
			return false
		}
	}
	for range 9 {
		s.send(wire.MouseRel{DX: 1})
	}
	if s.dropped.Load() != 5 || gone() {
		t.Fatalf("moves that did not fit: %d lost, gone %v", s.dropped.Load(), gone())
	}
	s.send(wire.Key{Usage: 4, Down: false})
	if !gone() {
		t.Error("a key was lost and the client went on, maybe with the key held down")
	}
}
