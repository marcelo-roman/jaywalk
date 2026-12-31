package share

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/clipboard"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

const (
	PasteLimit = 200 << 20

	settle       = 120 * time.Millisecond
	largestClip  = 64 << 20
	keepPastes   = 3
	keepFinished = 8
)

var (
	ErrNoFiles  = errors.New("it does not take files")
	ErrNotThere = errors.New("it is not connected")
	ErrNoRoom   = errors.New("there is no room for it on the disk")
	errNotAsked = errors.New("only the machine with the mouse and keyboard asks for copied files")
)

type Rules struct {
	Clipboard bool
	Files     bool
	Folder    string
}

type Options struct {
	Name   string
	Server bool
	Rules  Rules
	Board  clipboard.Board
	Temp   string
	Ended  func(Transfer)
	Log    *slog.Logger
}

type Transfer struct {
	ID       int
	From, To string
	Names    []string
	Count    int
	Size     int64
	Moved    int64
	Paste    bool
	Incoming bool
	Started  time.Time
	Ended    time.Time
	Err      error
	Paths    []string
}

func (t Transfer) Share() float64 {
	if t.Size <= 0 {
		return 1
	}
	return min(float64(t.Moved)/float64(t.Size), 1)
}

type clip struct {
	from  string
	stamp uint64
	body  []byte
	head  Header
	paths []string
}

type Node struct {
	opts Options
	log  *slog.Logger
	ctx  context.Context
	stop context.CancelFunc

	mu        sync.Mutex
	rules     Rules
	resting   bool
	links     map[string]*Link
	here      string
	latest    *clip
	stamp     uint64
	given     map[string]uint64
	copied    []string
	late      *time.Timer
	outdate   context.CancelFunc
	transfers []*Transfer
	cancels   map[int]context.CancelFunc
	lastID    int
}

const theServer = ""

func NewNode(opts Options) *Node {
	if opts.Log == nil {
		opts.Log = slog.Default()
	}
	if opts.Temp == "" {
		opts.Temp = filepath.Join(os.TempDir(), "jaywalk")
	}
	n := &Node{
		opts: opts, log: opts.Log, rules: opts.Rules, here: opts.Name,
		links: map[string]*Link{}, given: map[string]uint64{}, cancels: map[int]context.CancelFunc{},
	}
	n.ctx, n.stop = context.WithCancel(context.Background())
	go n.tidy(0)
	if opts.Board != nil {
		opts.Board.Watch(n.ctx, n.noticed)
	}
	return n
}

func (n *Node) Close() {
	n.stop()
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.late != nil {
		n.late.Stop()
	}
}

func (n *Node) Rule(r Rules) {
	n.mu.Lock()
	n.rules = r
	n.mu.Unlock()
}

func (n *Node) Rest(on bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.resting = on
	if !on {
		n.deliver(n.here)
	}
}

func (n *Node) Join(machine string, conn *wire.Conn) {
	l := NewLink(conn, func(h Header) (Sink, error) { return n.take(machine, h) })
	n.mu.Lock()
	n.links[machine] = l
	delete(n.given, machine)
	n.deliver(n.here)
	n.mu.Unlock()
	err := l.Run()
	n.log.Debug("the connection for files ended", "machine", machine, "err", err)
	n.mu.Lock()
	if n.links[machine] == l {
		delete(n.links, machine)
	}
	n.mu.Unlock()
}

func (n *Node) Serve(conn *wire.Conn) { n.Join(theServer, conn) }

func (n *Node) Entered(machine string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.here = machine
	n.deliver(machine)
}

func (n *Node) link(to string) *Link {
	if !n.opts.Server {
		to = theServer
	}
	return n.links[to]
}

func (n *Node) noticed() {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.late != nil {
		n.late.Stop()
	}
	if n.ctx.Err() == nil {
		n.late = time.AfterFunc(settle, n.read)
	}
}

