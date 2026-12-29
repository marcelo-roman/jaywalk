package server_test

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/client"
	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/layout"
	"github.com/marcelo-roman/jaywalk/internal/mdns"
	"github.com/marcelo-roman/jaywalk/internal/platform/fake"
	"github.com/marcelo-roman/jaywalk/internal/server"
)

const discovered = "discovered"

var (
	serverDesktop = geom.Rect{X: 0, Y: 0, W: 1920, H: 1080}
	clientDesktop = geom.Rect{X: 0, Y: 0, W: 1280, H: 800}
)

type rig struct {
	cap        *fake.Capture
	in         *fake.Injector
	srv        *server.Server
	cli        *client.Client
	stop       context.CancelFunc
	stopClient context.CancelFunc
	stopServer context.CancelFunc
}

func newRig(t *testing.T, opts server.Options) *rig {
	t.Helper()
	return newRigWith(t, opts, "")
}

func newRigWith(t *testing.T, opts server.Options, connect string) *rig {
	t.Helper()
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))

	l := layout.New()
	l.Link("srv", geom.Right, "cli")
	l.Mirror()
	if err := l.Validate("srv"); err != nil {
		t.Fatal(err)
	}

	cap := fake.NewCapture(serverDesktop)
	opts.Name = "srv"
	if opts.Listen == "" {
		opts.Listen = "127.0.0.1:0"
	}
	opts.Secret = []byte("test-secret")
	opts.Capture = cap
	opts.Log = quiet

	srv, err := server.New(l, opts)
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.Listen(); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	serverCtx, cancelServer := context.WithCancel(ctx)
	go srv.Serve(serverCtx)

	switch connect {
	case "":
		connect = srv.Addr()
	case discovered:
		connect = ""

		look, cancelLook := context.WithTimeout(ctx, 3*time.Second)
		_, err := mdns.Lookup(look, "srv", 2*time.Second, nil)
		cancelLook()
		if err != nil {
			cancel()
			t.Skipf("no discovery on this machine: %v", err)
		}
	}

	in := fake.NewInjector(clientDesktop)
	c, err := client.New(client.Options{
		Name:      "cli",
		Connect:   connect,
		Server:    "srv",
		Secret:    []byte("test-secret"),
		Reconnect: 20 * time.Millisecond,
		Injector:  in,
		Log:       quiet,
	})
	if err != nil {
		t.Fatal(err)
	}

	clientCtx, cancelClient := context.WithCancel(ctx)
	go c.Run(clientCtx)
	cap.Started()

	r := &rig{cap: cap, in: in, srv: srv, cli: c, stop: cancel, stopClient: cancelClient, stopServer: cancelServer}
	t.Cleanup(cancel)
	r.waitForClient(t)
	return r
}

func (r *rig) waitForClient(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		r.cap.MoveTo(geom.Point{X: 1919, Y: 540})
		r.cap.Move(5, 0)
		if c, ok := r.next(200 * time.Millisecond); ok && c.What == "move" {
			return
		}
	}
	t.Fatal("the client never took the pointer")
}

func (r *rig) next(wait time.Duration) (fake.Call, bool) {
	select {
	case c := <-r.in.Calls:
		return c, true
	case <-time.After(wait):
		return fake.Call{}, false
	}
}

func (r *rig) mustNext(t *testing.T, what string) fake.Call {
	t.Helper()
	c, ok := r.next(2 * time.Second)
	if !ok {
		t.Fatalf("waited for %q and nothing came", what)
	}
	if c.What != what {
		t.Fatalf("got %q %+v, want %q", c.What, c, what)
	}
	return c
}

func (r *rig) waitFor(t *testing.T, what string) fake.Call {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		c, ok := r.next(300 * time.Millisecond)
		if ok && c.What == what {
			return c
		}
	}
	t.Fatalf("waited for %q and nothing came", what)
	return fake.Call{}
}

func (r *rig) back() {
	time.Sleep(300 * time.Millisecond)
	r.cap.Move(-2000, 0)
}

func (r *rig) drain() {
	for {
		if _, ok := r.next(100 * time.Millisecond); !ok {
			return
		}
	}
}

