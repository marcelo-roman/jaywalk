package pair

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/finder"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

type side struct {
	*Room
	addr string

	mu      sync.Mutex
	granted map[string]string
	kept    []string
	refuse  error
	asked   int
	joined  int
}

const key = "0123456789012345678901234567890123456789"

func newSide(t *testing.T, name string, server bool) *side {
	t.Helper()
	s := &side{granted: map[string]string{}}
	note := func(f func()) { s.mu.Lock(); defer s.mu.Unlock(); f() }
	s.Room = New(Options{
		Name: name, Version: "v1.0.0", Server: server, Port: 24801, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Grant: func(machine string) (string, error) {
			note(func() { s.granted[machine] = key })
			return key, s.refuse
		},
		Revoke: func(machine string) { note(func() { delete(s.granted, machine) }) },
		Keep: func(server, key, address string) error {
			note(func() { s.kept = append(s.kept, server, key, address) })
			return s.refuse
		},
		Asked:  func() { note(func() { s.asked++ }) },
		Joined: func() { note(func() { s.joined++ }) },
	})
	if server {
		s.addr = accept(t, func(conn *wire.Conn) { s.Take(t.Context(), conn) })
	}
	return s
}

func accept(t *testing.T, take func(*wire.Conn)) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			nc, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				if v, err := wire.Accept(nc, nil); err == nil && v.Stranger {
					take(v.Conn)
				}
			}()
		}
	}()
	return ln.Addr().String()
}

func (s *side) visit(t *testing.T, name, addr string) {
	t.Helper()
	servers := func(context.Context) []finder.Found { return []finder.Found{{Name: name, Addrs: []string{addr}}} }
	go s.Visit(t.Context(), servers, func() bool { return false })
}

func (s *side) forgetWhen() {
	s.Room.mu.Lock()
	defer s.Room.mu.Unlock()
	s.askedAt = time.Time{}
}

func (s *side) count(what *int) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return *what
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("never happened: %s", what)
}

func (s *side) reaches(t *testing.T, p Phase) State {
	t.Helper()
	eventually(t, "a phase", func() bool { return s.State().Phase == p })
	return s.State()
}

func both(t *testing.T) (host, guest *side) {
	t.Helper()
	t.Parallel()
	host, guest = newSide(t, "desk", true), newSide(t, "note", false)
	guest.visit(t, "desk", host.addr)
	eventually(t, "note shows up", func() bool { return len(host.Present()) == 1 })
	return host, guest
}

func TestAMachineIsAdded(t *testing.T) {
	host, guest := both(t)
	if p := host.Present()[0]; p.Name != "note" || p.Version != "v1.0.0" || p.Address != "127.0.0.1" || p.Server {
		t.Errorf("got %+v", p)
	}
	host.Invite(t.Context(), "note", nil)
	here, there := host.reaches(t, Comparing), guest.reaches(t, Asked)
	if here.Code != there.Code || len(here.Code) != 6 || here.With.Name != "note" || there.With.Name != "desk" {
		t.Fatalf("host %+v, guest %+v", here, there)
	}
	host.Answer(true)
	guest.Answer(true)
	host.reaches(t, Agreed)
	guest.reaches(t, Trusting)
	if len(host.granted) != 0 || len(guest.kept) != 0 {
		t.Fatal("the key left before the person confirmed")
	}
	host.Answer(true)
	host.reaches(t, Added)
	guest.reaches(t, Joined)
	eventually(t, "the guest is told", func() bool { return guest.count(&guest.joined) == 1 })
	if host.granted["note"] != key || strings.Join(guest.kept, " ") != "desk "+key+" "+host.addr || guest.asked != 1 {
		t.Errorf("granted %v, kept %v, asked %d", host.granted, guest.kept, guest.asked)
	}
}

func TestAServerCanBeInvitedToo(t *testing.T) {
	t.Parallel()
	host, guest := newSide(t, "desk", true), newSide(t, "note", true)
	host.Invite(t.Context(), "note", []string{guest.addr})
	guest.reaches(t, Asked)
	guest.Answer(true)
	host.reaches(t, Agreed)
	host.Answer(true)
	guest.reaches(t, Joined)
	if guest.kept[2] != "127.0.0.1:24801" {
		t.Errorf("the guest must know where to go back to, got %v", guest.kept)
	}
}