func (n *Node) read() {
	n.mu.Lock()
	on := n.rules.Clipboard && !n.resting
	takesFiles := n.rules.Files
	n.mu.Unlock()
	if !on {
		return
	}
	content, err := n.opts.Board.Read()
	if err != nil {
		n.log.Info("the clipboard could not be read", "err", err)
		return
	}
	c := &clip{from: n.opts.Name, head: Header{Kind: clipData}}
	switch {
	case content.Empty() || len(content.Files) > 0 && !takesFiles:
		return
	case len(content.Files) > 0:
		items, size, err := gather(content.Files, PasteLimit)
		if errors.Is(err, ErrTooBig) {
			size = PasteLimit + 1
		} else if err != nil {
			n.log.Info("the copied files cannot be shared", "err", err)
			return
		}
		c.paths = content.Files
		c.head = Header{Kind: clipFiles, Names: names(content.Files), Count: files(items), Size: size}
	default:
		if c.body, err = squeeze(content.Formats); err != nil || len(c.body) > largestClip {
			n.log.Info("the clipboard is too big to share", "bytes", len(c.body), "err", err)
			return
		}
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	n.copied = c.paths
	if n.opts.Server {
		n.publish(c)
		return
	}
	l := n.link(theServer)
	if l == nil {
		return
	}
	go func() {
		if err := l.Send(n.ctx, c.head, bytes.NewReader(c.body), nil); err != nil {
			n.log.Info("the clipboard did not reach the server", "err", err)
		}
	}()
}

func names(paths []string) []string {
	out := make([]string, 0, 3)
	for _, p := range paths[:min(len(paths), 3)] {
		out = append(out, filepath.Base(p))
	}
	return out
}

func files(items []item) int {
	count := 0
	for _, it := range items {
		if !it.Dir {
			count++
		}
	}
	return count
}

func (n *Node) publish(c *clip) {
	if n.outdate != nil {
		n.outdate()
		n.outdate = nil
	}
	n.stamp++
	c.stamp = n.stamp
	n.latest = c
	n.given[c.from] = c.stamp
	n.deliver(n.here)
}

func (n *Node) deliver(to string) {
	c := n.latest
	if !n.opts.Server || c == nil || n.given[to] == c.stamp || n.resting || !n.rules.Clipboard {
		return
	}
	if to != n.opts.Name && n.links[to] == nil {
		return
	}
	n.given[to] = c.stamp
	ctx, cancel := context.WithCancel(n.ctx)
	before := n.outdate
	n.outdate = func() {
		cancel()
		if before != nil {
			before()
		}
	}
	go func() {
		err := n.hand(ctx, c, to)
		if err == nil || ctx.Err() != nil {
			return
		}
		n.log.Info("the clipboard did not arrive", "machine", to, "err", err)
		n.mu.Lock()
		defer n.mu.Unlock()
		if n.given[to] == c.stamp && !errors.Is(err, ErrTooBig) {
			delete(n.given, to)
		}
	}()
}

func (n *Node) hand(ctx context.Context, c *clip, to string) error {
	n.mu.Lock()
	target, source := n.links[to], n.links[c.from]
	n.mu.Unlock()
	switch {
	case c.head.Kind == clipFiles && c.head.Size > PasteLimit:
		t := n.begin(Transfer{From: c.from, To: to, Names: c.head.Names, Count: c.head.Count, Size: c.head.Size, Paste: true}, nil)
		n.end(t, nil, ErrTooBig)
		return ErrTooBig
	case c.head.Kind == clipFiles && c.from == n.opts.Name:
		return n.push(ctx, to, c.paths, paste)
	case c.head.Kind == clipFiles:
		if source == nil {
			return ErrNotThere
		}
		return source.Send(ctx, Header{Kind: fetch, To: to}, nil, nil)
	case to == n.opts.Name:
		return n.apply(c.body)
	case target == nil:
		return ErrNotThere
	}
	return target.Send(ctx, c.head, bytes.NewReader(c.body), nil)
}

func (n *Node) apply(body []byte) error {
	formats, err := expand(body)
	if err != nil {
		return err
	}
	if n.opts.Board == nil {
		return clipboard.ErrUnsupported
	}
	return n.opts.Board.Write(clipboard.Content{Formats: formats})
}

func (n *Node) SendFiles(to string, paths []string) {
	go func() {
		if err := n.push(n.ctx, to, paths, drop); err != nil {
			n.log.Info("the files were not sent", "to", to, "err", err)
		}
	}()
}

func (n *Node) push(ctx context.Context, to string, paths []string, kind Kind) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	t := n.begin(Transfer{From: n.opts.Name, To: to, Names: names(paths), Count: len(paths), Paste: kind == paste}, cancel)
	err := n.pushAs(ctx, t, to, paths, kind)
	n.end(t, paths, err)
	return err
}

