package config

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/edition"
	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/layout"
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

	Name     string `yaml:"name,omitempty"`
	Role     string `yaml:"role,omitempty"`
	Language string `yaml:"language,omitempty"`
	Updates  string `yaml:"updates,omitempty"`

	Statistics    *bool  `yaml:"statistics,omitempty"`
	Notifications *bool  `yaml:"notifications,omitempty"`
	InviteOn      string `yaml:"invite_on,omitempty"`
	Invited       int    `yaml:"invited,omitempty"`
	TourSeen      bool   `yaml:"tour_seen,omitempty"`

	LogFile    string `yaml:"log_file,omitempty"`
	Secret     string `yaml:"secret,omitempty"`
	SecretFile string `yaml:"secret_file,omitempty"`

	Share  Share  `yaml:"share,omitempty"`
	Server Server `yaml:"server,omitempty"`
	Client Client `yaml:"client,omitempty"`
}

const (
	RoleServer = "server"
	RoleClient = "client"

	UpdatesAuto   = "auto"
	UpdatesNotify = "notify"
	UpdatesOff    = "off"
)

type Share struct {
	Clipboard *bool  `yaml:"clipboard,omitempty"`
	Files     *bool  `yaml:"files,omitempty"`
	Folder    string `yaml:"folder,omitempty"`
}

func (s Share) SharesClipboard() bool { return s.Clipboard == nil || *s.Clipboard }

func (s Share) TakesFiles() bool { return s.Files == nil || *s.Files }

func (c *Config) Notifies() bool { return c.Notifications == nil || *c.Notifications }

func (c *Config) UpdateMode() string {
	switch c.Updates {
	case UpdatesNotify, UpdatesOff:
		return c.Updates
	}
	return UpdatesAuto
}

type Place struct {
	X int32 `yaml:"x"`
	Y int32 `yaml:"y"`
	W int32 `yaml:"w,omitempty"`
	H int32 `yaml:"h,omitempty"`

	Off bool `yaml:"off,omitempty"`
}

func (p Place) MarshalYAML() (any, error) {
	type plain Place
	var n yaml.Node
	if err := n.Encode(plain(p)); err != nil {
		return nil, err
	}
	n.Style = yaml.FlowStyle
	return &n, nil
}

type Server struct {
	Listen          string                       `yaml:"listen,omitempty"`
	EdgeDelay       Duration                     `yaml:"edge_delay,omitempty"`
	SwitchWhileHeld bool                         `yaml:"switch_while_held,omitempty"`
	LockHotkey      string                       `yaml:"lock_hotkey,omitempty"`
	HomeHotkey      string                       `yaml:"home_hotkey,omitempty"`
	PauseHotkey     string                       `yaml:"pause_hotkey,omitempty"`
	GuardCorners    bool                         `yaml:"guard_corners,omitempty"`
	DoubleTap       bool                         `yaml:"double_tap,omitempty"`
	CrossWithCtrl   bool                         `yaml:"cross_with_ctrl,omitempty"`
	LockTogether    bool                         `yaml:"lock_together,omitempty"`
	KeyboardLayout  string                       `yaml:"keyboard_layout,omitempty"`
	Advertise       *bool                        `yaml:"advertise,omitempty"`
	Removed         []string                     `yaml:"removed,omitempty"`
	Desk            map[string]Place             `yaml:"desk,omitempty"`
	Machines        map[string]Machine           `yaml:"machines,omitempty"`
	Screens         map[string]map[string]string `yaml:"screens,omitempty"`
}

func (c *Config) IsServer() bool {
	switch c.Role {
	case RoleServer:
		return true
	case RoleClient:
		return false
	}
	return c.Server.Listen != "" || len(c.Server.Screens) > 0 || len(c.Server.Desk) > 0
}

func (s Server) Advertises() bool { return s.Advertise == nil || *s.Advertise }

type Client struct {
	Connect string `yaml:"connect,omitempty"`

	Server    string   `yaml:"server,omitempty"`
	Paired    string   `yaml:"paired,omitempty"`
	Last      string   `yaml:"last,omitempty"`
	Reconnect Duration `yaml:"reconnect,omitempty"`

	SwapKeys map[string]string `yaml:"swap_keys,omitempty"`
	Keyboard string            `yaml:"keyboard,omitempty"`
}

const KeyboardPhysical = "physical"

func (c Client) SameCharacters() bool { return c.Keyboard != KeyboardPhysical }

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

func LoadOrNew(path string) (*Config, error) {
	cfg, err := Load(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Config{dir: filepath.Dir(Expand(path))}, nil
	}
	return cfg, err
}

func searchPaths() []string {
	if edition.Packaged() {
		return []string{DefaultConfigFile()}
	}
	var paths []string
	if dir := folder(false); dir != "" {
		paths = append(paths, filepath.Join(dir, "jaywalk.yaml"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".config", "jaywalk", "jaywalk.yaml"))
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

func folder(packaged bool) string {
	if packaged {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, ".jaywalk")
		}
	}
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "jaywalk")
	}
	return ""
}

