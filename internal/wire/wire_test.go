package wire

import (
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"io"
	"net"
	"reflect"
	"slices"
	"sync"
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
	Lead{Plan: []byte("server: {}")},
	Ready{Port: 24801, Error: "no room"},
	Moved{Server: "note", Address: "192.168.0.9:24801"},
	Ask{},
	Lock{},
	Refused{Why: NameClash, With: "laptop"},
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
		io.ReadFull(b, hs)
		out := make([]byte, handshakeSz)
		copy(out, magic[:])
		out[4] = Version
		b.Write(out)
		theirs := make([]byte, 32)
		io.ReadFull(b, theirs)
		own, _ := ecdh.X25519().GenerateKey(rand.Reader)
		b.Write(own.PublicKey().Bytes())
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

type recorded struct {
	net.Conn
	mu      sync.Mutex
	in, out []byte
}

func (r *recorded) Read(p []byte) (int, error) {
	n, err := r.Conn.Read(p)
	r.mu.Lock()
	r.in = append(r.in, p[:n]...)
	r.mu.Unlock()
	return n, err
}

func (r *recorded) Write(p []byte) (int, error) {
	r.mu.Lock()
	r.out = append(r.out, p...)
	r.mu.Unlock()
	return r.Conn.Write(p)
}

func TestTheSecretDoesNotOpenARecording(t *testing.T) {
	a, b := tcpPair(t)
	tap := &recorded{Conn: a}
	served := make(chan *Conn, 1)
	go func() {
		c, _ := Server(b, []byte("s3cret"))
		served <- c
	}()
	client, err := Client(tap, []byte("s3cret"))
	if err != nil {
		t.Fatal(err)
	}
	server := <-served
	defer client.Close()
	defer server.Close()
	client.Write(Key{Usage: hid.A, Down: true})
	if m, err := server.Read(); err != nil || m.Type() != TypeKey {
		t.Fatalf("got %v %v", m, err)
	}

	tap.mu.Lock()
	defer tap.mu.Unlock()
	mine, theirs := tap.out[:handshakeSz], tap.in[:handshakeSz]
	public, other := tap.out[handshakeSz:handshakeSz+32], tap.in[handshakeSz:handshakeSz+32]
	sealed := tap.out[handshakeSz+32+4:]
	h := sha256.New()
	h.Write([]byte(sessionLabel))
	for _, part := range [][]byte{mine, theirs, public, other} {
		h.Write(part)
	}
	transcript := h.Sum(nil)
	salt := slices.Concat(mine[5:], theirs[5:])
	for name, known := range map[string][]byte{"nothing more": nil, "the key of the client": public, "the key of the server": other, "both keys": slices.Concat(public, other)} {
		for _, with := range [][]byte{transcript, salt} {
			send, _, err := keys(slices.Concat(known, []byte("s3cret")), with, true)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := send.Open(nil, nonceFor(0), sealed, nil); err == nil {
				t.Errorf("the secret and %s opened what was recorded", name)
			}
		}
	}
}

func TestAMessageThatIsTooLargeDoesNotBreakTheConnection(t *testing.T) {
	client, server := pair(t, "s3cret", "s3cret")
	if err := client.Write(Lead{Plan: make([]byte, maxFrame)}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("got %v", err)
	}
	go client.Write(Ping{Stamp: 7})
	server.SetReadDeadline(time.Now().Add(2 * time.Second))
	if m, err := server.Read(); err != nil || m != (Ping{Stamp: 7}) {
		t.Fatalf("after a message that did not fit: %v %v", m, err)
	}
}
