// Package server owns the real keyboard and mouse and decides which screen
// they are pointing at.
package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"flit/internal/config"
	"flit/internal/geom"
	"flit/internal/hid"
	"flit/internal/layout"
	"flit/internal/mdns"
	"flit/internal/platform"
	"flit/internal/wire"
)

// Options is everything the server needs that is not the layout itself.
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

	// Advertise puts the server on the network under _flit._tcp, so a client
	// finds it without being told an address.
	Advertise bool

	// Capture reads the local input. Leave it nil for the real one.
	Capture platform.Capture

	// OnLayout is called when a machine nobody had heard of turns up and is
	// given a place, so the arrangement can be written down.
	OnLayout func(map[string]map[string]string)
}

// Server watches the local input and forwards it to whichever client screen
// the pointer has walked onto.
type Server struct {
	opts   Options
	layout *layout.Layout
	cap    platform.Capture
	log    *slog.Logger

	ln       net.Listener
	events   chan platform.Event
	joins    chan *session
	parts    chan *session
	sized    chan boundsChange
	posicoes chan posicaoDe

	// State below belongs to loop and is touched by nothing else.
	clients map[string]*session
	telas   map[string]tela
	active  string
	pos     geom.Point
	held    map[uint8]bool
	keys    map[hid.Usage]bool
	locked  bool

	edgeSide  geom.Side
	edgeSince time.Time

	entrouPor geom.Side
	entrouEm  time.Time

	ultimoDX, ultimoDY         int32
	enviados                   atomic.Uint64
	vistosAntes, enviadosAntes uint64

	conectados atomic.Int32
	presentes  atomic.Value
}

// Conectadas lists the screens answering right now, so a window can show which
// boxes are real and which are only remembered.
func (s *Server) Conectadas() []string {
	if v, ok := s.presentes.Load().([]string); ok {
		return v
	}
	return nil
}

func (s *Server) anotarPresentes() {
	nomes := make([]string, 0, len(s.clients)+1)
	nomes = append(nomes, s.opts.Name)
	for n := range s.clients {
		nomes = append(nomes, n)
	}
	sort.Strings(nomes)
	s.presentes.Store(nomes)
}

// Status is a line about what the server is doing, for the window to show.
func (s *Server) Status() string {
	n := s.conectados.Load()
	switch n {
	case 0:
		return "esperando telas na rede"
	case 1:
		return "1 tela conectada"
	}
	return fmt.Sprintf("%d telas conectadas", n)
}

// New prepares a server. The capture is opened here so a missing permission is
// reported before anything else happens.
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
	// A captura decide coisas antes de existir alguem para registra-las.
	if f, ok := c.(platform.Falante); ok {
		f.Explique(func(msg string, args ...any) { opts.Log.Info(msg, args...) })
	}
	s := &Server{
		opts:     opts,
		layout:   l,
		cap:      c,
		log:      opts.Log,
		events:   make(chan platform.Event, 8192),
		joins:    make(chan *session),
		parts:    make(chan *session, 8),
		sized:    make(chan boundsChange, 8),
		posicoes: make(chan posicaoDe, 256),
		clients:  map[string]*session{},
		telas:    map[string]tela{},
		active:   opts.Name,
		held:     map[uint8]bool{},
		keys:     map[hid.Usage]bool{},
	}
	return s, nil
}

// Run listens and serves until ctx is done.
func (s *Server) Run(ctx context.Context) error {
	if err := s.Listen(); err != nil {
		return err
	}
	return s.Serve(ctx)
}

// Listen opens the socket, so a port that is already taken is reported before
// the input hooks go in.
func (s *Server) Listen() error {
	ln, err := net.Listen("tcp", s.opts.Listen)
	if err != nil {
		return err
	}
	s.ln = ln
	return nil
}

// Addr is the address the server is listening on.
func (s *Server) Addr() string {
	if s.ln != nil {
		return s.ln.Addr().String()
	}
	return s.opts.Listen
}

