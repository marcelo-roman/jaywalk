package server_test

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/client"
	"github.com/marcelo-roman/jaywalk/internal/layout"
	"github.com/marcelo-roman/jaywalk/internal/platform/fake"
	"github.com/marcelo-roman/jaywalk/internal/server"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

type lobby chan *wire.Conn

func (l lobby) Take(_ context.Context, conn *wire.Conn) error {
	l <- conn
	return nil
}

func guarded(t *testing.T, door server.Door) (*server.Server, lobby) {
	t.Helper()
	t.Parallel()
	in := make(lobby, 1)
	srv, err := server.New(layout.New(), server.Options{Name: "srv", Listen: "127.0.0.1:0", Door: door, Lobby: in, Capture: fake.NewCapture(serverDesktop)})
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.Listen(); err != nil {
		t.Fatal(err)
	}
	go srv.Serve(t.Context())
	return srv, in
}

func visitor(t *testing.T, srv *server.Server, name, secret string) *client.Client {
	t.Helper()
	c, err := client.New(client.Options{Name: name, Connect: srv.Addr(), Secret: []byte(secret), Reconnect: 20 * time.Millisecond, Injector: fake.NewInjector(clientDesktop)})
	if err != nil {
		t.Fatal(err)
	}
	go c.Run(t.Context())
	return c
}

func problemOf(t *testing.T, c *client.Client, want client.Problem) {
	t.Helper()
	waitUntil(t, "another problem was expected", func() bool { return c.Problem() == want })
}

const (
	noteKey    = "the key of the notebook, as long as a key is"
	macKey     = "the key of the mac, which is just as long"
	anotherKey = "another key, made when it was added again"
)

func keysOf(note string) server.Door {
	return server.Door{Secret: []byte("shared"), Keys: map[string]string{"note": note, "mac": macKey}, Removed: []string{"old"}}
}

func TestEachMachineEntersWithItsOwnKey(t *testing.T) {
	srv, _ := guarded(t, keysOf(noteKey))
	visitor(t, srv, "note", noteKey)
	visitor(t, srv, "by-hand", "shared")
	for _, name := range []string{"note", "by-hand"} {
		waitUntil(t, name+" never joined", func() bool { return srv.Connected(name) })
	}
}

func TestNobodyEntersWithTheKeyOfAnother(t *testing.T) {
	srv, _ := guarded(t, keysOf(noteKey))
	problemOf(t, visitor(t, srv, "note", macKey), client.WrongSecret)
	problemOf(t, visitor(t, srv, "mac", "shared"), client.WrongSecret)
	problemOf(t, visitor(t, srv, "old", "shared"), client.Removed)
	if got := srv.Members(); len(got) != 0 {
		t.Errorf("got in: %+v", got)
	}
}

func TestAMachineThatIsRemovedLeavesAtOnce(t *testing.T) {
	srv, _ := guarded(t, keysOf(noteKey))
	c := visitor(t, srv, "note", noteKey)
	waitUntil(t, "note never joined", func() bool { return srv.Connected("note") })
	srv.Guard(server.Door{Secret: []byte("shared"), Removed: []string{"note"}})
	problemOf(t, c, client.Removed)
	waitUntil(t, "note is still here", func() bool { return !srv.Connected("note") })

	srv.Guard(keysOf(anotherKey))
	visitor(t, srv, "note", anotherKey)
	waitUntil(t, "note cannot come back", func() bool { return srv.Connected("note") })
}

func TestAStrangerOnlyReachesTheLobby(t *testing.T) {
	srv, in := guarded(t, keysOf(noteKey))
	conn, err := wire.Knock(srv.Addr(), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	select {
	case other := <-in:
		other.Close()
	case <-time.After(5 * time.Second):
		t.Fatal("nobody in the lobby")
	}
	conn.Write(wire.Hello{Name: "note", W: 1, H: 1})
	if got := srv.Members(); len(got) != 0 {
		t.Errorf("got in: %+v", got)
	}
}

func TestANameThatCannotBeShownIsRefused(t *testing.T) {
	srv, _ := guarded(t, server.Door{Secret: []byte("shared")})
	conn, err := wire.Dial(srv.Addr(), []byte("shared"), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.Write(wire.Hello{Name: "two\nlines", W: 1, H: 1})
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	if m, err := conn.Read(); err == nil {
		t.Errorf("it was let in: %v", m)
	}
}

func TestAKeyThatIsTooShortOpensNothing(t *testing.T) {
	srv, _ := guarded(t, server.Door{Secret: []byte("shared"), Keys: map[string]string{"note": "short", "mac": ""}})
	problemOf(t, visitor(t, srv, "note", "short"), client.WrongSecret)
	problemOf(t, visitor(t, srv, "note", "shared"), client.WrongSecret)
	if got := srv.Members(); len(got) != 0 {
		t.Errorf("got in: %+v", got)
	}
}

func TestANameThatReadsAsAMonitorOfAnotherIsRefused(t *testing.T) {
	srv, _ := guarded(t, server.Door{Secret: []byte("shared"), Keys: map[string]string{"note": noteKey}})
	visitor(t, srv, "laptop", "shared")
	waitUntil(t, "laptop never joined", func() bool { return srv.Connected("laptop") })
	for _, name := range []string{"laptop-2", "note-3"} {
		c := visitor(t, srv, name, "shared")
		problemOf(t, c, client.NameClash)
	}
	visitor(t, srv, "office-2", "shared")
	waitUntil(t, "office-2 never joined", func() bool { return srv.Connected("office-2") })
	c := visitor(t, srv, "office", "shared")
	problemOf(t, c, client.NameClash)
	if srv.Connected("laptop-2") || srv.Connected("note-3") || srv.Connected("office") {
		t.Errorf("got in: %+v", srv.Members())
	}
}

func TestConnectionsThatSayNothingAreNotKeptWithoutLimit(t *testing.T) {
	srv, _ := guarded(t, server.Door{Secret: []byte("shared")})
	for range 200 {
		nc, err := net.Dial("tcp", srv.Addr())
		if err != nil {
			t.Fatal(err)
		}
		defer nc.Close()
	}
	silent, err := net.Dial("tcp", srv.Addr())
	if err != nil {
		t.Fatal(err)
	}
	defer silent.Close()
	silent.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := silent.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Errorf("one connection too many was kept waiting: %v", err)
	}
}