func TestPointerCrossesToTheClient(t *testing.T) {
	r := newRig(t, server.Options{})
	if !r.cap.Grabbed() {
		t.Fatal("the server should be swallowing local input while the pointer is away")
	}

	r.drain()
	r.cap.Move(10, 0)
	c := r.mustNext(t, "move")
	if c.Pos.X < 1 || c.Pos.X > 40 || !clientDesktop.Contains(c.Pos) {
		t.Fatalf("the pointer landed at %v, which is not just inside the client desktop", c.Pos)
	}
}

func TestEnterKeepsTheHeightOfTheCrossing(t *testing.T) {
	r := newRig(t, server.Options{})
	r.drain()

	r.back()
	r.waitFor(t, "reset")
	r.drain()
	r.cap.MoveTo(geom.Point{X: 1919, Y: 270})
	r.cap.Move(5, 0)

	c := r.mustNext(t, "move")
	if want := int32(199); c.Pos.Y < want-3 || c.Pos.Y > want+3 {
		t.Fatalf("entered at y=%d, want about %d, a quarter down the client edge", c.Pos.Y, want)
	}
}

func TestTypingReachesTheClient(t *testing.T) {
	r := newRig(t, server.Options{})
	r.drain()

	r.cap.Key(hid.LeftShift, true)
	r.cap.Type(hid.A)
	r.cap.Key(hid.LeftShift, false)

	for _, want := range []fake.Call{
		{What: "key", Usage: hid.LeftShift, Down: true},
		{What: "key", Usage: hid.A, Down: true},
		{What: "key", Usage: hid.A, Down: false},
		{What: "key", Usage: hid.LeftShift, Down: false},
	} {
		if got := r.mustNext(t, "key"); got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	}
}

func TestButtonsAndWheelReachTheClient(t *testing.T) {
	r := newRig(t, server.Options{})
	r.drain()

	r.cap.Press(1, true)
	r.cap.Press(1, false)
	r.cap.Wheel(0, -120)

	if got := r.mustNext(t, "button"); got.Button != 1 || !got.Down {
		t.Fatalf("got %+v", got)
	}
	if got := r.mustNext(t, "button"); got.Button != 1 || got.Down {
		t.Fatalf("got %+v", got)
	}
	if got := r.mustNext(t, "wheel"); got.DY != -120 {
		t.Fatalf("got %+v", got)
	}
}

func TestPointerComesBack(t *testing.T) {
	r := newRig(t, server.Options{})
	r.drain()

	r.back()
	r.waitFor(t, "reset")
	if r.cap.Grabbed() {
		t.Fatal("local input should be flowing again once the pointer is home")
	}
	if got := r.cap.Cursor(); got.X < 1900 {
		t.Fatalf("the pointer came home at %v, want it against the right edge it left from", got)
	}
}

func TestNothingIsSentHomeAfterTheClientLeaves(t *testing.T) {
	r := newRig(t, server.Options{})
	r.drain()
	r.back()
	r.waitFor(t, "reset")

	r.cap.Key(hid.A, true)
	if c, ok := r.next(300 * time.Millisecond); ok {
		t.Fatalf("the client was sent %+v while the pointer was at home", c)
	}
}

func TestADragDoesNotCrossScreens(t *testing.T) {
	r := newRig(t, server.Options{})
	r.drain()

	r.back()
	r.waitFor(t, "reset")
	r.drain()

	r.cap.MoveTo(geom.Point{X: 1919, Y: 540})
	r.cap.Press(1, true)
	r.cap.Move(50, 0)
	if c, ok := r.next(300 * time.Millisecond); ok {
		t.Fatalf("the pointer crossed while a button was held: %+v", c)
	}

	r.cap.Press(1, false)
	r.cap.Move(50, 0)
	r.mustNext(t, "move")
}

func TestTheHomeHotkeyBringsThePointerBack(t *testing.T) {
	home, err := config.ParseHotkey("ctrl+alt+f12")
	if err != nil {
		t.Fatal(err)
	}
	r := newRig(t, server.Options{HomeHotkey: home})
	r.drain()

	r.cap.Key(hid.LeftCtrl, true)
	r.cap.Key(hid.LeftAlt, true)
	r.cap.Key(hid.F12, true)

	r.waitFor(t, "reset")
	if r.cap.Grabbed() {
		t.Fatal("the hotkey should have released the local input")
	}
}