// Serve runs until ctx is done. Listen must have been called first.
func (s *Server) Serve(ctx context.Context) error {
	ln := s.ln
	if ln == nil {
		return fmt.Errorf("server: Listen was not called")
	}
	defer ln.Close()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	s.log.Info("flit server up",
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

// advertise tells the network where this server is. Failing at it is not
// worth stopping for: a client can always be given the address by hand.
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
	go ses.readLoop(s.sized, s.posicoes)
	select {
	case s.joins <- ses:
	case <-ctx.Done():
		ses.close()
	}
}

func (s *Server) loop(ctx context.Context) {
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
		case p := <-s.posicoes:
			s.ondeEstaOPonteiro(p)
		case <-ping.C:
			s.sweep()
			s.medir()
		}
	}
}

func (s *Server) join(ses *session) {
	if old, ok := s.clients[ses.name]; ok && old != ses {
		s.log.Info("substituindo uma conexão anterior", "screen", ses.name)
		if t, existe := s.telas[s.active]; existe && t.maquina == ses.name {
			s.goHome()
		}
		old.close()
	}
	s.clients[ses.name] = ses
	s.conectados.Store(int32(len(s.clients)))
	s.anotarPresentes()

	// Cada monitor da maquina vira uma tela, e cada uma ganha um lugar livre
	// ao lado desta. Ninguem digita nome de maquina nem de monitor.
	mudou := false
	for nome, area := range telasDe(ses) {
		s.telas[nome] = tela{maquina: ses.name, area: area}
		if s.layout.Has(nome) {
			continue
		}
		side, ok := s.layout.Free(s.opts.Name)
		if !ok {
			s.log.Warn("não sobrou lugar para uma tela nova", "screen", nome)
			continue
		}
		s.layout.Link(s.opts.Name, side, nome)
		s.layout.Mirror()
		s.log.Info("tela nova tomou um lugar", "screen", nome, "side", side)
		mudou = true
	}
	s.log.Info("client joined", "screen", ses.name,
		"desktop", fmt.Sprintf("%dx%d", ses.bounds.W, ses.bounds.H),
		"monitores", len(ses.monitores),
		"from", ses.conn.RemoteAddr().String())
	if mudou && s.opts.OnLayout != nil {
		go s.opts.OnLayout(s.layout.Config())
	}
	s.contarArranjo()

	go func() {
		<-ses.done
		s.parts <- ses
	}()
}

func (s *Server) part(ses *session) {
	if s.clients[ses.name] != ses {
		return
	}
	delete(s.clients, ses.name)
	s.conectados.Store(int32(len(s.clients)))
	s.anotarPresentes()
	s.log.Info("client left", "screen", ses.name, "dropped", ses.dropped.Load())

	// As telas dela saem do arranjo junto: guardar o lugar de quem foi embora
	// deixa vaga ocupada por fantasma, e a proxima maquina cai no lugar errado.
	saiuAtiva := false
	for nome, t := range s.telas {
		if t.maquina != ses.name {
			continue
		}
		if s.active == nome {
			saiuAtiva = true
		}
		delete(s.telas, nome)
		s.layout.Remove(nome)
	}
	if saiuAtiva {
		s.goHome()
	}
	if s.opts.OnLayout != nil {
		go s.opts.OnLayout(s.layout.Config())
	}
	s.contarArranjo()
}

// contarArranjo tells every client how the screens sit, so their windows show
// the same picture this one draws.
func (s *Server) contarArranjo() {
	texto := arranjoEmTexto(s.layout.Config())
	for _, ses := range s.clients {
		ses.send(wire.Layout{Text: texto})
	}
}

func arranjoEmTexto(telas map[string]map[string]string) string {
	nomes := make([]string, 0, len(telas))
	for n := range telas {
		nomes = append(nomes, n)
	}
	sort.Strings(nomes)
	var b strings.Builder
	for _, de := range nomes {
		lados := telas[de]
		chaves := make([]string, 0, len(lados))
		for k := range lados {
			chaves = append(chaves, k)
		}
		sort.Strings(chaves)
		if len(chaves) == 0 {
			fmt.Fprintf(&b, "%s>>\n", de)
			continue
		}
		for _, lado := range chaves {
			fmt.Fprintf(&b, "%s>%s>%s\n", de, lado, lados[lado])
		}
	}
	return b.String()
}

