package client

import (
	"net"
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

func TestMovesThatWaitedAreReplayedTogetherAndInOrder(t *testing.T) {
	c, in := newClient(t, nil)
	conn, peer := connected(t, func(wire.Message) {})
	for _, m := range []wire.Message{
		wire.Enter{X: 100, Y: 100, AreaW: 1280, AreaH: 800},
		wire.MouseRel{DX: 5}, wire.MouseRel{DX: 6, DY: 2}, wire.MouseRel{DY: 3},
		wire.Key{Usage: hid.A, Down: true},
		wire.MouseRel{DX: -1}, wire.MouseRel{DX: -1},
		wire.Bye{},
	} {
		if err := peer.Write(m); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(50 * time.Millisecond)
	if err := c.receive(t.Context(), conn, ""); err != nil {
		t.Fatal(err)
	}

	got := calls(t, in)
	var moves []geom.Point
	keyAfter := -1
	for _, call := range got {
		switch call.What {
		case "move":
			moves = append(moves, call.Pos)
		case "key":
			keyAfter = len(moves)
		}
	}
	if last := moves[len(moves)-1]; last != (geom.Point{X: 109, Y: 105}) {
		t.Errorf("the pointer ended at %v, want {109 105}", last)
	}
	if keyAfter < 1 || moves[keyAfter-1] != (geom.Point{X: 111, Y: 105}) {
		t.Errorf("the key was not replayed between the moves around it: %+v", got)
	}
	if len(moves) > 4 {
		t.Errorf("%d moves were replayed, the ones that waited should be joined: %+v", len(moves), got)
	}
}

func TestTheAddressThatAnswersIsUsed(t *testing.T) {
	c, _ := newClient(t, nil)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			nc, err := ln.Accept()
			if err != nil {
				return
			}
			go wire.Server(nc, []byte("s"))
		}
	}()
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	nobody := closed.Addr().String()
	closed.Close()

	conn, addr, err := c.dial(t.Context(), []string{nobody, ln.Addr().String()})
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	if addr != ln.Addr().String() {
		t.Errorf("connected to %s", addr)
	}
	if _, _, err = c.dial(t.Context(), []string{nobody}); problemOf(err) != Unreachable {
		t.Errorf("got %v", err)
	}
}

func TestAServerWithAnotherSecretHangsUp(t *testing.T) {
	c, _ := newClient(t, nil)
	conn, peer := connected(t, func(wire.Message) {})
	peer.Close()
	if err := c.receive(t.Context(), conn, ""); problemOf(err) != WrongSecret {
		t.Errorf("got %v", err)
	}
}
