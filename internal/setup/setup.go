// Package setup reads and writes what the configuration window edits: who this
// machine is, what it does, and where the other screens sit around it.
package setup

import (
	"fmt"
	"strings"

	"flit/internal/config"
	"flit/internal/geom"
	"flit/internal/layout"
)

// Cols and Rows are the size of the board the screens are dragged onto. Big
// enough for any desk, small enough to stay readable.
const (
	Cols = 5
	Rows = 3
)

// Screen is one machine and where it sits on the board.
type Screen struct {
	Name string
	X, Y int
}

// State is everything the window edits.
type State struct {
	Name    string
	Role    string // "servidor" ou "cliente"
	Connect string
	Screens []Screen
}

// Server reports whether this machine is the one with the keyboard.
func (s State) Server() bool { return s.Role == "servidor" }

// At finds the screen sitting on a square, if any.
func (s State) At(x, y int) *Screen {
	for i := range s.Screens {
		if s.Screens[i].X == x && s.Screens[i].Y == y {
			return &s.Screens[i]
		}
	}
	return nil
}

// Tem reports whether a screen is already on the board.
func (s State) Tem(name string) bool {
	for _, e := range s.Screens {
		if e.Name == name {
			return true
		}
	}
	return false
}

// Move puts a screen on a square, trading places with whoever was there.
func (s *State) Move(name string, x, y int) {
	var moving *Screen
	for i := range s.Screens {
		if s.Screens[i].Name == name {
			moving = &s.Screens[i]
		}
	}
	if moving == nil {
		return
	}
	if other := s.At(x, y); other != nil && other.Name != name {
		other.X, other.Y = moving.X, moving.Y
	}
	moving.X, moving.Y = x, y
}

// Add puts a new screen on the first free square.
func (s *State) Add(name string) bool {
	for _, e := range s.Screens {
		if e.Name == name {
			return false
		}
	}
	for y := 0; y < Rows; y++ {
		for x := 0; x < Cols; x++ {
			if s.At(x, y) == nil {
				s.Screens = append(s.Screens, Screen{Name: name, X: x, Y: y})
				return true
			}
		}
	}
	return false
}

// Remove takes a screen off the board.
func (s *State) Remove(name string) {
	out := s.Screens[:0]
	for _, e := range s.Screens {
		if e.Name != name {
			out = append(out, e)
		}
	}
	s.Screens = out
}

// DoTexto builds a board from the arrangement the server sends, in the form
// "from>side>to" per line. It is how a client shows the same picture without
// keeping a copy of anybody's configuration.
func DoTexto(texto, start string) []Screen {
	l := layout.New()
	for _, linha := range strings.Split(texto, "\n") {
		partes := strings.Split(strings.TrimSpace(linha), ">")
		if len(partes) != 3 || partes[0] == "" {
			continue
		}
		l.Declare(partes[0])
		if partes[1] == "" || partes[2] == "" {
			continue
		}
		if lado, ok := geom.ParseSide(partes[1]); ok {
			l.Link(partes[0], lado, partes[2])
		}
	}
	nomes := l.Names()
	if len(nomes) == 0 {
		return nil
	}
	if start == "" || !l.Has(start) {
		start = nomes[0]
	}
	return arrange(l, start)
}

// Load reads the configuration into something the window can show.
func Load(path string) (*State, error) {
	cfg, err := config.Load(path)
	if err != nil {
		return nil, err
	}
	s := &State{
		Name:    cfg.ScreenName(),
		Role:    "cliente",
		Connect: cfg.Client.Connect,
	}
	if cfg.EhServidor() {
		s.Role = "servidor"
	}
	l, err := cfg.Layout(s.Name)
	if err != nil {
		// A layout that does not add up should still be openable, or the page
		// could never be used to fix it.
		l = layout.New()
		l.Declare(s.Name)
	}
	s.Screens = arrange(l, s.Name)
	return s, nil
}

// arrange walks the links and puts every screen on the board, starting from
// this machine, so an arrangement written by hand comes back as boxes.
func arrange(l *layout.Layout, start string) []Screen {
	step := map[geom.Side][2]int{
		geom.Left: {-1, 0}, geom.Right: {1, 0}, geom.Up: {0, -1}, geom.Down: {0, 1},
	}
	at := map[string][2]int{start: {0, 0}}
	taken := map[[2]int]bool{{0, 0}: true}
	queue := []string{start}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for side, to := range l.Links(cur) {
			if _, seen := at[to]; seen {
				continue
			}
			d := step[side]
			spot := [2]int{at[cur][0] + d[0], at[cur][1] + d[1]}
			for taken[spot] {
				spot[0]++
			}
			at[to], taken[spot] = spot, true
			queue = append(queue, to)
		}
	}
	for _, n := range l.Names() {
		if _, seen := at[n]; seen {
			continue
		}
		spot := [2]int{0, 0}
		for taken[spot] {
			spot[0]++
		}
		at[n], taken[spot] = spot, true
	}

	minX, minY := 0, 0
	for _, p := range at {
		minX = min(minX, p[0])
		minY = min(minY, p[1])
	}
	out := make([]Screen, 0, len(at))
	for _, n := range l.Names() {
		p := at[n]
		out = append(out, Screen{Name: n, X: p[0] - minX, Y: p[1] - minY})
	}
	return out
}

// Save writes the window back to the configuration file.
func Save(path string, s State) error {
	if s.Name == "" {
		return fmt.Errorf("esta máquina precisa de um nome")
	}
	cfg, err := config.Load(path)
	if err != nil {
		return err
	}
	// O nome nao vai para o arquivo: ele vem da maquina, e um arquivo que o
	// fixasse deixaria de servir para as outras.
	if s.Role == "servidor" {
		// Um servidor pode nascer sozinho: as outras telas se apresentam
		// quando conectam, e e o servidor que lhes da lugar.
		cfg.Server.Screens = links(s.Screens)
		if len(cfg.Server.Screens) == 0 {
			cfg.Server.Screens = map[string]map[string]string{s.Name: {}}
		}
		if cfg.Server.Listen == "" {
			cfg.Server.Listen = "0.0.0.0:" + config.DefaultPort
		}
		if cfg.Server.HomeHotkey == "" {
			cfg.Server.HomeHotkey = "ctrl+alt+f12"
		}
	} else {
		cfg.Server.Screens = nil
		cfg.Client.Connect = s.Connect
	}
	if path == "" {
		path = config.DefaultConfigFile()
	}
	return cfg.Save(path)
}

// links turns the board back into who is beside whom.
func links(screens []Screen) map[string]map[string]string {
	at := map[[2]int]string{}
	for _, s := range screens {
		at[[2]int{s.X, s.Y}] = s.Name
	}
	out := map[string]map[string]string{}
	for _, s := range screens {
		sides := map[string]string{}
		for name, d := range map[string][2]int{
			"left": {-1, 0}, "right": {1, 0}, "up": {0, -1}, "down": {0, 1},
		} {
			if to, ok := at[[2]int{s.X + d[0], s.Y + d[1]}]; ok {
				sides[name] = to
			}
		}
		out[s.Name] = sides
	}
	return out
}
