package setup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/layout"
)

type State struct {
	Name      string
	Server    bool
	Desk      *layout.Desk
	Connect   string
	Wanted    string
	Paired    string
	HasSecret bool

	Language  string
	Updates   string
	Counts    *bool
	Clipboard bool
	Files     bool
	Folder    string

	Advertise    bool
	GuardCorners bool
	EdgeDelay    time.Duration
	Hotkeys      config.Hotkeys

	SameCharacters bool
}

func (s State) Discovers() bool { return s.Connect == "" || strings.EqualFold(s.Connect, "auto") }

func Load(path string) (*State, error) {
	cfg, err := loadOrEmpty(path)
	if err != nil {
		return nil, err
	}
	s := &State{
		Name: cfg.ScreenName(), Server: cfg.IsServer(),
		Connect: cfg.Client.Connect, Wanted: cfg.Client.Server, Paired: cfg.Client.Paired,
		Language: cfg.Language, Updates: cfg.UpdateMode(), Counts: cfg.Statistics,
		Clipboard: cfg.Share.SharesClipboard(), Files: cfg.Share.TakesFiles(), Folder: cfg.Share.Folder,
		Advertise: cfg.Server.Advertises(), GuardCorners: cfg.Server.GuardCorners,
		EdgeDelay: cfg.Server.EdgeDelay.Or(0), Hotkeys: cfg.Server.Hotkeys(),
		SameCharacters: cfg.Client.SameCharacters(),
	}
	if _, err = cfg.ResolveSecret(); !s.Server {
		_, err = cfg.ClientSecret()
	}
	s.HasSecret = err == nil
	if s.Desk, err = cfg.Layout(s.Name); err != nil {
		s.Desk = layout.New()
	}
	if !s.Desk.Has(s.Name) {
		s.Desk.Add("", map[string]geom.Rect{s.Name: {}})
	}
	return s, nil
}

func loadOrEmpty(path string) (*config.Config, error) {
	cfg, err := config.Load(path)
	if errors.Is(err, os.ErrNotExist) {
		return &config.Config{}, nil
	}
	return cfg, err
}

var writing sync.Mutex

func Change(path string, change func(*config.Config) error) error {
	writing.Lock()
	defer writing.Unlock()
	cfg, err := loadOrEmpty(path)
	if err != nil {
		return err
	}
	if err := change(cfg); err != nil {
		return err
	}
	if path == "" {
		path = config.Find()
	}
	return cfg.Save(path)
}

func Draw(path string, d *layout.Desk) error {
	return Change(path, func(c *config.Config) error {
		c.Draw(d)
		return nil
	})
}

func Become(path, role string) error {
	return Change(path, func(c *config.Config) error {
		c.Role = role
		if role == config.RoleServer && c.Server.Listen == "" {
			c.Server.Listen = "0.0.0.0:" + config.DefaultPort
		}
		if role == config.RoleClient && c.Client.Connect == "" {
			c.Client.Connect = "auto"
		}
		if _, err := c.ResolveSecret(); err != nil && role == config.RoleServer {
			return c.SaveSecret(config.NewSecret())
		}
		return nil
	})
}

func Remove(path, machine string) error {
	return Change(path, func(c *config.Config) error {
		d, err := c.Layout(c.ScreenName())
		if err != nil {
			return err
		}
		all := d.Clone()
		for _, name := range all.Names() {
			if MachineOf(name, all.Has) == machine {
				d.Remove(name)
			}
		}
		if d.Has(c.ScreenName()) {
			d.Gather(c.ScreenName())
		}
		c.Draw(d)
		return c.Forget(machine)
	})
}

func Use(path, server string) error {
	return Change(path, func(c *config.Config) error {
		keys, err := c.Keys()
		if err != nil {
			return err
		}
		c.Client.Connect, c.Client.Server, c.Client.Paired, c.Client.Last = "auto", server, "", ""
		if keys[server] != "" {
			c.Client.Paired = server
		}
		return nil
	})
}

const answerFile = "statistics-answer"

func TakeAnswer(path string) error {
	file := filepath.Join(filepath.Dir(config.Expand(path)), answerFile)
	body, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	yes := strings.TrimSpace(string(body)) == "yes"
	if err := Change(path, func(c *config.Config) error {
		c.Statistics = &yes
		return nil
	}); err != nil {
		return err
	}
	return os.Remove(file)
}

func MachineOf(screen string, exists func(string) bool) string {
	if i := strings.LastIndex(screen, "-"); i > 0 {
		if n, err := strconv.Atoi(screen[i+1:]); err == nil && n > 1 && exists(screen[:i]) {
			return screen[:i]
		}
	}
	return screen
}

type Tile struct {
	Name     string
	Place    geom.Rect
	Active   bool
	Online   bool
	Paused   bool
	Server   bool
	Monitors []geom.Rect
}

func OfText(text string) []Tile {
	var out []Tile
	for line := range strings.Lines(text) {
		var marks string
		var r geom.Rect
		line = strings.TrimSpace(line)
		if n, err := fmt.Sscanf(line, "%s %d %d %d %d", &marks, &r.X, &r.Y, &r.W, &r.H); n != 5 || err != nil || r.Empty() {
			continue
		}
		parts := strings.SplitN(line, " ", 6)
		if len(parts) < 6 || parts[5] == "" {
			continue
		}
		if marks == "m" {
			if i := slices.IndexFunc(out, func(t Tile) bool { return t.Name == parts[5] }); i >= 0 {
				out[i].Monitors = append(out[i].Monitors, r)
			}
			continue
		}
		has := func(mark string) bool { return strings.Contains(marks, mark) }
		out = append(out, Tile{Name: parts[5], Place: r, Active: has("a"), Online: has("o"), Paused: has("p"), Server: has("s")})
	}
	return out
}
