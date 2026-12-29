package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"strings"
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
	Name            string
	Listen          string
	Secret          []byte
	EdgeDelay       time.Duration
	SwitchWhileHeld bool
	LockHotkey      config.Hotkey
	HomeHotkey      config.Hotkey
	Version         string
	Log             *slog.Logger

	Advertise bool

	Capture platform.Capture

	OnLayout func(map[string]map[string]string)
}

type Server struct {
	opts   Options
	layout *layout.Layout
	cap    platform.Capture
	log    *slog.Logger

	ln        net.Listener
	events    chan platform.Event
	joins     chan *session
	parts     chan *session
	sized     chan boundsChange
	positions chan positionOf
	arranged  chan *layout.Layout
	over      chan struct{}

	clients map[string]*session
	screens map[string]screen
	active  string
	pos     geom.Point
	held    map[uint8]bool
	keys    map[hid.Usage]bool
	locked  bool

	edgeSide  geom.Side
	edgeSince time.Time

	enteredBy geom.Side
	enteredAt time.Time

	lastDX, lastDY         int32
	sent                   atomic.Uint64
	seenBefore, sentBefore uint64

	connected atomic.Int32
	present   atomic.Value
	where     atomic.Value
}

func New(l *layout.Layout, opts Options) (*Server, error) {
	if opts.Log == nil {
		opts.Log = slog.Default()
	}
	c := opts.Capture
	if c == nil {
		var err error
		if c, err = platform.NewCapture(); err != nil {
			return nil, err
		}
	}

	if f, ok := c.(platform.Announcer); ok {
		f.Explain(func(msg string, args ...any) { opts.Log.Info(msg, args...) })
	}
	s := &Server{
		opts:      opts,
		layout:    l,
		cap:       c,
		log:       opts.Log,
		events:    make(chan platform.Event, 8192),
		joins:     make(chan *session),
		parts:     make(chan *session, 8),
		sized:     make(chan boundsChange, 8),
		positions: make(chan positionOf, 256),
		arranged:  make(chan *layout.Layout, 1),
		over:      make(chan struct{}),
		clients:   map[string]*session{},
		screens:   map[string]screen{},
		active:    opts.Name,
		held:      map[uint8]bool{},
		keys:      map[hid.Usage]bool{},
	}
	s.where.Store(opts.Name)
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
		if a := s.advertise(ln); a != nil {
			defer a.Close()
		}
	}

	go s.accept(ctx, ln)
	go s.loop(ctx)

	defer s.cap.Close()
	return s.cap.Run(ctx, s.events)
}

func (s *Server) advertise(ln net.Listener) *mdns.Announcer {
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		return nil
	}
	a, err := mdns.Advertise(mdns.Server{
		Instance: s.opts.Name,
		Port:     addr.Port,
		Text: map[string]string{
			"screen":  s.opts.Name,
			"version": s.opts.Version,
			"screens": strings.Join(s.layout.Names(), ","),
		},
	}, s.log)
	if err != nil {
		s.log.Warn("not advertising on the network", "err", err)
		return nil
	}
	s.log.Info("advertising", "as", a.Server().String(), "service", mdns.Service)
	return a
}

func (s *Server) accept(ctx context.Context, ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			s.log.Warn("accept failed", "err", err)
			continue
		}
		go s.handshake(ctx, conn)
	}
}

func (s *Server) handshake(ctx context.Context, nc net.Conn) {
	log := s.log.With("peer", nc.RemoteAddr().String())
	conn, err := wire.Server(nc, s.opts.Secret)
	if err != nil {
		log.Warn("rejected", "err", err)
		nc.Close()
		return
	}
	hello, err := greet(conn)
	if err != nil {
		log.Warn("rejected", "err", err)
		conn.Close()
		return
	}
	if hello.Name == s.opts.Name {
		log.Warn("rejected", "err", "a machine cannot be its own client")
		conn.Write(wire.Bye{})
		conn.Close()
		return
	}
	if err := conn.Write(wire.Welcome{Server: s.opts.Name}); err != nil {
		conn.Close()
		return
	}
	ses := newSession(conn, hello, s.log)
	go ses.writeLoop()
	go ses.readLoop(s.sized, s.positions)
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
		case l := <-s.arranged:
			s.arrange(l)
		case p := <-s.positions:
			s.wherePointerIs(p)
		case <-ping.C:
			s.sweep()
			s.measure()
		}
	}
}

func (s *Server) end() {
	close(s.over)
	for _, ses := range s.clients {
		ses.close()
	}
}

const grace = 250 * time.Millisecond