func TestTheLockHotkeyKeepsThePointerPut(t *testing.T) {
	lock, err := config.ParseHotkey("ctrl+shift+f11")
	if err != nil {
		t.Fatal(err)
	}
	r := newRig(t, server.Options{LockHotkey: lock})
	r.drain()

	r.cap.Key(hid.LeftCtrl, true)
	r.cap.Key(hid.LeftShift, true)
	r.cap.Key(hid.F11, true)
	r.cap.Key(hid.F11, false)
	r.cap.Key(hid.LeftShift, false)
	r.cap.Key(hid.LeftCtrl, false)
	r.drain()

	r.back()
	if !r.cap.Grabbed() {
		t.Fatal("a locked pointer should have stayed on the client")
	}
}

func TestAClientThatDiesGivesThePointerBack(t *testing.T) {
	r := newRig(t, server.Options{})
	r.drain()
	if !r.cap.Grabbed() {
		t.Fatal("the pointer should be on the client to begin with")
	}

	r.stopClient()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if !r.cap.Grabbed() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("the pointer stayed on a client that is no longer there")
}

func TestTheClientFindsTheServerOnItsOwn(t *testing.T) {

	r := newRigWith(t, server.Options{Advertise: true, Listen: "0.0.0.0:0"}, discovered)
	r.drain()

	r.cap.Move(10, 0)
	if _, ok := r.next(2 * time.Second); !ok {
		t.Fatal("the client never found the server")
	}
}

