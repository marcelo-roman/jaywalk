package pair

import (
	"cmp"
	"context"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/finder"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

type Peer struct {
	Name    string
	Version string
	Address string
	Server  bool
}

type Phase uint8

const (
	Idle Phase = iota
	Calling
	Comparing
	Agreed
	Asked
	Trusting
	Added
	Joined
	Refused
	Cancelled
	Failed
)

func (p Phase) Going() bool { return p >= Calling && p <= Trusting }

type State struct {
	Phase Phase
	With  Peer
	Code  string
	Guest bool
	Err   error
}

type Options struct {
	Name    string
	Version string
	Server  bool
	Port    uint16

	Grant  func(machine string) (key string, err error)
	Revoke func(machine string)
	Keep   func(server, key, address string) error
	Asked  func()
	Joined func()
	Free   func() bool

	Log *slog.Logger
}

const (
	patience   = 2 * time.Minute
	mostLinks  = 32
	mostOfOne  = 2
	mostVisits = 8
	visitEvery = 5 * time.Second
	visitLater = 15 * time.Second
	eagerFor   = 10 * time.Minute
	askApart   = 3 * time.Second
	sulkFor    = time.Minute
	nonceSize  = 32
	leastKey   = 32
)

var (
	errCheat    = errors.New("the other machine changed its mind about the code")
	errRefused  = errors.New("refused")
	errDeclined = errors.New("refused here")
	errBusy     = errors.New("too many machines are waiting")
	errSelf     = errors.New("that is this machine")
	ErrTaken    = errors.New("another machine with this name is connected")
)

type Room struct {
	opts Options

	mu      sync.Mutex
	links   []*link
	state   State
	askedAt time.Time
	sulking map[string]time.Time

	answers chan bool
}

func New(opts Options) *Room {
	if opts.Log == nil {
		opts.Log = slog.Default()
	}
	return &Room{opts: opts, sulking: map[string]time.Time{}, answers: make(chan bool, 1)}
}

func (r *Room) Present() []Peer {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []Peer
	for _, l := range slices.Backward(r.links) {
		if !slices.ContainsFunc(out, func(p Peer) bool { return p.Name == l.peer.Name }) {
			out = append(out, l.peer)
		}
	}
	slices.SortFunc(out, func(a, b Peer) int { return cmp.Compare(a.Name, b.Name) })
	return out
}

func (r *Room) State() State {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.state
}

func (r *Room) Answer(yes bool) {
	if phase := r.State().Phase; !phase.Going() || yes && phase != Agreed && phase != Asked {
		return
	}
	select {
	case r.answers <- yes:
	default:
	}
}

func (r *Room) Dismiss() {
	if r.State().Phase.Going() {
		r.Answer(false)
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.state = State{}
}

func (r *Room) begin(s State) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.state.Phase.Going() {
		return false
	}
	select {
	case <-r.answers:
	default:
	}
	r.state = s
	return true
}

func (r *Room) step(p Phase, code string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.state.Phase = p
	r.state.Code = code
}

func (r *Room) finish(p Phase, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.state.Phase, r.state.Code, r.state.Err = p, "", err
}

func (r *Room) open(ctx context.Context, conn *wire.Conn, address string) (*link, error) {
	l := newLink(conn, address)
	conn.Write(wire.Here{Name: r.opts.Name, Version: r.opts.Version, Server: r.opts.Server})
	here, err := next[wire.Here](ctx, l, answerFor, nil)
	switch {
	case err != nil:
	case !wire.UsableName(here.Name):
		err = errName
	case here.Name == r.opts.Name:
		err = errSelf
	default:
		l.peer = Peer{Name: here.Name, Version: here.Version, Address: hostOf(conn), Server: here.Server}
		err = r.enter(l)
	}
	if err != nil {
		l.close()
		return nil, err
	}
	return l, nil
}

func (r *Room) enter(l *link) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.links) >= mostLinks {
		return errBusy
	}
	fromThere := 0
	for _, o := range r.links {
		switch {
		case o.peer.Address == l.peer.Address:
			fromThere++
		case o.peer.Name == l.peer.Name:
			return ErrTaken
		}
	}
	if fromThere >= mostOfOne {
		return errBusy
	}
	r.links = append(r.links, l)
	return nil
}

