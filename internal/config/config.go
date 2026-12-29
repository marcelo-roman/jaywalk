package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/marcelo-roman/pointerdeck/internal/geom"
	"github.com/marcelo-roman/pointerdeck/internal/hid"
	"github.com/marcelo-roman/pointerdeck/internal/layout"
	"gopkg.in/yaml.v3"
)

type Duration time.Duration

func (d Duration) MarshalYAML() (any, error) { return time.Duration(d).String(), nil }

func (d *Duration) UnmarshalYAML(n *yaml.Node) error {
	var s string
	if err := n.Decode(&s); err != nil {
		return err
	}
	v, err := time.ParseDuration(s)
	if err != nil {
		return fmt.Errorf("%q is not a duration: %w", s, err)
	}
	*d = Duration(v)
	return nil
}

func (d Duration) Or(fallback time.Duration) time.Duration {
	if d == 0 {
		return fallback
	}
	return time.Duration(d)
}

type Config struct {
	dir string `yaml:"-"`

	Name string `yaml:"name,omitempty"`

	LogFile    string `yaml:"log_file,omitempty"`
	Secret     string `yaml:"secret,omitempty"`
	SecretFile string `yaml:"secret_file,omitempty"`

	Server Server `yaml:"server,omitempty"`
	Client Client `yaml:"client,omitempty"`
}

type Server struct {
	Listen          string                       `yaml:"listen,omitempty"`
	EdgeDelay       Duration                     `yaml:"edge_delay,omitempty"`
	SwitchWhileHeld bool                         `yaml:"switch_while_held,omitempty"`
	LockHotkey      string                       `yaml:"lock_hotkey,omitempty"`
	HomeHotkey      string                       `yaml:"home_hotkey,omitempty"`
	Advertise       *bool                        `yaml:"advertise,omitempty"`
	Screens         map[string]map[string]string `yaml:"screens,omitempty"`
}

func (c *Config) IsServer() bool {
	return c.Server.Listen != "" || len(c.Server.Screens) > 0
}

func (s Server) Advertises() bool { return s.Advertise == nil || *s.Advertise }

type Client struct {
	Connect string `yaml:"connect,omitempty"`

	Server    string   `yaml:"server,omitempty"`
	Reconnect Duration `yaml:"reconnect,omitempty"`

	Monitor  int               `yaml:"monitor,omitempty"`
	SwapKeys map[string]string `yaml:"swap_keys,omitempty"`
}

const DefaultPort = "24801"

func Load(path string) (*Config, error) {
	var cfg Config
	if path == "" {
		for _, p := range searchPaths() {
			if _, err := os.Stat(p); err == nil {
				path = p
				break
			}
		}
	}
	if path == "" {
		return &cfg, nil
	}
	b, err := os.ReadFile(Expand(path))
	if err != nil {
		return nil, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	cfg.dir = filepath.Dir(Expand(path))
	return &cfg, nil
}

func searchPaths() []string {
	paths := []string{"pointerdeck.yaml", "pointerdeck.yml"}
	if dir, err := os.UserConfigDir(); err == nil {
		paths = append(paths, filepath.Join(dir, "pointerdeck", "pointerdeck.yaml"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".config", "pointerdeck", "pointerdeck.yaml"))
	}
	return paths
}

func Find() string {
	for _, p := range searchPaths() {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return DefaultConfigFile()
}

func DefaultConfigFile() string {
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "pointerdeck", "pointerdeck.yaml")
	}
	return "pointerdeck.yaml"
}

func DefaultSecretFile() string {
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "pointerdeck", "secret")
	}
	return filepath.Join(".", "pointerdeck.secret")
}

func Expand(path string) string {
	if !strings.HasPrefix(path, "~") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, strings.TrimPrefix(path, "~"))
}

func (c *Config) ResolveSecret() ([]byte, error) {
	if v := os.Getenv("POINTERDECK_SECRET"); v != "" {
		return []byte(strings.TrimSpace(v)), nil
	}
	if c.Secret != "" {
		return []byte(strings.TrimSpace(c.Secret)), nil
	}
	path := c.SecretFile
	if path == "" {
		path = DefaultSecretFile()
	}
	path = c.beside(path)
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("no shared secret: expected to find it at %s", path)
		}
		return nil, err
	}
	b = bytes.TrimSpace(b)
	if len(b) == 0 {
		return nil, fmt.Errorf("%s is empty", Expand(path))
	}
	return b, nil
}

func (c *Config) Save(path string) error {
	body, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	header := "# Written by Pointerdeck. Editing it by hand still works.\n\n"
	path = Expand(path)
	if dir := filepath.Dir(path); dir != "" {
		os.MkdirAll(dir, 0o700)
	}
	return os.WriteFile(path, append([]byte(header), body...), 0o600)
}

func (c *Config) beside(path string) string {
	path = Expand(path)
	if filepath.IsAbs(path) || c.dir == "" {
		return path
	}
	return filepath.Join(c.dir, path)
}

func (c *Config) LogPath() string {
	if c.LogFile != "" {
		return c.beside(c.LogFile)
	}
	name := "pointerdeck-" + c.ScreenName() + ".log"
	if c.dir != "" {
		return filepath.Join(c.dir, name)
	}
	return name
}

func (c *Config) ScreenName() string {
	if c.Name != "" {
		return c.Name
	}
	if h, err := os.Hostname(); err == nil && h != "" {
		return strings.ToLower(strings.SplitN(h, ".", 2)[0])
	}
	return "server"
}

func (c *Config) Layout(server string) (*layout.Layout, error) {
	l := layout.New()
	l.Declare(server)
	for name, links := range c.Server.Screens {
		l.Declare(name)
		for side, to := range links {
			s, ok := geom.ParseSide(side)
			if !ok {
				return nil, fmt.Errorf("screen %s: %q is not a side, use left, right, up or down", name, side)
			}
			l.Link(name, s, to)
		}
	}
	l.Mirror()
	if err := l.Validate(server); err != nil {
		return nil, err
	}
	return l, nil
}

func isLeftModifier(u hid.Usage) bool { return u >= hid.LeftCtrl && u <= hid.LeftMeta }

type Hotkey []hid.Usage

func ParseHotkey(s string) (Hotkey, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	var out Hotkey
	for _, part := range strings.Split(s, "+") {
		u, ok := hid.ByName(strings.ToLower(strings.TrimSpace(part)))
		if !ok {
			return nil, fmt.Errorf("hotkey %q: unknown key %q", s, part)
		}
		out = append(out, u)
	}
	return out, nil
}

func (c *Client) Swaps() (map[hid.Usage]hid.Usage, error) {
	if len(c.SwapKeys) == 0 {
		return nil, nil
	}
	out := map[hid.Usage]hid.Usage{}
	for from, to := range c.SwapKeys {
		f, ok := hid.ByName(strings.ToLower(strings.TrimSpace(from)))
		if !ok {
			return nil, fmt.Errorf("swap_keys: unknown key %q", from)
		}
		t, ok := hid.ByName(strings.ToLower(strings.TrimSpace(to)))
		if !ok {
			return nil, fmt.Errorf("swap_keys: unknown key %q", to)
		}
		out[f] = t
		if isLeftModifier(f) && isLeftModifier(t) {
			out[f+4] = t + 4
		}
	}
	return out, nil
}