func TestUnknownScreenJoinsOnItsOwn(t *testing.T) {

	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))

	l := layout.New()
	l.Declare("srv")

	cap := fake.NewCapture(serverDesktop)
	stored := make(chan map[string]map[string]string, 4)
	srv, err := server.New(l, server.Options{
		Name:     "srv",
		Listen:   "127.0.0.1:0",
		Secret:   []byte("test-secret"),
		Capture:  cap,
		Log:      quiet,
		OnLayout: func(m map[string]map[string]string) { stored <- m },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.Listen(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go srv.Serve(ctx)

	in := fake.NewInjector(clientDesktop)
	c, err := client.New(client.Options{
		Name:      "newcomer",
		Connect:   srv.Addr(),
		Secret:    []byte("test-secret"),
		Reconnect: 20 * time.Millisecond,
		Injector:  in,
		Log:       quiet,
	})
	if err != nil {
		t.Fatal(err)
	}
	go c.Run(ctx)
	cap.Started()

	select {
	case screens := <-stored:
		side, ok := screens["srv"]
		if !ok {
			t.Fatalf("the stored arrangement says nothing about the server: %v", screens)
		}
		found := false
		for _, neighbour := range side {
			if neighbour == "newcomer" {
				found = true
			}
		}
		if !found {
			t.Fatalf("the new screen did not land beside the server: %v", screens)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a screen that turned up on its own got no place at all")
	}
}

func TestScreenThatLeavesKeepsItsPlace(t *testing.T) {
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))

	l := layout.New()
	l.Declare("srv")

	cap := fake.NewCapture(serverDesktop)
	arrangements := make(chan map[string]map[string]string, 8)
	srv, err := server.New(l, server.Options{
		Name:     "srv",
		Listen:   "127.0.0.1:0",
		Secret:   []byte("test-secret"),
		Capture:  cap,
		Log:      quiet,
		OnLayout: func(m map[string]map[string]string) { arrangements <- m },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.Listen(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go srv.Serve(ctx)

	clientCtx, stopClient := context.WithCancel(ctx)
	c, err := client.New(client.Options{
		Name:      "passer-by",
		Connect:   srv.Addr(),
		Secret:    []byte("test-secret"),
		Reconnect: time.Hour,
		Injector:  fake.NewInjector(clientDesktop),
		Log:       quiet,
	})
	if err != nil {
		t.Fatal(err)
	}
	go c.Run(clientCtx)
	cap.Started()

	select {
	case screens := <-arrangements:
		if len(screens["srv"]) == 0 {
			t.Fatalf("the new screen got no place: %v", screens)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("nobody joined the arrangement")
	}

	stopClient()
	deadline := time.Now().Add(5 * time.Second)
	for srv.Machines() > 0 {
		if time.Now().After(deadline) {
			t.Fatal("the server never noticed that the machine left")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if got := srv.Connected(); len(got) != 1 || got[0] != "srv" {
		t.Errorf("only the server is within reach, got %v", got)
	}
	select {
	case screens := <-arrangements:
		t.Errorf("the arrangement should stay as it was, got %v", screens)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestRearrangingTheScreensKeepsEverybodyConnected(t *testing.T) {
	r := newRig(t, server.Options{})
	r.back()
	r.waitFor(t, "reset")
	r.drain()

	l := layout.New()
	l.Link("srv", geom.Left, "cli")
	l.Mirror()
	r.srv.Arrange(l)
	deadline := time.Now().Add(2 * time.Second)
	for r.cli.Arrangement() != "cli>right>srv\nsrv>left>cli\n" {
		if phase, _ := r.cli.Status(); phase != client.Connected {
			t.Fatal("the client lost the connection when the screens were rearranged")
		}
		if time.Now().After(deadline) {
			t.Fatalf("the client was not told, it still has %q", r.cli.Arrangement())
		}
		time.Sleep(time.Millisecond)
	}

	r.cap.MoveTo(geom.Point{X: 1919, Y: 540})
	r.cap.Move(5, 0)
	time.Sleep(50 * time.Millisecond)
	if got := r.srv.Active(); got != "srv" {
		t.Fatalf("nobody is on the right anymore, but the pointer went to %s", got)
	}
	r.cap.MoveTo(geom.Point{X: 0, Y: 540})
	r.cap.Move(-5, 0)
	if c := r.waitFor(t, "move"); c.Pos.X < clientDesktop.W-40 {
		t.Fatalf("entered at %v, want the right edge of the client", c.Pos)
	}
}

func TestAConnectedScreenLeftOutOfTheArrangementGetsAPlace(t *testing.T) {
	stored := make(chan map[string]map[string]string, 4)
	r := newRig(t, server.Options{OnLayout: func(m map[string]map[string]string) { stored <- m }})
	r.back()

	alone := layout.New()
	alone.Declare("srv")
	r.srv.Arrange(alone)
	select {
	case screens := <-stored:
		if len(screens["cli"]) == 0 {
			t.Fatalf("the client is connected and got no place: %v", screens)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the new arrangement was not stored")
	}
}

func TestAServerThatEndsLetsTheClientsGoAtOnce(t *testing.T) {
	r := newRig(t, server.Options{})
	start := time.Now()
	r.stopServer()
	for {
		if phase, _ := r.cli.Status(); phase != client.Connected {
			break
		}
		if time.Since(start) > time.Second {
			t.Fatal("the client still believes in a server that ended")
		}
		time.Sleep(time.Millisecond)
	}
	r.srv.Arrange(layout.New())
}

func TestThePointerPassesOverADisconnectedScreen(t *testing.T) {
	r := newRig(t, server.Options{})
	r.back()
	r.waitFor(t, "reset")
	r.drain()

	l := layout.New()
	l.Link("srv", geom.Right, "asleep")
	l.Link("asleep", geom.Right, "cli")
	l.Mirror()
	r.srv.Arrange(l)
	waitUntil(t, "the new arrangement", func() bool { return strings.Contains(r.cli.Arrangement(), "asleep") })

	r.cap.MoveTo(geom.Point{X: 1919, Y: 540})
	r.cap.Move(5, 0)
	r.waitFor(t, "move")
	if got := r.srv.Active(); got != "cli" {
		t.Fatalf("the pointer is on %s, want the screen after the one that is asleep", got)
	}
	r.back()
	waitUntil(t, "the pointer to come back over the screen that is asleep", func() bool { return r.srv.Active() == "srv" })
}

func TestAnArrangementInACircleHasAnEnd(t *testing.T) {
	r := newRig(t, server.Options{})
	r.back()
	r.waitFor(t, "reset")

	l := layout.New()
	l.Link("srv", geom.Up, "asleep")
	l.Link("asleep", geom.Up, "srv")
	l.Link("srv", geom.Right, "cli")
	r.srv.Arrange(l)
	waitUntil(t, "the new arrangement", func() bool { return strings.Contains(r.cli.Arrangement(), "asleep") })
	r.cap.MoveTo(geom.Point{X: 900, Y: 0})
	r.cap.Move(0, -5)
	r.cap.MoveTo(geom.Point{X: 1919, Y: 540})
	r.cap.Move(5, 0)
	r.waitFor(t, "move")
}
