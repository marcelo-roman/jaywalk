package setup

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/marcelo-roman/pointerdeck/internal/config"
	"github.com/marcelo-roman/pointerdeck/internal/geom"
	"github.com/marcelo-roman/pointerdeck/internal/layout"
)

const (
	Cols = 5
	Rows = 3
)

type Screen struct {
	Name string
	X, Y int
}

type State struct {
	Name    string
	Role    string
	Connect string
	Screens []Screen
}

func (s State) Server() bool { return s.Role == "server" }

func (s State) At(x, y int) *Screen {
	for i := range s.Screens {
		if s.Screens[i].X == x && s.Screens[i].Y == y {
			return &s.Screens[i]
		}
	}
	return nil
}

func (s State) Has(name string) bool {
	for _, e := range s.Screens {
		if e.Name == name {
			return true
		}
	}
	return false
}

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

func (s *State) Remove(name string) {
	out := s.Screens[:0]
	for _, e := range s.Screens {
		if e.Name != name {
			out = append(out, e)
		}
	}
	s.Screens = out
}

func OfText(text, start string) []Screen {
	l := layout.New()
	for _, line := range strings.Split(text, "\n") {
		parts := strings.Split(strings.TrimSpace(line), ">")
		if len(parts) != 3 || parts[0] == "" {
			continue
		}
		l.Declare(parts[0])
		if parts[1] == "" || parts[2] == "" {
			continue
		}
		if side, ok := geom.ParseSide(parts[1]); ok {
			l.Link(parts[0], side, parts[2])
		}
	}
	names := l.Names()
	if len(names) == 0 {
		return nil
	}
	if start == "" || !l.Has(start) {
		start = names[0]
	}
	return arrange(l, start)
}

func Load(path string) (*State, error) {
	cfg, err := config.Load(path)
	if err != nil {
		return nil, err
	}
	s := &State{
		Name:    cfg.ScreenName(),
		Role:    "client",
		Connect: cfg.Client.Connect,
	}
	if cfg.IsServer() {
		s.Role = "server"
	}
	l, err := cfg.Layout(s.Name)
	if err != nil {

		l = layout.New()
		l.Declare(s.Name)
	}
	s.Screens = arrange(l, s.Name)
	return s, nil
}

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

func loadOrEmpty(path string) (*config.Config, error) {
	cfg, err := config.Load(path)
	if err == nil {
		return cfg, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return &config.Config{}, nil
	}
	return nil, err
}

func Save(path string, s State) error {
	if s.Name == "" {
		return fmt.Errorf("this machine needs a name")
	}
	cfg, err := loadOrEmpty(path)
	if err != nil {
		return err
	}

	if s.Role == "server" {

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
