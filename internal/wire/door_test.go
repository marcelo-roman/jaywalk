package wire

import (
	"bytes"
	"errors"
	"net"
	"testing"
	"time"
)

type arrival struct {
	Visitor
	err error
}

func arrive(t *testing.T, known []Known, visit func(addr string) (*Conn, error)) (*Conn, arrival) {
	t.Helper()
	ln := listen(t)
	got := make(chan arrival, 1)
	go func() {
		nc, err := ln.Accept()
		if err != nil {
			got <- arrival{err: err}
			return
		}
		v, err := Accept(nc, known)
		if err != nil {
			nc.Close()
		}
		got <- arrival{v, err}
	}()
	c, err := visit(ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	select {
	case a := <-got:
		if a.Conn != nil {
			t.Cleanup(func() { a.Conn.Close() })
		}
		return c, a
	case <-time.After(5 * time.Second):
		t.Fatal("nobody arrived")
	}
	return nil, arrival{}
}

func with(secret string, first Message) func(string) (*Conn, error) {
	return func(addr string) (*Conn, error) {
		c, err := Dial(addr, []byte(secret), time.Second)
		if err == nil {
			err = c.Write(first)
		}
		return c, err
	}
}

var family = []Known{{Secret: []byte("everybody")}, {Machine: "note", Secret: []byte("only note")}, {Machine: "mac", Secret: []byte("only mac")}}

func TestTheKeySaysWhichMachineArrived(t *testing.T) {
	for secret, machine := range map[string]string{"everybody": "", "only note": "note", "only mac": "mac"} {
		c, a := arrive(t, family, with(secret, Hello{Name: "x", W: 1, H: 1}))
		if a.err != nil || a.Key != machine || a.Stranger {
			t.Fatalf("%q: got %+v", secret, a)
		}
		if h, ok := a.First.(Hello); !ok || h.Name != "x" {
			t.Errorf("the first message was lost: %+v", a.First)
		}
		c.Write(Ping{Stamp: 1})
		if m, err := a.Conn.Read(); err != nil || m != (Ping{Stamp: 1}) {
			t.Errorf("the second message: %v %v", m, err)
		}
		a.Conn.Write(Pong{Stamp: 2})
		if m, err := c.Read(); err != nil || m != (Pong{Stamp: 2}) {
			t.Errorf("the answer: %v %v", m, err)
		}
	}
}

func TestAKeyThatNobodyKnowsDoesNotEnter(t *testing.T) {
	_, a := arrive(t, family, with("revoked", Hello{Name: "note", W: 1, H: 1}))
	if !errors.Is(a.err, ErrSecret) {
		t.Errorf("got %+v", a)
	}
}

func TestStrangersMeetWithNoSecret(t *testing.T) {
	c, a := arrive(t, family, func(addr string) (*Conn, error) { return Knock(addr, time.Second) })
	if a.err != nil || !a.Stranger {
		t.Fatalf("got %+v", a)
	}
	if len(c.Transcript()) == 0 || !bytes.Equal(c.Transcript(), a.Conn.Transcript()) {
		t.Error("the two sides saw different conversations")
	}
	c.Write(Here{Name: "note"})
	if m, err := a.Conn.Read(); err != nil || m != (Here{Name: "note"}) {
		t.Errorf("got %v %v", m, err)
	}
	another, _ := arrive(t, family, func(addr string) (*Conn, error) { return Knock(addr, time.Second) })
	if bytes.Equal(another.Transcript(), c.Transcript()) {
		t.Error("two conversations look the same")
	}
}

func TestAMachineWithNoKeyIsNotLetIn(t *testing.T) {
	keyless := func(addr string) (*Conn, error) {
		nc, err := net.DialTimeout("tcp", addr, time.Second)
		if err != nil {
			return nil, err
		}
		mine, theirs, err := greet(nc, magic, magic)
		if err != nil {
			return nil, err
		}
		shared, transcript, err := exchange(nc, mine, theirs, true, sessionLabel)
		if err != nil {
			return nil, err
		}
		send, recv, err := keys(shared, transcript, true)
		if err != nil {
			return nil, err
		}
		c := newConn(nc, send, recv)
		return c, c.Write(Hello{Name: "note", W: 1, H: 1})
	}
	_, a := arrive(t, []Known{{Machine: "note"}, {Machine: "mac", Secret: []byte{}}}, keyless)
	if !errors.Is(a.err, ErrSecret) {
		t.Errorf("a machine that knows no key got in as %q: %v", a.Key, a.err)
	}
}
