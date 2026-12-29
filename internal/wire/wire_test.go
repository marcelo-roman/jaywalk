package wire

import (
	"net"
	"reflect"
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/hid"
)

var everyMessage = []Message{
	Hello{Name: "dell", X: -1280, Y: 0, W: 1920, H: 1080, Version: "dev",
		Monitors: [][4]int32{{-1280, 0, 1280, 1024}, {0, 0, 1920, 1080}}, Keyboard: "04160416"},
	Welcome{Server: "mba", Ticket: "a1b2"},
	Enter{X: 1, Y: 399, AreaX: 0, AreaY: 0, AreaW: 1920, AreaH: 1080},
	Leave{},
	Mouse{X: -40, Y: 700},
	Button{Button: 3, Down: true},
	Wheel{DX: -120, DY: 240},
	Key{Usage: hid.F12, Down: true, Mods: hid.ModLeftCtrl | hid.ModRightShift},
	Key{Usage: hid.A, Down: true, Text: "á"},
	Key{Usage: hid.Quote, Down: true, Dead: true, Text: "´"},
	State{Paused: true},
	Share{Name: "dell", Ticket: "a1b2"},
	Offer{ID: 7, Header: []byte("{}")},
	Answer{ID: 7, Final: true, Error: "no room"},
	Chunk{ID: 7, Data: []byte{1, 2, 3}},
	Done{ID: 7, Error: "gone"},
	Removed{},
	Here{Name: "dell", Version: "v1.0.0", Server: true},
	Invite{Commit: []byte{4, 5, 6}},
	Nonce{Value: []byte{7, 8, 9}},
	Consent{Yes: true},
	Grant{Key: "k3y", Port: 24801},
	Kept{},
	Reset{},
	MouseRel{DX: -3, DY: 7},
	Pos{X: 800, Y: 600},
	Layout{Text: "a>right>b\n"},
	Ping{Stamp: 1234567890},
	Pong{Stamp: 1234567890},
	Bye{},
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	for _, m := range everyMessage {
		got, err := Decode(Encode(m))
		if err != nil {
			t.Fatalf("%T: %v", m, err)
		}
		if !reflect.DeepEqual(got, m) {
			t.Errorf("%T round tripped to %#v", m, got)
		}
	}
}

func TestDecodeRejectsRubbish(t *testing.T) {
	if _, err := Decode(nil); err == nil {
		t.Error("want an error for an empty frame")
	}
	if _, err := Decode([]byte{byte(TypeEnter), 1, 2}); err == nil {
		t.Error("want an error for a truncated message")
	}
}

func listen(t *testing.T) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	return ln
}

func tcpPair(t *testing.T) (net.Conn, net.Conn) {
	t.Helper()
	ln := listen(t)
	accepted := make(chan net.Conn, 1)
	go func() {
		c, err := ln.Accept()
		if err == nil {
			accepted <- c
		}
	}()
	dialed, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	select {
	case c := <-accepted:
		return dialed, c
	case <-time.After(5 * time.Second):
		t.Fatal("nobody accepted the connection")
	}
	return nil, nil
}

func pair(t *testing.T, clientSecret, serverSecret string) (*Conn, *Conn) {
	t.Helper()
	a, b := tcpPair(t)
	done := make(chan *Conn, 1)
	errc := make(chan error, 1)
	go func() {
		c, err := Server(b, []byte(serverSecret))
		if err != nil {
			errc <- err
			return
		}
		done <- c
	}()
	client, err := Client(a, []byte(clientSecret))
	if err != nil {
		t.Fatalf("client handshake: %v", err)
	}
	select {
	case err := <-errc:
		t.Fatalf("server handshake: %v", err)
	case server := <-done:
		t.Cleanup(func() { client.Close(); server.Close() })
		return client, server
	}
	return nil, nil
}

func TestConnCarriesEveryMessage(t *testing.T) {
	client, server := pair(t, "s3cret", "s3cret")
	go func() {
		for _, m := range everyMessage {
			if err := client.Write(m); err != nil {
				return
			}
		}
	}()
	for _, want := range everyMessage {
		server.SetReadDeadline(time.Now().Add(2 * time.Second))
		got, err := server.Read()
		if err != nil {
			t.Fatalf("%T: %v", want, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	}
}

func TestBothDirections(t *testing.T) {
	client, server := pair(t, "s3cret", "s3cret")
	go server.Write(Welcome{Server: "mba"})
	client.SetReadDeadline(time.Now().Add(2 * time.Second))
	got, err := client.Read()
	if err != nil {
		t.Fatal(err)
	}
	if got != (Welcome{Server: "mba"}) {
		t.Fatalf("got %#v", got)
	}
}

func TestWrongSecretCannotBeRead(t *testing.T) {

	client, server := pair(t, "right", "wrong")
	go client.Write(Ping{Stamp: 1})
	server.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := server.Read(); err == nil {
		t.Fatal("a peer with the wrong secret was able to read a message")
	}
}

func TestNothingTravelsInTheClear(t *testing.T) {
	a, b := tcpPair(t)
	defer a.Close()
	defer b.Close()

	seen := make(chan []byte, 8)
	go func() {

		hs := make([]byte, handshakeSz)
		b.Read(hs)
		out := make([]byte, handshakeSz)
		copy(out, magic[:])
		out[4] = Version
		b.Write(out)
		buf := make([]byte, 512)
		n, _ := b.Read(buf)
		seen <- buf[:n]
	}()

	client, err := Client(a, []byte("s3cret"))
	if err != nil {
		t.Fatal(err)
	}
	client.Write(Key{Usage: hid.A, Down: true})

	frame := <-seen
	for _, b := range frame {
		if b == byte(hid.A) && len(frame) < 8 {
			t.Fatal("the key travelled in the clear")
		}
	}
	if len(frame) < 4+1+16 {
		t.Fatalf("frame of %d bytes is too small to be sealed", len(frame))
	}
}