func TestNobodyEntersWithoutTwoAnswers(t *testing.T) {
	for name, c := range map[string]struct {
		act         func(host, guest *side, t *testing.T)
		host, guest Phase
	}{
		"the guest refuses": {func(_, guest *side, _ *testing.T) { guest.Answer(false) }, Refused, Idle},
		"the host cancels":  {func(host, _ *side, _ *testing.T) { host.Dismiss() }, Idle, Cancelled},
		"the codes differ": {func(host, guest *side, t *testing.T) {
			guest.Answer(true)
			host.reaches(t, Agreed)
			host.Answer(false)
		}, Idle, Cancelled},
	} {
		t.Run(name, func(t *testing.T) {
			host, guest := both(t)
			host.Invite(t.Context(), "note", nil)
			host.reaches(t, Comparing)
			guest.reaches(t, Asked)
			c.act(host, guest, t)
			host.reaches(t, c.host)
			guest.reaches(t, c.guest)
			if len(host.granted) != 0 || len(guest.kept) != 0 {
				t.Errorf("granted %v, kept %v", host.granted, guest.kept)
			}
		})
	}
}

func TestAKeyThatWasNotKeptIsTakenBack(t *testing.T) {
	host, guest := both(t)
	guest.refuse = errors.New("disk full")
	host.Invite(t.Context(), "note", nil)
	guest.reaches(t, Asked)
	guest.Answer(true)
	host.reaches(t, Agreed)
	host.Answer(true)
	guest.reaches(t, Failed)
	host.reaches(t, Cancelled)
	if len(host.granted) != 0 {
		t.Errorf("the key stayed: %v", host.granted)
	}
}

func TestSomebodyInTheMiddleMakesTheCodesDiffer(t *testing.T) {
	t.Parallel()
	host, guest := newSide(t, "desk", true), newSide(t, "note", false)
	relay := accept(t, func(fromGuest *wire.Conn) {
		toHost, err := wire.Knock(host.addr, time.Second)
		if err != nil {
			return
		}
		pass := func(from, to *wire.Conn) {
			for m, err := from.Read(); err == nil; m, err = from.Read() {
				to.Write(m)
			}
		}
		go pass(fromGuest, toHost)
		pass(toHost, fromGuest)
	})
	guest.visit(t, "desk", relay)
	eventually(t, "note shows up", func() bool { return len(host.Present()) == 1 })
	for range 3 {
		host.Invite(t.Context(), "note", nil)
		here, there := host.reaches(t, Comparing), guest.reaches(t, Asked)
		if here.Code != there.Code {
			return
		}
		guest.forgetWhen()
		host.Dismiss()
		guest.reaches(t, Cancelled)
	}
	t.Error("the codes were the same with somebody in the middle")
}

