package share

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/clipboard"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

type board struct {
	mu      sync.Mutex
	content clipboard.Content
	changed func()
	written int
}

func (b *board) Watch(_ context.Context, changed func()) { b.changed = changed }

func (b *board) Read() (clipboard.Content, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.content, nil
}

func (b *board) Write(c clipboard.Content) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.content = c
	b.written++
	return nil
}

func (b *board) copies(c clipboard.Content) {
	b.mu.Lock()
	b.content = c
	b.mu.Unlock()
	b.changed()
}

func text(s string) clipboard.Content {
	return clipboard.Content{Formats: []clipboard.Format{{Name: clipboard.Text, Data: []byte(s)}}}
}

func (b *board) text() string {
	c, _ := b.Read()
	if len(c.Formats) == 0 {
		return ""
	}
	return string(c.Formats[0].Data)
}

type desk struct {
	nodes  map[string]*Node
	boards map[string]*board
	inbox  map[string]string
}

func newDesk(t *testing.T, clients ...string) *desk {
	t.Helper()
	t.Parallel()
	d := &desk{map[string]*Node{}, map[string]*board{}, map[string]string{}}
	for _, name := range append([]string{"srv"}, clients...) {
		b := &board{}
		d.boards[name], d.inbox[name] = b, t.TempDir()
		d.nodes[name] = NewNode(Options{
			Name: name, Server: name == "srv", Board: b, Temp: t.TempDir(),
			Rules: Rules{Clipboard: true, Files: true, Folder: d.inbox[name]},
			Log:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		})
		t.Cleanup(d.nodes[name].Close)
	}
	for _, name := range clients {
		mine, theirs := pair(t)
		go d.nodes[name].Serve(mine)
		go d.nodes["srv"].Join(name, theirs)
	}
	until(t, "everybody to be linked", func() bool {
		n := d.nodes["srv"]
		n.mu.Lock()
		defer n.mu.Unlock()
		return len(n.links) == len(clients)
	})
	return d
}

func pair(t *testing.T) (client, server *wire.Conn) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	got := make(chan *wire.Conn, 1)
	go func() {
		nc, err := ln.Accept()
		if err != nil {
			return
		}
		c, _ := wire.Server(nc, []byte("s"))
		got <- c
	}()
	client, err = wire.Dial(ln.Addr().String(), []byte("s"), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	server = <-got
	t.Cleanup(func() { client.Close(); server.Close() })
	return client, server
}

func until(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("waited for %s", what)
}

func write(t *testing.T, path string, body []byte) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func same(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s has %d bytes, want %d and the same ones", path, len(got), len(want))
	}
}

func TestTheClipboardFollowsThePointer(t *testing.T) {
	d := newDesk(t, "note", "tower")
	d.boards["srv"].copies(text("from the server"))
	time.Sleep(3 * settle)
	if got := d.boards["note"].text(); got != "" {
		t.Fatalf("the pointer did not go to note, and it has %q", got)
	}
	d.nodes["srv"].Entered("note")
	until(t, "note to get it", func() bool { return d.boards["note"].text() == "from the server" })
	if got := d.boards["tower"].text(); got != "" {
		t.Errorf("tower has %q", got)
	}

	d.boards["note"].copies(text("from note"))
	time.Sleep(3 * settle)
	d.nodes["srv"].Entered("tower")
	until(t, "tower to get it", func() bool { return d.boards["tower"].text() == "from note" })
	d.nodes["srv"].Entered("srv")
	until(t, "the server to get it", func() bool { return d.boards["srv"].text() == "from note" })

	before := d.boards["note"].written
	d.nodes["srv"].Entered("note")
	time.Sleep(100 * time.Millisecond)
	if d.boards["note"].written != before {
		t.Error("note got back what it copied itself")
	}
}

func TestWhatIsCopiedRightBeforeCrossingArrives(t *testing.T) {
	d := newDesk(t, "note")
	d.nodes["srv"].Entered("note")
	d.boards["note"].copies(text("quick"))
	d.nodes["srv"].Entered("srv")
	until(t, "the server to get it", func() bool { return d.boards["srv"].text() == "quick" })
}

func TestAPausedMachineKeepsItsClipboard(t *testing.T) {
	d := newDesk(t, "note")
	d.nodes["note"].Rest(true)
	d.boards["srv"].copies(text("secret"))
	d.nodes["srv"].Entered("note")
	time.Sleep(4 * settle)
	if got := d.boards["note"].text(); got != "" {
		t.Errorf("note is paused and has %q", got)
	}
	d.boards["note"].copies(text("mine"))
	time.Sleep(4 * settle)
	d.nodes["srv"].Entered("srv")
	time.Sleep(settle)
	if got := d.boards["srv"].text(); got != "secret" {
		t.Errorf("the server has %q", got)
	}
}