func (s *Server) resize(c boundsChange) {
	if s.clients[c.ses.name] != c.ses {
		return
	}
	c.ses.bounds = c.bounds
	c.ses.monitores = c.monitores
	s.log.Info("a área de trabalho de um cliente mudou", "screen", c.ses.name,
		"desktop", fmt.Sprintf("%dx%d", c.bounds.W, c.bounds.H),
		"monitores", len(c.monitores))
	for nome, area := range telasDe(c.ses) {
		s.telas[nome] = tela{maquina: c.ses.name, area: area}
	}
	if t, ok := s.telas[s.active]; ok && t.maquina == c.ses.name {
		s.pos = t.area.Clamp(s.pos)
	}
}

// sweep drops clients that stopped answering, so a machine that was suspended
// or unplugged does not keep the pointer hostage.
func (s *Server) sweep() {
	for _, ses := range s.clients {
		if ses.stale() {
			s.log.Warn("client stopped answering", "screen", ses.name)
			ses.close()
			continue
		}
		ses.send(wire.Ping{Stamp: uint64(time.Now().UnixNano())})
	}
}

// medir writes down the rhythm of the thing while the pointer is away: what
// the hook handed over, what reached the other screen, and what was thrown
// out. A stutter is either a hook being throttled or a queue overflowing, and
// these three numbers say which.
func (s *Server) medir() {
	if s.atHome() {
		s.vistosAntes, s.enviadosAntes = 0, 0
		return
	}
	contado, ok := s.cap.(platform.Contado)
	if !ok {
		return
	}
	vistos, descartados := contado.Vistos(), contado.Dropped()
	enviados := s.enviados.Load()
	if s.vistosAntes > 0 {
		segundos := pingEvery.Seconds()
		s.log.Debug("ritmo",
			"gancho/s", float64(vistos-s.vistosAntes)/segundos,
			"enviados/s", float64(enviados-s.enviadosAntes)/segundos,
			"descartados", descartados,
			"na_fila", s.filaAtiva())
	}
	s.vistosAntes, s.enviadosAntes = vistos, enviados
}

func (s *Server) filaAtiva() int {
	if ses, ok := s.clients[s.active]; ok {
		return len(ses.out)
	}
	return 0
}

// tela e uma superficie que pode receber o ponteiro: uma maquina com dois
// monitores oferece duas, e o arranjo decide qual delas fica ao lado de quem.
type tela struct {
	maquina string
	area    geom.Rect
}

// telasDe names what a machine offers. Um monitor so leva o nome da maquina;
// varios levam o nome com o numero, para poderem ser arrastados separados.
func telasDe(ses *session) map[string]geom.Rect {
	out := map[string]geom.Rect{}
	if len(ses.monitores) <= 1 {
		out[ses.name] = ses.bounds
		return out
	}
	for i, m := range ses.monitores {
		out[fmt.Sprintf("%s-%d", ses.name, i+1)] = m
	}
	return out
}

func (s *Server) atHome() bool { return s.active == s.opts.Name }

// sessaoDe finds who answers for a screen.
func (s *Server) sessaoDe(nome string) *session {
	t, ok := s.telas[nome]
	if !ok {
		return nil
	}
	return s.clients[t.maquina]
}

func (s *Server) activeBounds() geom.Rect { return s.boundsOf(s.active) }

func (s *Server) handle(e platform.Event) {
	switch e.Kind {
	case platform.KeyStroke:
		s.onKey(e)
	case platform.MouseButton:
		if e.Down {
			s.held[e.Button] = true
		} else {
			delete(s.held, e.Button)
		}
		if !s.atHome() {
			s.toActive(wire.Button{Button: e.Button, Down: e.Down})
		}
	case platform.MouseWheel:
		if !s.atHome() {
			s.toActive(wire.Wheel{DX: e.WheelX, DY: e.WheelY})
		}
	case platform.MouseMove:
		s.onMove(e)
	}
}