func (n *Node) pushAs(ctx context.Context, t *Transfer, to string, paths []string, kind Kind) error {
	n.mu.Lock()
	l := n.link(to)
	n.mu.Unlock()
	if l == nil {
		return ErrNotThere
	}
	limit := int64(0)
	if kind == paste {
		limit = PasteLimit
	}
	items, size, err := gather(paths, limit)
	if err != nil {
		return err
	}
	n.mu.Lock()
	t.Size, t.Count = size, files(items)
	n.mu.Unlock()
	body, err := pack(items)
	if err != nil {
		return err
	}
	defer body.Close()
	return l.Send(ctx, Header{Kind: kind, From: n.opts.Name, To: to, Names: t.Names, Count: t.Count, Size: size}, body, n.counting(t))
}

func (n *Node) counting(t *Transfer) func(int64) {
	return func(more int64) {
		n.mu.Lock()
		t.Moved += more
		n.mu.Unlock()
	}
}

func (n *Node) take(from string, h Header) (Sink, error) {
	n.mu.Lock()
	rules, resting := n.rules, n.resting
	n.mu.Unlock()
	switch h.Kind {
	case clipData:
		if !rules.Clipboard || resting {
			return ignored{}, nil
		}
		return &collector{done: func(body []byte) error { return n.arrived(from, h, body) }}, nil
	case clipFiles:
		if !rules.Clipboard || resting {
			return ignored{}, nil
		}
		return ignored{done: func() error { return n.arrived(from, h, nil) }}, nil
	case fetch:
		if n.opts.Server {
			return nil, errNotAsked
		}
		n.mu.Lock()
		paths := slices.Clone(n.copied)
		n.mu.Unlock()
		if len(paths) == 0 || !rules.Files || !rules.Clipboard {
			return nil, ErrNoFiles
		}
		go n.push(n.ctx, h.To, paths, paste)
		return ignored{}, nil
	case paste, drop:
		if n.opts.Server {
			h.From = from
		}
		if n.opts.Server && h.To != n.opts.Name {
			return n.relay(h)
		}
		if !rules.Files || resting || h.Kind == paste && (!rules.Clipboard || n.opts.Board == nil) {
			return nil, ErrNoFiles
		}
		return n.receive(h, rules.Folder)
	}
	return nil, fmt.Errorf("%q is not known here", h.Kind)
}