func TestCopiedFilesCanBePastedOnTheOtherMachine(t *testing.T) {
	d := newDesk(t, "note", "tower")
	big := bytes.Repeat([]byte("0123456789abcdef"), 200_000)
	from := t.TempDir()
	paths := []string{
		write(t, filepath.Join(from, "report.pdf"), big),
		filepath.Dir(write(t, filepath.Join(from, "photos", "summer", "beach.jpg"), []byte("sand"))),
		write(t, filepath.Join(from, "empty.txt"), nil),
	}
	paths[1] = filepath.Dir(paths[1])
	d.boards["note"].copies(clipboard.Content{Files: paths})
	time.Sleep(3 * settle)
	d.nodes["srv"].Entered("tower")
	until(t, "tower to have the files", func() bool { c, _ := d.boards["tower"].Read(); return len(c.Files) == 3 })
	c, _ := d.boards["tower"].Read()
	byName := map[string]string{}
	for _, p := range c.Files {
		byName[filepath.Base(p)] = p
	}
	same(t, byName["report.pdf"], big)
	same(t, filepath.Join(byName["photos"], "summer", "beach.jpg"), []byte("sand"))
	same(t, byName["empty.txt"], nil)

	d.nodes["srv"].Entered("srv")
	until(t, "the server to have the files", func() bool { c, _ := d.boards["srv"].Read(); return len(c.Files) == 3 })
}

func TestDroppedFilesGoToTheFolder(t *testing.T) {
	d := newDesk(t, "note", "tower")
	path := write(t, filepath.Join(t.TempDir(), "a.txt"), []byte("new"))
	write(t, filepath.Join(d.inbox["tower"], "a.txt"), []byte("old"))
	d.nodes["note"].SendFiles("tower", []string{path})
	until(t, "the file", func() bool {
		all := d.nodes["tower"].Transfers()
		return len(all) == 1 && !all[0].Ended.IsZero()
	})
	same(t, filepath.Join(d.inbox["tower"], "a.txt"), []byte("old"))
	same(t, filepath.Join(d.inbox["tower"], "a (2).txt"), []byte("new"))
	got := d.nodes["tower"].Transfers()[0]
	if got.Err != nil || got.From != "note" || !got.Incoming || got.Paste || got.Share() != 1 {
		t.Errorf("got %+v", got)
	}
	left, _ := os.ReadDir(d.inbox["tower"])
	if len(left) != 2 {
		t.Errorf("something was left behind: %v", left)
	}
}

func TestAMachineThatRefusesFilesSaysSo(t *testing.T) {
	d := newDesk(t, "note")
	d.nodes["note"].Rule(Rules{Clipboard: true})
	d.nodes["srv"].SendFiles("note", []string{write(t, filepath.Join(t.TempDir(), "a.txt"), []byte("new"))})
	until(t, "the refusal", func() bool {
		all := d.nodes["srv"].Transfers()
		return len(all) == 1 && all[0].Err != nil
	})
	if left, _ := os.ReadDir(d.inbox["note"]); len(left) != 0 {
		t.Errorf("note got %v", left)
	}
}

func TestACancelledTransferLeavesNothing(t *testing.T) {
	d := newDesk(t, "note")
	path := filepath.Join(t.TempDir(), "huge")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	f.Truncate(8 << 30)
	f.Close()
	d.nodes["srv"].SendFiles("note", []string{path})
	until(t, "some of it to move", func() bool { all := d.nodes["srv"].Transfers(); return len(all) == 1 && all[0].Moved > 1<<20 })
	d.nodes["srv"].Cancel(d.nodes["srv"].Transfers()[0].ID)
	until(t, "both sides to stop", func() bool {
		return errors.Is(d.nodes["srv"].Transfers()[0].Err, ErrCancelled) && !d.nodes["note"].Transfers()[0].Ended.IsZero()
	})
	if left, _ := os.ReadDir(d.inbox["note"]); len(left) != 0 {
		t.Errorf("note was left with %v", left)
	}
}

