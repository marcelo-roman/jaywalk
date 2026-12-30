package client

import (
	"errors"
	"net"
	"slices"
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/finder"
	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/platform"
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

func TestTheServerHandsTheMouseAndKeyboardOver(t *testing.T) {
	c, _ := newClient(t, nil)
	var heard []wire.Message
	answers := make(chan wire.Message, 8)
	conn, peer := connected(t, func(m wire.Message) { answers <- m })
	c.opts.Paired, c.opts.Server = true, "old"
	c.opts.Lead = func(server string, plan []byte) (uint16, error) {
		if server != "srv" || string(plan) != "plan" {
			return 0, errors.New("wrong plan")
		}
		return 24801, nil
	}
	c.opts.Moved = func(server, address string) { heard = append(heard, wire.Moved{Server: server, Address: address}) }
	c.opts.Refused = func() { heard = append(heard, wire.Consent{}) }
	c.opts.Lock = func() { heard = append(heard, wire.Lock{}) }
	for _, m := range []wire.Message{
		wire.Welcome{Server: "srv"}, wire.Consent{}, wire.Lock{}, wire.Lead{Plan: []byte("rubbish")}, wire.Lead{Plan: []byte("plan")},
		wire.Moved{Server: "note", Address: "10.0.0.2:24801"}, wire.Bye{},
	} {
		if err := peer.Write(m); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.receive(t.Context(), conn, "10.0.0.1:24801"); err != nil {
		t.Fatal(err)
	}
	want := []wire.Message{wire.Moved{Server: "srv", Address: "10.0.0.1:24801"}, wire.Consent{}, wire.Lock{}, wire.Moved{Server: "note", Address: "10.0.0.2:24801"}}
	if !slices.Equal(heard, want) {
		t.Errorf("heard %+v", heard)
	}
	for _, want := range []wire.Message{wire.Ready{Error: "wrong plan"}, wire.Ready{Port: 24801}} {
		if got := <-answers; got != want {
			t.Errorf("answered %+v, want %+v", got, want)
		}
	}
}

func TestAPairedMachineTriesTheOtherServersInTurn(t *testing.T) {
	c, _ := newClient(t, nil)
	all := []finder.Found{{Name: "a", Addrs: []string{"a:1"}}, {Name: "b", Addrs: []string{"b:1"}}}
	if got, ok := c.guess(all); ok {
		t.Errorf("a machine with the shared secret stays with its server, got %v", got)
	}
	c.opts.Paired, c.opts.Last = true, "last:1"
	var got []string
	var strangers []bool
	for range 4 {
		try, _ := c.guess(all)
		got, strangers = append(got, try.addrs...), append(strangers, try.stranger)
	}
	if want := []string{"last:1", "a:1", "b:1", "last:1"}; !slices.Equal(got, want) {
		t.Errorf("got %v", got)
	}
	if want := []bool{false, true, true, false}; !slices.Equal(strangers, want) {
		t.Errorf("only the servers it never used are strangers, got %v", strangers)
	}
}

func TestFilesAreOfferedAtTheEdgeOfTheClient(t *testing.T) {
	c, _ := newClient(t, nil)
	conn := pipe(t)
	var sides []geom.Side
	c.opts.Offered = func(side geom.Side, _ geom.Point) { sides = append(sides, side) }
	c.apply(conn, wire.Enter{X: 1200, Y: 100, AreaW: 1280, AreaH: 800})
	c.apply(conn, wire.MouseRel{DX: 500})
	c.apply(conn, wire.Button{Button: platform.ButtonLeft, Down: true})
	c.apply(conn, wire.MouseRel{DX: 1})
	c.apply(conn, wire.MouseRel{DX: 1})
	if !slices.Equal(sides, []geom.Side{geom.Right}) {
		t.Errorf("offered %v", sides)
	}
	c.leave()
	if c.pulling {
		t.Error("nothing is held after the pointer leaves")
	}
}