func DefaultConfigFile() string {
	return filepath.Join(folder(edition.Packaged()), "jaywalk.yaml")
}

func DefaultSecretFile() string {
	if dir := folder(edition.Packaged()); dir != "" {
		return filepath.Join(dir, "secret")
	}
	return filepath.Join(".", "jaywalk.secret")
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

var ErrWeakSecret = fmt.Errorf("the shared secret needs at least %d characters", LeastSecret)

func strong(secret []byte, from string) ([]byte, error) {
	if secret = bytes.TrimSpace(secret); len(secret) < LeastSecret {
		return nil, fmt.Errorf("%s: %w", from, ErrWeakSecret)
	}
	return secret, nil
}

func (c *Config) ResolveSecret() ([]byte, error) {
	if v := os.Getenv("JAYWALK_SECRET"); v != "" {
		return strong([]byte(v), "JAYWALK_SECRET")
	}
	if c.Secret != "" {
		return strong([]byte(c.Secret), "secret")
	}
	path := c.secretPath()
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("no shared secret at %s: %w", path, os.ErrNotExist)
		}
		return nil, err
	}
	if b = bytes.TrimSpace(b); len(b) == 0 {
		return nil, fmt.Errorf("%s is empty", Expand(path))
	}
	return strong(b, Expand(path))
}

func (c *Config) Save(path string) error {
	body, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	header := "# Written by Jaywalk. Editing it by hand still works.\n\n"
	path = Expand(path)
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	return replace(path, append([]byte(header), body...))
}

func replace(path string, body []byte) error {
	dir := filepath.Dir(path)
	os.MkdirAll(dir, 0o700)
	f, err := os.CreateTemp(dir, ".jaywalk-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(body)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return rename(f.Name(), path)
}

const renameTries = 10

func rename(from, to string) error {
	err := os.Rename(from, to)
	for try := 1; err != nil && runtime.GOOS == "windows" && try < renameTries; try++ {
		time.Sleep(time.Duration(try) * 20 * time.Millisecond)
		err = os.Rename(from, to)
	}
	return err
}

const (
	LeastKey    = 32
	LeastSecret = 16
)

func NewSecret() string {
	key := make([]byte, 32)
	rand.Read(key)
	return base64.RawStdEncoding.EncodeToString(key)
}

func (c *Config) SaveSecret(secret string) error {
	if len(strings.TrimSpace(secret)) < LeastSecret {
		return ErrWeakSecret
	}
	if err := replace(c.secretPath(), []byte(strings.TrimSpace(secret)+"\n")); err != nil {
		return err
	}
	c.Secret = ""
	return nil
}

func (c *Config) secretPath() string {
	if c.SecretFile != "" {
		return c.beside(c.SecretFile)
	}
	return c.beside(DefaultSecretFile())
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
	name := "jaywalk-" + c.ScreenName() + ".log"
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

func (c *Config) Layout(server string) (*layout.Desk, error) {
	if c.Role != "" && c.Role != RoleServer && c.Role != RoleClient {
		return nil, fmt.Errorf("role: %q is not a role, use server or client", c.Role)
	}
	d, err := layout.FromLinks(c.Server.Screens, server)
	if err != nil || len(c.Server.Desk) == 0 {
		return d, err
	}
	drawn := layout.New()
	for name, p := range c.Server.Desk {
		drawn.Put(name, geom.Rect{X: p.X, Y: p.Y, W: p.W, H: p.H})
		drawn.Part(name, p.Off && name != server)
	}
	for _, name := range d.Names() {
		if r, _ := d.Place(name); !drawn.Has(name) {
			drawn.Add(server, map[string]geom.Rect{name: r})
		}
	}
	drawn.Gather(server)
	return drawn, nil
}

func (c *Config) Draw(d *layout.Desk) {
	c.Server.Screens = nil
	c.Server.Desk = map[string]Place{}
	for name, r := range d.Places() {
		c.Server.Desk[name] = Place{X: r.X, Y: r.Y, W: r.W, H: r.H, Off: d.Apart(name)}
	}
}

func isLeftModifier(u hid.Usage) bool { return u >= hid.LeftCtrl && u <= hid.LeftMeta }

type Hotkey []hid.Usage

const (
	DefaultHome  = "ctrl+alt+f12"
	DefaultPause = "ctrl+alt+f11"
	NoHotkey     = "off"
)

type Hotkeys struct{ Lock, Home, Pause string }

func (s Server) Hotkeys() Hotkeys {
	pick := func(chosen, usual string) string {
		switch chosen = strings.TrimSpace(chosen); {
		case strings.EqualFold(chosen, NoHotkey):
			return ""
		case chosen == "":
			return usual
		}
		return chosen
	}
	return Hotkeys{Lock: pick(s.LockHotkey, ""), Home: pick(s.HomeHotkey, DefaultHome), Pause: pick(s.PauseHotkey, DefaultPause)}
}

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
