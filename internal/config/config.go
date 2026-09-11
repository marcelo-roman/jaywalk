// Package config reads the one file that describes a flit setup: who this
// machine is, which screens sit next to which, and the shared secret.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"flit/internal/geom"
	"flit/internal/hid"
	"flit/internal/layout"
	"gopkg.in/yaml.v3"
)

// Duration is a time.Duration written the way a person would, like "150ms".
type Duration time.Duration

// MarshalYAML writes a duration back the way a person would read it.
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

// Config is the whole file. A machine only reads the half that matches the
// role it was started in, so the same file can be copied to every machine.
type Config struct {
	// dir e a pasta de onde este arquivo veio: caminhos relativos dentro dele
	// se resolvem contra ela, para um pacote poder viajar inteiro.
	dir string `yaml:"-"`

	Name string `yaml:"name,omitempty"`
	// LogFile is where to write the log. Empty puts it next to this file.
	LogFile    string `yaml:"log_file,omitempty"`
	Secret     string `yaml:"secret,omitempty"`
	SecretFile string `yaml:"secret_file,omitempty"`

	Server Server `yaml:"server,omitempty"`
	Client Client `yaml:"client,omitempty"`
}

// Server is the half read by the machine with the real keyboard and mouse.
type Server struct {
	Listen          string                       `yaml:"listen,omitempty"`
	EdgeDelay       Duration                     `yaml:"edge_delay,omitempty"`
	SwitchWhileHeld bool                         `yaml:"switch_while_held,omitempty"`
	LockHotkey      string                       `yaml:"lock_hotkey,omitempty"`
	HomeHotkey      string                       `yaml:"home_hotkey,omitempty"`
	Advertise       *bool                        `yaml:"advertise,omitempty"`
	Screens         map[string]map[string]string `yaml:"screens,omitempty"`
}

// EhServidor reports whether this configuration describes the machine whose
// keyboard is shared. O que decide e ter um endereco de escuta, nao ter uma
// lista de telas: as telas chegam sozinhas, e o nome vem da maquina.
func (c *Config) EhServidor() bool {
	return c.Server.Listen != "" || len(c.Server.Screens) > 0
}

// Advertises reports whether the server should put itself on the network
// under _flit._tcp. It does unless the config says otherwise.
func (s Server) Advertises() bool { return s.Advertise == nil || *s.Advertise }

// Client is the half read by the machines that only receive.
type Client struct {
	// Connect is the address of the server. Left out, or "auto", the client
	// looks for one on the network instead.
	Connect string `yaml:"connect,omitempty"`
	// Server names which server to look for, when several answer.
	Server    string   `yaml:"server,omitempty"`
	Reconnect Duration `yaml:"reconnect,omitempty"`
	// Monitor picks which screen of this machine takes the shared pointer,
	// counting from one. Zero means the whole desktop.
	Monitor  int               `yaml:"monitor,omitempty"`
	SwapKeys map[string]string `yaml:"swap_keys,omitempty"`
}

// DefaultPort is the port flit listens on, one past the one synergy used.
const DefaultPort = "24801"

// Load reads a config file. An empty path looks in the usual places and
// returns an empty config if none of them exist.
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
	paths := []string{"flit.yaml", "flit.yml"}
	if dir, err := os.UserConfigDir(); err == nil {
		paths = append(paths, filepath.Join(dir, "flit", "flit.yaml"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".config", "flit", "flit.yaml"))
	}
	return paths
}

// Find is the config file to use when none was named: the one beside the
// program, if there is one, and otherwise the one in the user's config folder.
func Find() string {
	for _, p := range searchPaths() {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return DefaultConfigFile()
}

// DefaultConfigFile is where the screen writes when no file was named.
func DefaultConfigFile() string {
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "flit", "flit.yaml")
	}
	return "flit.yaml"
}

// DefaultSecretFile is where keygen writes and where the secret is looked up.
func DefaultSecretFile() string {
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "flit", "secret")
	}
	return filepath.Join(".", "flit.secret")
}

// Expand resolves a leading ~ so config files can be written by hand.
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

// Secret resolves the shared key: the FLIT_SECRET environment variable first,
// then the config, then the default file.
func (c *Config) ResolveSecret() ([]byte, error) {
	if v := os.Getenv("FLIT_SECRET"); v != "" {
		return []byte(strings.TrimSpace(v)), nil
	}
	if c.Secret != "" {
		return []byte(strings.TrimSpace(c.Secret)), nil
	}
	path := c.SecretFile
	if path == "" {
		path = DefaultSecretFile()
	}
	path = c.aoLado(path)
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("sem segredo compartilhado: esperava encontrá-lo em %s", path)
		}
		return nil, err
	}
	b = bytes.TrimSpace(b)
	if len(b) == 0 {
		return nil, fmt.Errorf("%s is empty", Expand(path))
	}
	return b, nil
}

// Save writes the config back, keeping every setting it does not know about
// the arrangement. The file is rewritten whole, so the comments a person put
// in it are lost: that is the price of a screen that edits it.
func (c *Config) Save(path string) error {
	body, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	header := "# Escrito pelo flit. Editar na mao continua valendo.\n\n"
	path = Expand(path)
	if dir := filepath.Dir(path); dir != "" {
		os.MkdirAll(dir, 0o700)
	}
	return os.WriteFile(path, append([]byte(header), body...), 0o600)
}

// aoLado resolves a path written in the config: an absolute one as it is, and
// a bare name against the folder the config came from, so a folder with the
// program, the secret and the settings can be copied anywhere and still work.
func (c *Config) aoLado(path string) string {
	path = Expand(path)
	if filepath.IsAbs(path) || c.dir == "" {
		return path
	}
	return filepath.Join(c.dir, path)
}

// LogPath is where this machine should write its log. The name carries the
// machine in it: a pasta com o programa pode ser aberta por varias maquinas ao
// mesmo tempo, e um arquivo so viraria a mistura de todas.
func (c *Config) LogPath() string {
	if c.LogFile != "" {
		return c.aoLado(c.LogFile)
	}
	nome := "flit-" + c.ScreenName() + ".log"
	if c.dir != "" {
		return filepath.Join(c.dir, nome)
	}
	return nome
}

// ScreenName is the name of this machine on the layout, defaulting to the
// hostname so a config often needs no name at all.
func (c *Config) ScreenName() string {
	if c.Name != "" {
		return c.Name
	}
	if h, err := os.Hostname(); err == nil && h != "" {
		return strings.ToLower(strings.SplitN(h, ".", 2)[0])
	}
	return "server"
}

// Layout builds the screen graph, filling in the way back for every link that
// only names one direction.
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

// isLeftModifier reports whether the usage is one of the four modifiers on the
// left, whose twin on the right sits four usages further along.
func isLeftModifier(u hid.Usage) bool { return u >= hid.LeftCtrl && u <= hid.LeftMeta }

// Hotkey is a set of keys that must be held together.
type Hotkey []hid.Usage

// ParseHotkey reads a combination like "ctrl+shift+f12".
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

// SwapKeys turns the client's swap_keys table into usage pairs, both sides of
// the keyboard at once, so `meta: ctrl` moves both command keys.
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