func (n *Node) arrived(from string, h Header, body []byte) error {
	if !n.opts.Server {
		return n.apply(body)
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	n.publish(&clip{from: from, head: h, body: body})
	return nil
}

func (n *Node) receive(h Header, folder string) (Sink, error) {
	if h.Kind == paste {
		if err := os.MkdirAll(n.opts.Temp, 0o700); err != nil {
			return nil, err
		}
		n.tidy(keepPastes)
		var err error
		if folder, err = os.MkdirTemp(n.opts.Temp, "paste-"); err != nil {
			return nil, err
		}
	}
	t := n.begin(Transfer{From: h.From, To: n.opts.Name, Names: h.Names, Count: h.Count, Size: h.Size, Paste: h.Kind == paste, Incoming: true}, nil)
	bounds := bounds{size: h.Size, checked: true}
	if h.Kind == paste {
		bounds.most = PasteLimit
	}
	return unpack(folder, bounds, n.counting(t), func(paths []string, failure error) {
		if failure == nil && h.Kind == paste {
			failure = n.opts.Board.Write(clipboard.Content{Files: paths})
		}
		n.end(t, paths, failure)
	})
}

func (n *Node) relay(h Header) (Sink, error) {
	n.mu.Lock()
	l := n.links[h.To]
	n.mu.Unlock()
	if l == nil || h.To == h.From {
		return nil, ErrNotThere
	}
	r, w := io.Pipe()
	result := make(chan error, 1)
	go func() {
		err := l.Send(n.ctx, h, r, nil)
		if err != nil {
			r.CloseWithError(err)
		}
		r.Close()
		result <- err
	}()
	return &relayed{w: w, result: result}, nil
}

func (n *Node) begin(t Transfer, cancel context.CancelFunc) *Transfer {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.lastID++
	t.ID, t.Started = n.lastID, time.Now()
	if cancel != nil {
		n.cancels[t.ID] = cancel
	}
	kept := &t
	n.transfers = append(n.transfers, kept)
	for len(n.transfers) > keepFinished {
		i := slices.IndexFunc(n.transfers, func(o *Transfer) bool { return !o.Ended.IsZero() })
		if i < 0 {
			break
		}
		n.transfers = slices.Delete(n.transfers, i, i+1)
	}
	return kept
}

func (n *Node) end(t *Transfer, paths []string, err error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	t.Ended, t.Paths, t.Err = time.Now(), paths, err
	delete(n.cancels, t.ID)
	if n.opts.Ended != nil {
		go n.opts.Ended(*t)
	}
	n.log.Info("transfer ended", "from", t.From, "to", t.To, "files", t.Count, "bytes", t.Size, "paste", t.Paste, "took", t.Ended.Sub(t.Started), "err", err)
}

func (n *Node) Transfers() []Transfer {
	n.mu.Lock()
	defer n.mu.Unlock()
	out := make([]Transfer, len(n.transfers))
	for i, t := range n.transfers {
		out[i] = *t
	}
	return out
}

func (n *Node) Cancel(id int) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if cancel := n.cancels[id]; cancel != nil {
		cancel()
	}
}

func (n *Node) tidy(keep int) {
	entries, err := os.ReadDir(n.opts.Temp)
	if err != nil {
		return
	}
	type old struct {
		path string
		at   time.Time
	}
	var all []old
	for _, e := range entries {
		if info, err := e.Info(); err == nil && e.IsDir() && strings.HasPrefix(e.Name(), "paste-") {
			all = append(all, old{filepath.Join(n.opts.Temp, e.Name()), info.ModTime()})
		}
	}
	slices.SortFunc(all, func(a, b old) int { return b.at.Compare(a.at) })
	for _, o := range all[min(keep, len(all)):] {
		os.RemoveAll(o.path)
	}
}

type ignored struct{ done func() error }

func (ignored) Write(b []byte) (int, error) { return len(b), nil }

func (i ignored) Close(failure error) error {
	if failure != nil || i.done == nil {
		return failure
	}
	return i.done()
}

type collector struct {
	body bytes.Buffer
	done func([]byte) error
}

func (c *collector) Write(b []byte) (int, error) {
	if c.body.Len()+len(b) > largestClip {
		return 0, ErrTooBig
	}
	return c.body.Write(b)
}

func (c *collector) Close(failure error) error {
	if failure != nil {
		return failure
	}
	return c.done(c.body.Bytes())
}

type relayed struct {
	w      *io.PipeWriter
	result <-chan error
}

func (r *relayed) Write(b []byte) (int, error) { return r.w.Write(b) }

func (r *relayed) Close(failure error) error {
	r.w.CloseWithError(failure)
	return <-r.result
}