func (r *Room) serve(ctx context.Context, l *link) {
	text := "a machine is waiting to be added"
	if l.address != "" && !r.opts.Server {
		text = "waiting at a server"
	}
	r.opts.Log.Info(text, "machine", l.peer.Name, "address", l.peer.Address)
	defer func() {
		l.close()
		r.mu.Lock()
		r.links = slices.DeleteFunc(r.links, func(o *link) bool { return o == l })
		r.mu.Unlock()
	}()
	for {
		select {
		case m := <-l.in:
			if invite, ok := m.(wire.Invite); ok {
				r.beAsked(ctx, l, invite)
			}
		case do := <-l.orders:
			do()
		case <-l.gone:
			return
		case <-ctx.Done():
			return
		}
	}
}

func (r *Room) Take(ctx context.Context, conn *wire.Conn) error {
	l, err := r.open(ctx, conn, "")
	if err != nil {
		return err
	}
	r.serve(ctx, l)
	return nil
}

func (r *Room) linkTo(name string) *link {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, l := range slices.Backward(r.links) {
		if l.peer.Name == name {
			return l
		}
	}
	return nil
}

func (r *Room) waitsAt(f finder.Found) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.ContainsFunc(r.links, func(l *link) bool { return l.peer.Name == f.Name || slices.Contains(f.Addrs, l.address) })
}

