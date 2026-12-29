package client

import (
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
	if err := c.receive(conn); err != nil {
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