func (s *Server) onKey(e platform.Event) {
	if e.Down {
		s.keys[e.Usage] = true
	} else {
		delete(s.keys, e.Usage)
	}
	if e.Down && s.hotkey(s.opts.HomeHotkey) {
		if !s.atHome() {
			s.log.Info("hotkey: pointer called home")
			s.goHome()
		}
		return
	}
	if e.Down && s.hotkey(s.opts.LockHotkey) {
		s.locked = !s.locked
		s.log.Info("hotkey: lock toggled", "locked", s.locked, "screen", s.active)
		return
	}
	if !s.atHome() {
		s.toActive(wire.Key{Usage: e.Usage, Down: e.Down, Mods: s.mods()})
	}
}

// hotkey reports whether the keys held down are exactly the combination, with
// left and right modifiers counting as the same key.
func (s *Server) hotkey(h config.Hotkey) bool {
	if len(h) == 0 {
		return false
	}
	held := map[hid.Usage]bool{}
	for u := range s.keys {
		held[normalizeSide(u)] = true
	}
	if len(held) != len(h) {
		return false
	}
	for _, u := range h {
		if !held[normalizeSide(u)] {
			return false
		}
	}
	return true
}

func normalizeSide(u hid.Usage) hid.Usage {
	if u >= hid.RightCtrl && u <= hid.RightMeta {
		return u - 4
	}
	return u
}

func (s *Server) mods() hid.Modifier {
	var m hid.Modifier
	for u := range s.keys {
		m |= hid.ModifierOf(u)
	}
	return m
}

// carencia is how long a screen keeps the pointer after it arrives. Without
// it, the hand that pushed the pointer across is still moving when the first
// wobble sends it back, and it never really leaves the boundary.
const carencia = 250 * time.Millisecond

func (s *Server) onMove(e platform.Event) {
	if s.atHome() {
		s.moveAtHome(e)
		return
	}
	// O movimento vai como movimento: a outra maquina aplica a velocidade de
	// ponteiro dela, e conta de volta onde ele parou.
	s.ultimoDX, s.ultimoDY = e.DX, e.DY
	s.toActive(wire.MouseRel{DX: e.DX, DY: e.DY})
}

// ondeEstaOPonteiro takes the position the client reports and decides whether
// the pointer has arrived at an edge. The client's own pointer keeps it inside
// its desktop, so a screen is left by pressing against the edge, not by going
// past it.
func (s *Server) ondeEstaOPonteiro(p posicaoDe) {
	if s.atHome() || s.sessaoDe(s.active) != p.ses {
		return
	}
	s.pos = p.at
	b := s.activeBounds()
	side := touchedEdge(b, p.at, s.ultimoDX, s.ultimoDY)
	if side == geom.NoSide || !s.mayCross() || s.acabouDeEntrar(side) {
		return
	}
	next, ok := s.layout.Neighbor(s.active, side)
	if !ok || !s.reachable(next) {
		return
	}
	s.crossTo(next, geom.Entry(b, p.at, side, s.boundsOf(next)), side.Opposite())
}

func (s *Server) moveAtHome(e platform.Event) {
	b := s.cap.Bounds()
	p := e.Pos
	side := touchedEdge(b, p, e.DX, e.DY)
	if side == geom.NoSide || !s.mayCross() {
		s.edgeSide = geom.NoSide
		return
	}
	next, ok := s.layout.Neighbor(s.opts.Name, side)
	if !ok || !s.reachable(next) {
		s.edgeSide = geom.NoSide
		return
	}
	if !s.dwelled(side) {
		return
	}
	s.crossTo(next, geom.Entry(b, p, side, s.boundsOf(next)), side.Opposite())
}