func TestDangerousNamesAreRefused(t *testing.T) {
	for _, name := range []string{"", "..", "../up", "/etc/passwd", "a/../../b", `a\b`, "C:evil", "a:stream", "a//b", "a/", "x\x00"} {
		if safe(name) {
			t.Errorf("%q was accepted", name)
		}
	}
	for _, name := range []string{"a.txt", "folder/ação 1.txt", ".hidden"} {
		if !safe(name) {
			t.Errorf("%q was refused", name)
		}
	}
	folder := t.TempDir()
	u, err := unpack(folder, bounds{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	p, err := pack([]item{{Path: "../evil", Size: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = io.Copy(u, io.LimitReader(p, int64(p.head.Len()))); !errors.Is(err, errManifest) {
		t.Errorf("got %v", err)
	}
	u.Close(err)
	if left, _ := os.ReadDir(folder); len(left) != 0 {
		t.Errorf("left %v", left)
	}
}

func TestTooManyFilesForTheClipboard(t *testing.T) {
	path := write(t, filepath.Join(t.TempDir(), "a"), make([]byte, 100))
	if _, _, err := gather([]string{path}, 99); !errors.Is(err, ErrTooBig) {
		t.Errorf("got %v", err)
	}
	if _, size, err := gather([]string{path}, 100); err != nil || size != 100 {
		t.Errorf("got %d %v", size, err)
	}
}

func TestSqueezeAndExpand(t *testing.T) {
	want := []clipboard.Format{{Name: clipboard.Text, Data: []byte(strings.Repeat("ação ", 5000))}, {Name: "PNG", Data: []byte{1, 2, 3}}}
	body, err := squeeze(want)
	if err != nil {
		t.Fatal(err)
	}
	if len(body) > 2000 {
		t.Errorf("%d bytes is not small", len(body))
	}
	got, err := expand(body)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, err %v", got, err)
	}
	for _, bad := range [][]byte{{1, 2, 3}, body[:len(body)/2]} {
		if _, err := expand(bad); err == nil {
			t.Error("want an error")
		}
	}
}

func refusedBy(t *testing.T, within bounds, items ...item) error {
	t.Helper()
	folder := t.TempDir()
	u, err := unpack(folder, within, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	p, err := pack(items)
	if err != nil {
		t.Fatal(err)
	}
	_, err = io.Copy(u, io.LimitReader(p, int64(p.head.Len())))
	u.Close(err)
	if left, _ := os.ReadDir(folder); len(left) != 0 {
		t.Errorf("left %v", left)
	}
	return err
}

func TestWhatArrivesIsWhatWasAnnounced(t *testing.T) {
	two := []item{{Path: "a", Size: 600}, {Path: "b", Size: 600}}
	if err := refusedBy(t, bounds{size: 100, checked: true}, two...); !errors.Is(err, errManifest) {
		t.Errorf("more than what was announced: %v", err)
	}
	if err := refusedBy(t, bounds{size: 1200, checked: true, most: 1000}, two...); !errors.Is(err, ErrTooBig) {
		t.Errorf("more than the clipboard takes: %v", err)
	}
	if err := refusedBy(t, bounds{size: 1 << 60, checked: true}, item{Path: "a", Size: 1 << 60}); !errors.Is(err, ErrNoRoom) {
		t.Errorf("more than the disk has: %v", err)
	}
	if err := refusedBy(t, bounds{}, item{Path: "a", Size: 1 << 62}, item{Path: "b", Size: 1 << 62}, item{Path: "c", Size: 1 << 62}); !errors.Is(err, errManifest) {
		t.Errorf("sizes that do not add up: %v", err)
	}
	many := make([]item, mostItems+1)
	for i := range many {
		many[i] = item{Path: "f" + strings.Repeat("x", i%7) + string(rune('a'+i%26)), Dir: true}
	}
	if err := refusedBy(t, bounds{}, many...); !errors.Is(err, errManifest) {
		t.Errorf("more files than one transfer has: %v", err)
	}
}

func offer(t *testing.T, c *wire.Conn, id uint32, h Header) wire.Answer {
	t.Helper()
	head, err := json.Marshal(h)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Write(wire.Offer{ID: id, Header: head}); err != nil {
		t.Fatal(err)
	}
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		m, err := c.Read()
		if err != nil {
			t.Fatal(err)
		}
		if a, ok := m.(wire.Answer); ok && a.ID == id {
			return a
		}
	}
}

func TestOnlyTheServerAsksForCopiedFiles(t *testing.T) {
	d := newDesk(t)
	path := write(t, filepath.Join(t.TempDir(), "private.txt"), []byte("mine"))
	d.boards["srv"].copies(clipboard.Content{Files: []string{path}})
	until(t, "the server to know its copy", func() bool {
		n := d.nodes["srv"]
		n.mu.Lock()
		defer n.mu.Unlock()
		return len(n.copied) == 1
	})
	mine, theirs := pair(t)
	go d.nodes["srv"].Join("note", theirs)
	if a := offer(t, mine, 1, Header{Kind: fetch, To: "note"}); a.Error == "" {
		t.Error("the server gave its copied files to a machine that asked for them")
	}
	if all := d.nodes["srv"].Transfers(); len(all) != 0 {
		t.Errorf("it started %+v", all)
	}
}

func TestAMachineCannotOpenTransfersWithoutEnd(t *testing.T) {
	d := newDesk(t)
	mine, theirs := pair(t)
	go d.nodes["srv"].Join("note", theirs)
	for id := range uint32(mostOpen) {
		if a := offer(t, mine, id+1, Header{Kind: clipData}); a.Error != "" {
			t.Fatalf("transfer %d: %s", id+1, a.Error)
		}
	}
	if a := offer(t, mine, 1, Header{Kind: clipData}); a.Error == "" {
		t.Error("a number that is in use was taken again")
	}
	if a := offer(t, mine, 99, Header{Kind: clipData}); a.Error == "" {
		t.Error("one more than the limit was taken")
	}
}
