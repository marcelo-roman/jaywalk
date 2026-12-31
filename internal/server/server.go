package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync/atomic"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/layout"
	"github.com/marcelo-roman/jaywalk/internal/mdns"
	"github.com/marcelo-roman/jaywalk/internal/platform"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

type Options struct {
	Name    string
	Listen  string
	Door    Door
	Rules   Rules
	Version string
	Log     *slog.Logger

	Advertise bool

	Capture platform.Capture
	Hub     Hub
	Lobby   Lobby

	OnLayout func(*layout.Desk)
	Asked    func(machine string)
	Ready    func(machine string, answer wire.Ready)
	Offered  func(screen string, side geom.Side, at geom.Point)
}

type Lobby interface {
	Take(ctx context.Context, conn *wire.Conn) error
}

type Rules struct {
	EdgeDelay       time.Duration
	SwitchWhileHeld bool
	GuardCorners    bool
	LockHotkey      config.Hotkey
	HomeHotkey      config.Hotkey
	PauseHotkey     config.Hotkey
	DoubleTap       bool
	WithCtrl        bool
	Layout          string
	Jumps           []Jump
	Machines        map[string]Treatment
}

type Hub interface {
	Join(machine string, conn *wire.Conn)
	Entered(machine string)
}

type Server struct {
	opts   Options
	layout *layout.Desk
	cap    platform.Capture
	log    *slog.Logger

	monitors func() []geom.Rect

	ln        net.Listener
	events    chan platform.Event
	joins     chan *session
	parts     chan *session
	sized     chan boundsChange
	positions chan positionOf
	orders    chan func()
	over      chan struct{}

	clients map[string]*session
	screens map[string]screen
	active  string
	pos     geom.Point
	held    map[uint8]bool
	keys    map[hid.Usage]bool
	locked  bool

	edgeSide   geom.Side
	edgeSince  time.Time
	edgePushed time.Time

	tapSide geom.Side
	tapAt   time.Time
	tapLeft bool
	tapOpen bool

	offeredAt time.Time
	spare     [4]float64

	enteredBy geom.Side
	enteredAt time.Time

	lastDX, lastDY         int32
	sent                   atomic.Uint64
	seenBefore, sentBefore uint64

	connected atomic.Int32
	members   atomic.Pointer[[]Member]
	where     atomic.Value
	told      atomic.Value
	paused    atomic.Bool
	door      atomic.Pointer[Door]
}

func New(l *layout.Desk, opts Options) (*Server, error) {
	if opts.Log == nil {
		opts.Log = slog.Default()
	}
	c, monitors := opts.Capture, func() []geom.Rect { return nil }
	if c == nil {
		monitors = platform.Monitors
		var err error
		if c, err = platform.NewCapture(); err != nil {
			return nil, err
		}
	}

	if v, ok := c.(platform.Viewer); ok {
		monitors = v.Monitors
	}
	if f, ok := c.(platform.Announcer); ok {
		f.Explain(func(msg string, args ...any) { opts.Log.Info(msg, args...) })
	}
	s := &Server{
		opts:      opts,
		layout:    l,
		cap:       c,
		log:       opts.Log,
		monitors:  monitors,
		events:    make(chan platform.Event, 8192),
		joins:     make(chan *session),
		parts:     make(chan *session, 8),
		sized:     make(chan boundsChange, 8),
		positions: make(chan positionOf, 256),
		orders:    make(chan func(), 16),
		over:      make(chan struct{}),
		clients:   map[string]*session{},
		screens:   map[string]screen{},
		active:    opts.Name,
		held:      map[uint8]bool{},
		keys:      map[hid.Usage]bool{},
	}
	s.where.Store(opts.Name)
	s.door.Store(&opts.Door)
	if !l.Has(opts.Name) {
		l.Add("", map[string]geom.Rect{opts.Name: {}})
	}
	if s.measureDesk() {
		s.keepDesk()
	}
	s.readKeyboard()
	s.told.Store(s.arrangement())
	return s, nil
}

func (s *Server) Run(ctx context.Context) error {
	if err := s.Listen(); err != nil {
		return err
	}
	return s.Serve(ctx)
}

func (s *Server) Listen() error {
	ln, err := net.Listen("tcp", s.opts.Listen)
	if err != nil {
		return err
	}
	s.ln = ln
	return nil
}

func (s *Server) Addr() string {
	if s.ln != nil {
		return s.ln.Addr().String()
	}
	return s.opts.Listen
}