// acabouDeEntrar reports whether the pointer would be leaving through the very
// edge it came in by, moments after arriving.
func (s *Server) acabouDeEntrar(side geom.Side) bool {
	return side == s.entrouPor && time.Since(s.entrouEm) < carencia
}

// dwelled makes the pointer rest against the edge for edge_delay before it
// crosses, so a fast flick across a wide desktop does not leave the screen.
func (s *Server) dwelled(side geom.Side) bool {
	if s.opts.EdgeDelay <= 0 {
		return true
	}
	if s.edgeSide != side {
		s.edgeSide, s.edgeSince = side, time.Now()
		return false
	}
	return time.Since(s.edgeSince) >= s.opts.EdgeDelay
}

// mayCross keeps the pointer where it is while a button is held, so dragging
// does not fling a window onto another machine, and while the user locked it.
func (s *Server) mayCross() bool {
	if s.locked {
		return false
	}
	return s.opts.SwitchWhileHeld || len(s.held) == 0
}

func (s *Server) reachable(name string) bool {
	if name == s.opts.Name {
		return true
	}
	return s.sessaoDe(name) != nil
}

func (s *Server) boundsOf(name string) geom.Rect {
	if name == s.opts.Name {
		return s.cap.Bounds()
	}
	if t, ok := s.telas[name]; ok {
		return t.area
	}
	return s.cap.Bounds()
}

// touchedEdge reports the edge the pointer is pressed against and moving into.
func touchedEdge(b geom.Rect, p geom.Point, dx, dy int32) geom.Side {
	switch {
	case p.X <= b.X && dx < 0:
		return geom.Left
	case p.X >= b.Right()-1 && dx > 0:
		return geom.Right
	case p.Y <= b.Y && dy < 0:
		return geom.Up
	case p.Y >= b.Bottom()-1 && dy > 0:
		return geom.Down
	}
	return geom.NoSide
}

// crossTo hands the pointer to another screen, which may be this one.
func (s *Server) crossTo(name string, at geom.Point, entradaPor geom.Side) {
	if name == s.active {
		return
	}
	s.entrouPor, s.entrouEm = entradaPor, time.Now()
	from := s.active
	if prev := s.sessaoDe(from); prev != nil {
		// Leaving is enough: the client releases what it holds on its own.
		prev.send(wire.Leave{})
	}
	s.edgeSide = geom.NoSide

	if name == s.opts.Name {
		s.active = name
		s.cap.Grab(false)
		s.cap.Warp(at)
		s.pos = at
		s.log.Info("pointer came home", "from", from, "at", at)
		return
	}

	ses := s.sessaoDe(name)
	if ses == nil {
		return
	}
	if from == s.opts.Name {
		s.cap.Grab(true)
	}
	s.active = name
	s.pos = at
	area := s.boundsOf(name)
	ses.send(wire.Enter{
		X: at.X, Y: at.Y,
		AreaX: area.X, AreaY: area.Y, AreaW: area.W, AreaH: area.H,
	})
	s.replayHeld(ses)
	s.log.Info("pointer crossed", "from", from, "to", name, "at", at)
}

// replayHeld presses on the new screen whatever the user is already holding,
// so crossing with a modifier down keeps that modifier down.
func (s *Server) replayHeld(ses *session) {
	mods := s.mods()
	for u := range s.keys {
		if hid.IsModifier(u) {
			ses.send(wire.Key{Usage: u, Down: true, Mods: mods})
		}
	}
	for b := range s.held {
		ses.send(wire.Button{Button: b, Down: true})
	}
}

// goHome pulls the pointer back to the server, the way out of a client that
// died or of a layout mistake.
func (s *Server) goHome() {
	if s.atHome() {
		return
	}
	b := s.cap.Bounds()
	at := geom.Entry(s.activeBounds(), s.pos, geom.NoSide, b)
	s.crossTo(s.opts.Name, at, geom.NoSide)
}

func (s *Server) toActive(m wire.Message) {
	if ses := s.sessaoDe(s.active); ses != nil {
		s.enviados.Add(1)
		ses.send(m)
	}
}
