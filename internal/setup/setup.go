package setup

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/layout"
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

func (s State) Joined() bool {
	if len(s.Screens) < 2 {
		return true
	}
	seen := map[string]bool{s.Screens[0].Name: true}
	queue := []Screen{s.Screens[0]}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			if next := s.At(cur.X+d[0], cur.Y+d[1]); next != nil && !seen[next.Name] {
				seen[next.Name] = true
				queue = append(queue, *next)
			}
		}
	}
	return len(seen) == len(s.Screens)
}

func (s *State) Gather() {
	loose := s.Screens
	sort.SliceStable(loose, func(i, j int) bool {
		if loose[i].Y != loose[j].Y {
			return loose[i].Y < loose[j].Y
		}
		return loose[i].X < loose[j].X
	})
	s.Screens = nil
	for _, e := range loose {
		s.Screens = append(s.Screens, e)
		if s.Joined() {
			continue
		}
		s.Screens = s.Screens[:len(s.Screens)-1]
		s.Screens = append(s.Screens, s.beside(e))
	}
}

func (s *State) beside(e Screen) Screen {
	best, distance := e, Cols*Cols+Rows*Rows
	for y := range Rows {
		for x := range Cols {
			if s.At(x, y) != nil {
				continue
			}
			d := (x-e.X)*(x-e.X) + (y-e.Y)*(y-e.Y)
			next := State{Screens: append(slices.Clone(s.Screens), Screen{e.Name, x, y})}
			if d < distance && next.Joined() {
				best, distance = Screen{e.Name, x, y}, d
			}
		}
	}
	return best
}

func Center(screens []Screen) []Screen {
	if len(screens) == 0 {
		return screens
	}
	minX, minY, maxX, maxY := screens[0].X, screens[0].Y, screens[0].X, screens[0].Y
	for _, e := range screens {
		minX, maxX = min(minX, e.X), max(maxX, e.X)
		minY, maxY = min(minY, e.Y), max(maxY, e.Y)
	}
	dx := max(0, (Cols-(maxX-minX+1))/2) - minX
	dy := max(0, (Rows-(maxY-minY+1))/2) - minY
	out := make([]Screen, len(screens))
	for i, e := range screens {
		out[i] = Screen{Name: e.Name, X: e.X + dx, Y: e.Y + dy}
	}
	return out
}

func SameArrangement(a, b []Screen) bool {
	return reflect.DeepEqual(links(a), links(b))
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

	out := make([]Screen, 0, len(at))
	for _, n := range l.Names() {
		out = append(out, Screen{Name: n, X: at[n][0], Y: at[n][1]})
	}
	return Center(out)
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