func (s *Server) Serve(ctx context.Context) error {
	ln := s.ln
	if ln == nil {
		return fmt.Errorf("server: Listen was not called")
	}
	defer ln.Close()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	s.log.Info("server up",
		"screen", s.opts.Name,
		"listen", ln.Addr().String(),
		"desktop", fmt.Sprintf("%dx%d", s.cap.Bounds().W, s.cap.Bounds().H),
		"screens", s.layout.Names())

	if s.opts.Advertise {
		defer s.advertise(ctx, ln)()
	}

	go s.accept(ctx, ln)
	go s.loop(ctx)

	defer s.cap.Close()
	return s.cap.Run(ctx, s.events)
}

func (s *Server) advertise(ctx context.Context, ln net.Listener) (stop func()) {
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		return func() {}
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	card := mdns.Server{
		Instance: s.opts.Name,
		Port:     addr.Port,
		Text: map[string]string{
			"screen":  s.opts.Name,
			"version": s.opts.Version,
		},
	}
	go func() {
		defer close(done)
		mdns.Keep(ctx, card, s.log)
	}()
	return func() { cancel(); <-done }
}

func (s *Server) accept(ctx context.Context, ln net.Listener) {
	arriving := make(chan struct{}, mostArriving)
	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			s.log.Warn("accept failed", "err", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(acceptAgain):
			}
			continue
		}
		select {
		case arriving <- struct{}{}:
			go func() {
				s.greet(ctx, conn)
				<-arriving
			}()
		default:
			s.log.Warn("too many machines arriving at once", "peer", conn.RemoteAddr().String())
			conn.Close()
		}
	}
}

func (s *Server) greet(ctx context.Context, nc net.Conn) {
	v, door, ok := s.meet(nc)
	if !ok {
		return
	}
	go s.handshake(ctx, v, door, nc.RemoteAddr().String())
}

func (s *Server) meet(nc net.Conn) (wire.Visitor, *Door, bool) {
	door := s.door.Load()
	v, err := wire.Accept(nc, door.known())
	if err != nil {
		s.log.Warn("rejected", "peer", nc.RemoteAddr().String(), "err", err)
		nc.Close()
		return wire.Visitor{}, nil, false
	}
	return v, door, true
}

func (s *Server) handshake(ctx context.Context, v wire.Visitor, door *Door, peer string) {
	log := s.log.With("peer", peer)
	conn := v.Conn
	if v.Stranger {
		if s.opts.Lobby == nil {
			conn.Close()
		} else if err := s.opts.Lobby.Take(ctx, conn); err != nil {
			log.Info("cannot be added", "err", err)
		}
		return
	}
	name, err := nameOf(v.First)
	if err == nil {
		err = door.lets(name, v.Key)
	}
	if err == nil && name == s.opts.Name {
		err = errors.New("a machine cannot be its own client")
	}
	if other := layout.Clash(name, s.known(door)); err == nil && other != "" {
		err = clash{name, other}
	}
	if err != nil {
		log.Warn("rejected", "machine", name, "err", err)
		var near clash
		switch {
		case errors.Is(err, errRemoved):
			conn.Write(wire.Removed{})
		case errors.As(err, &near):
			conn.Write(wire.Refused{Why: wire.NameClash, With: near.other})
		}
		conn.Close()
		return
	}
	if share, ok := v.First.(wire.Share); ok {
		s.order(func() { s.attach(share, conn) })
		return
	}
	hello := v.First.(wire.Hello)
	ses := newSession(conn, hello, s.log)
	ses.key = v.Key
	if err := conn.Write(wire.Welcome{Server: s.opts.Name, Ticket: ses.ticket}); err != nil {
		conn.Close()
		return
	}
	go ses.writeLoop()
	go ses.readLoop(s)
	select {
	case s.joins <- ses:
	case <-ctx.Done():
		ses.close()
	}
}

func (s *Server) loop(ctx context.Context) {
	defer s.end()
	ping := time.NewTicker(pingEvery)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case e := <-s.events:
			s.handle(e)
		case ses := <-s.joins:
			s.join(ses)
		case ses := <-s.parts:
			s.part(ses)
		case c := <-s.sized:
			s.resize(c)
		case do := <-s.orders:
			do()
		case p := <-s.positions:
			s.wherePointerIs(p)
		case <-ping.C:
			s.sweep()
			s.measure()
			s.followDesktop()
		}
	}
}

func (s *Server) end() {
	close(s.over)
	for _, ses := range s.clients {
		ses.close()
	}
}

const (
	grace     = 250 * time.Millisecond
	tapWithin = 500 * time.Millisecond
)
