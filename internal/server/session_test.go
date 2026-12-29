package server

import (
	"reflect"
	"testing"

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
