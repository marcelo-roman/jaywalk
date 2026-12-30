package server_test

import (
	"context"
	"io"
	"log/slog"
	"slices"
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/client"
	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/platform/fake"
	"github.com/marcelo-roman/jaywalk/internal/server"
)

type pair struct {
	srv *server.Server
	cap *fake.Capture
	in  *fake.Injector
}

func newPair(t *testing.T, clientOpts client.Options) *pair {
	t.Helper()
	t.Parallel()
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))

	l := linked(t, map[string]map[string]string{"srv": {"right": "cli"}})

	cap := fake.NewCapture(serverDesktop)
	srv, err := server.New(l, server.Options{
		Name:    "srv",
		Listen:  "127.0.0.1:0",
		Door:    server.Door{Secret: []byte("test-secret")},
		Capture: cap,
		Log:     quiet,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.Listen(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go srv.Serve(ctx)

	in := fake.NewInjector(clientDesktop)
	clientOpts.Name = "cli"
	clientOpts.Connect = srv.Addr()
	clientOpts.Server = "srv"
	clientOpts.Injector = in
	clientOpts.Log = quiet
	if clientOpts.Secret == nil {
		clientOpts.Secret = []byte("test-secret")
	}
	if clientOpts.Reconnect == 0 {
		clientOpts.Reconnect = 20 * time.Millisecond
	}
	c, err := client.New(clientOpts)
	if err != nil {
		t.Fatal(err)
	}
	go c.Run(ctx)
	cap.Started()

	return &pair{srv: srv, cap: cap, in: in}
}

func (p *pair) cross(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		p.cap.MoveTo(geom.Point{X: 1919, Y: 540})
		p.cap.Move(5, 0)
		select {
		case c := <-p.in.Calls:
			if c.What == "move" {
				return
			}
		case <-time.After(200 * time.Millisecond):
		}
	}
	t.Fatal("the client never took the pointer")
}

func (p *pair) waitFor(t *testing.T, what string) fake.Call {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case c := <-p.in.Calls:
			if c.What == what {
				return c
			}
		case <-time.After(200 * time.Millisecond):
		}
	}
	t.Fatalf("waited for %q and nothing came", what)
	return fake.Call{}
}

func screensNear(srv *server.Server) []string {
	out := []string{"srv"}
	for _, m := range srv.Members() {
		out = append(out, m.Screens...)
	}
	slices.Sort(out)
	return out
}

func waitUntil(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal(what)
}

func TestAClientWithTheRightSecretJoins(t *testing.T) {
	p := newPair(t, client.Options{})
	waitUntil(t, "the client never joined", func() bool {
		return slices.Contains(screensNear(p.srv), "cli")
	})
}

func TestAClientWithTheWrongSecretNeverJoins(t *testing.T) {
	p := newPair(t, client.Options{Secret: []byte("not-the-secret")})

	deadline := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if slices.Contains(screensNear(p.srv), "cli") {
			t.Fatalf("a client without the secret got in: %v", screensNear(p.srv))
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestNothingIsInjectedForAClientThatCannotJoin(t *testing.T) {
	p := newPair(t, client.Options{Secret: []byte("not-the-secret")})

	p.cap.MoveTo(geom.Point{X: 1919, Y: 540})
	p.cap.Move(50, 0)
	p.cap.Type(hid.A)

	select {
	case c := <-p.in.Calls:
		t.Fatalf("nothing should reach that injector, got %+v", c)
	case <-time.After(700 * time.Millisecond):
	}
}

func TestNobodyIsListedUntilSomebodyJoins(t *testing.T) {
	p := newPair(t, client.Options{Secret: []byte("not-the-secret")})
	if got := p.srv.Members(); len(got) != 0 {
		t.Errorf("the list only fills in once a client joins, got %v", got)
	}
}

func TestTheServerIsListedAlongsideTheClient(t *testing.T) {
	p := newPair(t, client.Options{})
	waitUntil(t, "the client never joined", func() bool {
		return slices.Contains(screensNear(p.srv), "cli")
	})
	if got := screensNear(p.srv); !slices.Contains(got, "srv") {
		t.Errorf("the server should list itself too, got %v", got)
	}
}

func TestSwappedKeysArriveSwapped(t *testing.T) {
	p := newPair(t, client.Options{
		Swaps: map[hid.Usage]hid.Usage{hid.LeftMeta: hid.LeftCtrl},
	})
	p.cross(t)

	p.cap.Key(hid.LeftMeta, true)

	c := p.waitFor(t, "key")
	if c.Usage != hid.LeftCtrl {
		t.Fatalf("meta should have arrived as ctrl, got %v", c.Usage)
	}
}

func TestKeysWithoutASwapArriveAsThemselves(t *testing.T) {
	p := newPair(t, client.Options{
		Swaps: map[hid.Usage]hid.Usage{hid.LeftMeta: hid.LeftCtrl},
	})
	p.cross(t)

	p.cap.Key(hid.B, true)

	c := p.waitFor(t, "key")
	if c.Usage != hid.B {
		t.Fatalf("B should have arrived as B, got %v", c.Usage)
	}
}

func TestTheServerCountsTheClientAsConnected(t *testing.T) {
	p := newPair(t, client.Options{})
	waitUntil(t, "the client never joined", func() bool {
		return slices.Contains(screensNear(p.srv), "cli")
	})
	if got := screensNear(p.srv); len(got) != 2 {
		t.Errorf("wanted the server and one client, got %v", got)
	}
}

func TestTheServerCountsMachinesAndKnowsWhereThePointerIs(t *testing.T) {
	p := newPair(t, client.Options{})
	if got := p.srv.Active(); got != "srv" {
		t.Errorf("the pointer starts on srv, got %q", got)
	}
	waitUntil(t, "the machine was never counted", func() bool { return p.srv.Machines() == 1 })
	p.cross(t)
	waitUntil(t, "the pointer never showed up on cli", func() bool { return p.srv.Active() == "cli" })
}