func stranger(t *testing.T, addr, name string) *wire.Conn {
	t.Helper()
	c, err := wire.Knock(addr, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	c.Write(wire.Here{Name: name})
	if m, err := c.Read(); err != nil || m.Type() != wire.TypeHere {
		t.Fatalf("got %v %v", m, err)
	}
	return c
}

func TestTheGuestCannotTellTheCodeBeforeItSendsItsNumber(t *testing.T) {
	t.Parallel()
	host := newSide(t, "desk", true)
	c := stranger(t, host.addr, "note")
	eventually(t, "note shows up", func() bool { return len(host.Present()) == 1 })
	host.Invite(t.Context(), "note", nil)
	m, err := c.Read()
	invite, ok := m.(wire.Invite)
	if err != nil || !ok {
		t.Fatalf("got %v %v", m, err)
	}
	mine := random()
	guessed := map[string]bool{}
	for _, known := range [][]byte{invite.Commit, commitTo(invite.Commit), nil} {
		for _, sent := range [][]byte{mine, commitTo(mine)} {
			guessed[digits(c.Transcript(), known, sent)] = true
		}
	}
	c.Write(wire.Nonce{Value: mine})
	if shown := host.reaches(t, Comparing).Code; guessed[shown] {
		t.Errorf("the code %s could be worked out from the invitation alone, so a number could be chosen to make it", shown)
	}
}

func TestANumberOfAnotherSizeIsRefused(t *testing.T) {
	t.Parallel()
	host := newSide(t, "desk", true)
	c := stranger(t, host.addr, "note")
	eventually(t, "note shows up", func() bool { return len(host.Present()) == 1 })
	host.Invite(t.Context(), "note", nil)
	if m, _ := c.Read(); m.Type() != wire.TypeInvite {
		t.Fatalf("got %v", m)
	}
	c.Write(wire.Nonce{Value: []byte("short")})
	host.reaches(t, Failed)
}

func TestANameThatIsWaitingCannotBeTakenFromElsewhere(t *testing.T) {
	t.Parallel()
	host := newSide(t, "desk", true)
	first := &link{peer: Peer{Name: "note", Address: "192.168.1.20"}}
	if err := host.enter(first); err != nil {
		t.Fatal(err)
	}
	if err := host.enter(&link{peer: Peer{Name: "note", Address: "192.168.1.66"}}); !errors.Is(err, ErrTaken) {
		t.Errorf("another machine took the place of the one that was waiting: %v", err)
	}
	if err := host.enter(&link{peer: Peer{Name: "note", Address: "192.168.1.20"}}); err != nil {
		t.Errorf("the same machine cannot come back: %v", err)
	}
	if err := host.enter(&link{peer: Peer{Name: "other", Address: "192.168.1.20"}}); !errors.Is(err, errBusy) {
		t.Errorf("one address filled the room: %v", err)
	}
}

func TestABusyMachineIsNotAsked(t *testing.T) {
	t.Parallel()
	guest := newSide(t, "note", true)
	guest.opts.Free = func() bool { return false }
	c := stranger(t, guest.addr, "desk")
	c.Write(wire.Invite{Commit: commitTo(random())})
	m, err := c.Read()
	if consent, ok := m.(wire.Consent); err != nil || !ok || consent.Yes {
		t.Fatalf("got %v %v", m, err)
	}
	if guest.State().Phase != Idle || guest.count(&guest.asked) != 0 {
		t.Error("a machine that already works with others showed the question")
	}
}

func TestACodeCannotBeChosenAfterSeeingTheOther(t *testing.T) {
	t.Parallel()
	guest := newSide(t, "note", true)
	c := stranger(t, guest.addr, "desk")
	c.Write(wire.Invite{Commit: commitTo([]byte("one"))})
	if m, _ := c.Read(); m.Type() != wire.TypeNonce {
		t.Fatalf("got %v", m)
	}
	c.Write(wire.Nonce{Value: []byte("another")})
	if m, err := c.Read(); err == nil {
		t.Errorf("the guest went on: %v", m)
	}
	if guest.asked != 0 || guest.State().Phase != Idle {
		t.Error("the person was asked")
	}
}

func TestGuessingTheCodeIsSlow(t *testing.T) {
	t.Parallel()
	guest := newSide(t, "note", true)
	answers := map[wire.Type]int{}
	for range 5 {
		c := stranger(t, guest.addr, "desk")
		c.Write(wire.Invite{Commit: commitTo([]byte("one"))})
		m, err := c.Read()
		if err != nil {
			t.Fatal(err)
		}
		answers[m.Type()]++
		c.Close()
	}
	if answers[wire.TypeNonce] != 1 || answers[wire.TypeConsent] != 4 {
		t.Errorf("got %v", answers)
	}
}

func TestAMachineThatWasRefusedDoesNotInsist(t *testing.T) {
	host, guest := both(t)
	host.Invite(t.Context(), "note", nil)
	guest.reaches(t, Asked)
	guest.Answer(false)
	host.reaches(t, Refused)
	guest.forgetWhen()
	host.Dismiss()
	host.Invite(t.Context(), "note", nil)
	host.reaches(t, Refused)
	if guest.asked != 1 {
		t.Errorf("the person was asked %d times", guest.asked)
	}
}

func TestNamesThatCannotBeShown(t *testing.T) {
	for name, want := range map[string]bool{
		"note": true, "Sala 2": true, "escritório": true, "": false, " note": false, "a\nb": false, "a\u202eb": false,
		strings.Repeat("a", 61): false, "\xff": false,
	} {
		if wire.UsableName(name) != want {
			t.Errorf("%q: want %v", name, want)
		}
	}
	t.Parallel()
	host := newSide(t, "desk", true)
	c := stranger(t, host.addr, "two\nlines")
	c.Read()
	if len(host.Present()) != 0 {
		t.Error("it is on the list")
	}
}

func TestTheListHasALimit(t *testing.T) {
	t.Parallel()
	host := newSide(t, "desk", true)
	for range mostOfOne + 5 {
		stranger(t, host.addr, "note")
	}
	time.Sleep(50 * time.Millisecond)
	host.Room.mu.Lock()
	if len(host.links) != mostOfOne {
		t.Errorf("%d links from one address", len(host.links))
	}
	host.Room.mu.Unlock()
	for n := range mostLinks + 5 {
		host.enter(&link{peer: Peer{Name: fmt.Sprint("machine", n), Address: fmt.Sprint("192.168.1.", n)}})
	}
	host.Room.mu.Lock()
	defer host.Room.mu.Unlock()
	if len(host.links) != mostLinks {
		t.Errorf("%d links", len(host.links))
	}
}