func (r *Room) Visit(ctx context.Context, servers func(context.Context) []finder.Found, busy func() bool) {
	started := time.Now()
	for {
		wait := visitEvery
		if time.Since(started) > eagerFor {
			wait = visitLater
		}
		if busy() {
			r.leave()
		} else {
			r.visitAll(ctx, servers(ctx))
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func (r *Room) leave() {
	if r.State().Phase.Going() {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, l := range r.links {
		l.close()
	}
}

func (r *Room) visitAll(ctx context.Context, all []finder.Found) {
	for _, f := range all[:min(len(all), mostVisits)] {
		if f.Name == r.opts.Name || r.waitsAt(f) {
			continue
		}
		conn, addr, err := knock(ctx, f.Addrs)
		if err != nil {
			r.opts.Log.Debug("cannot wait at a server", "server", f.Name, "err", err)
			continue
		}
		if l, err := r.open(ctx, conn, addr); err == nil {
			go r.serve(ctx, l)
		}
	}
}

func (r *Room) Invite(ctx context.Context, name string, addrs []string) {
	if !r.begin(State{Phase: Calling, With: Peer{Name: name}}) {
		return
	}
	go func() {
		l := r.linkTo(name)
		if l == nil {
			conn, addr, err := knock(ctx, addrs)
			if err == nil {
				l, err = r.open(ctx, conn, addr)
			}
			if err != nil {
				r.finish(Failed, err)
				return
			}
			go r.serve(ctx, l)
		}
		r.mu.Lock()
		r.state.With = l.peer
		r.mu.Unlock()
		select {
		case l.orders <- func() { r.end(l, r.host(ctx, l), Added) }:
		case <-l.gone:
			r.finish(Failed, ErrGone)
		case <-ctx.Done():
			r.finish(Cancelled, nil)
		}
	}()
}

func (r *Room) end(l *link, err error, done Phase) {
	r.opts.Log.Info("pairing ended", "machine", l.peer.Name, "err", err)
	switch {
	case err == nil:
		r.finish(done, nil)
	case errors.Is(err, errRefused):
		r.finish(Refused, nil)
	case errors.Is(err, errDeclined):
		r.finish(Idle, nil)
	case errors.Is(err, context.Canceled):
		l.conn.Write(wire.Bye{})
		r.finish(Idle, nil)
	case errors.Is(err, errCanceled):
		r.finish(Cancelled, nil)
	default:
		l.conn.Write(wire.Bye{})
		r.finish(Failed, err)
	}
}

func (r *Room) host(ctx context.Context, l *link) error {
	l.forget()
	mine := random()
	l.conn.Write(wire.Invite{Commit: commitTo(mine)})
	theirs, err := next[wire.Nonce](ctx, l, answerFor, r.answers)
	if err != nil {
		return err
	}
	if len(theirs.Value) != nonceSize {
		return errCheat
	}
	l.conn.Write(wire.Nonce{Value: mine})
	code := codeOf(l.conn.Transcript(), mine, theirs.Value)
	r.step(Comparing, code)
	consent, err := next[wire.Consent](ctx, l, patience, r.answers)
	if err != nil {
		return err
	}
	if !consent.Yes {
		return errRefused
	}
	r.step(Agreed, code)
	if yes, err := r.person(ctx, l); err != nil || !yes {
		return cmp.Or(err, context.Canceled)
	}
	key, err := r.opts.Grant(l.peer.Name)
	if err != nil {
		return err
	}
	l.conn.Write(wire.Grant{Key: key, Port: r.opts.Port})
	if _, err := next[wire.Kept](ctx, l, answerFor, nil); err != nil {
		r.opts.Revoke(l.peer.Name)
		return err
	}
	return nil
}

func (r *Room) person(ctx context.Context, l *link) (bool, error) {
	late := time.NewTimer(patience)
	defer late.Stop()
	for {
		select {
		case yes := <-r.answers:
			return yes, nil
		case m := <-l.in:
			if _, bye := m.(wire.Bye); bye {
				return false, errCanceled
			}
		case <-l.gone:
			return false, ErrGone
		case <-late.C:
			return false, ErrLate
		case <-ctx.Done():
			return false, ctx.Err()
		}
	}
}

func (r *Room) mayAsk(l *link) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	if r.state.Phase.Going() || now.Sub(r.askedAt) < askApart || now.Before(r.sulking[l.peer.Address]) {
		return false
	}
	if r.opts.Free != nil && !r.opts.Free() {
		return false
	}
	r.askedAt = now
	return true
}

func (r *Room) beAsked(ctx context.Context, l *link, invite wire.Invite) {
	if !r.mayAsk(l) {
		l.conn.Write(wire.Consent{})
		return
	}
	mine := random()
	l.conn.Write(wire.Nonce{Value: mine})
	theirs, err := next[wire.Nonce](ctx, l, answerFor, nil)
	if err == nil && (len(theirs.Value) != nonceSize || subtle.ConstantTimeCompare(commitTo(theirs.Value), invite.Commit) != 1) {
		err = errCheat
	}
	if err != nil {
		r.opts.Log.Warn("an invitation did not make sense", "machine", l.peer.Name, "err", err)
		l.close()
		return
	}
	code := codeOf(l.conn.Transcript(), theirs.Value, mine)
	if !r.begin(State{Phase: Asked, With: l.peer, Code: code, Guest: true}) {
		l.conn.Write(wire.Consent{})
		return
	}
	if r.opts.Asked != nil {
		r.opts.Asked()
	}
	err = r.guest(ctx, l, code)
	r.end(l, err, Joined)
	if err == nil && r.opts.Joined != nil {
		r.opts.Joined()
	}
}

func (r *Room) guest(ctx context.Context, l *link, code string) error {
	yes, err := r.person(ctx, l)
	if err != nil {
		return err
	}
	l.conn.Write(wire.Consent{Yes: yes})
	if !yes {
		r.mu.Lock()
		r.sulking[l.peer.Address] = time.Now().Add(sulkFor)
		r.mu.Unlock()
		return errDeclined
	}
	r.step(Trusting, code)
	grant, err := next[wire.Grant](ctx, l, patience, r.answers)
	if err != nil {
		return err
	}
	if len(grant.Key) < leastKey {
		return errCheat
	}
	address := l.address
	if address == "" && grant.Port != 0 {
		address = net.JoinHostPort(l.peer.Address, strconv.Itoa(int(grant.Port)))
	}
	if err := r.opts.Keep(l.peer.Name, grant.Key, address); err != nil {
		return err
	}
	return l.conn.Write(wire.Kept{})
}

func random() []byte {
	b := make([]byte, nonceSize)
	rand.Read(b)
	return b
}

func commitTo(nonce []byte) []byte {
	sum := sha256.Sum256(append([]byte("jaywalk pairing commitment"), nonce...))
	return sum[:]
}

func codeOf(transcript, host, guest []byte) string { return digits(transcript, host, guest) }

func digits(parts ...[]byte) string {
	whole := sha256.Sum256(slices.Concat(parts...))
	b, err := hkdf.Expand(sha256.New, whole[:], "jaywalk pairing code", 8)
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%06d", binary.BigEndian.Uint64(b)%1_000_000)
}
