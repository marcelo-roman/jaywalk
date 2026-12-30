package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/config"
)

var source = "https://api.github.com/repos/marcelo-roman/jaywalk/releases/latest"

type Phase uint8

const (
	Idle Phase = iota
	Checking
	Newest
	Unpublished
	Found
	Downloading
	Ready
	Installing
	Failed
)

type State struct {
	Phase   Phase
	Version string
	Page    string
	Share   float64
	Err     string
	Checked time.Time
	ByHand  bool
}

type Options struct {
	Version string
	Folder  string
	Mode    string
	ByHand  bool
	Quiet   func() bool
	Args    func() []string
	Changed func(State)
	Log     *slog.Logger
}

type Updater struct {
	opts Options
	log  *slog.Logger
	web  *http.Client

	ask     chan struct{}
	install chan struct{}

	mu    sync.Mutex
	mode  string
	state State
	found *release
	file  string
}

const (
	firstLook = 20 * time.Second
	every     = 12 * time.Hour
	lookQuiet = 15 * time.Second
	quietFor  = 8

	mostNotes     = 4 << 20
	mostSums      = 64 << 10
	mostInstaller = 256 << 20
	sums          = "SHA256SUMS.txt"
)

func New(opts Options) *Updater {
	if opts.Log == nil {
		opts.Log = slog.Default()
	}
	u := &Updater{opts: opts, log: opts.Log, mode: opts.Mode, ask: make(chan struct{}, 1), install: make(chan struct{}, 1)}
	u.web = &http.Client{Timeout: 10 * time.Minute}
	u.state.ByHand = opts.ByHand
	return u
}

func DefaultFolder() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "jaywalk", "updates")
}

func (u *Updater) State() State {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.state
}

func (u *Updater) Mode(mode string) {
	u.mu.Lock()
	before := u.mode
	u.mode = mode
	u.mu.Unlock()
	if before == config.UpdatesOff && mode != config.UpdatesOff {
		u.Check()
	}
}

func (u *Updater) Check()   { poke(u.ask) }
func (u *Updater) Install() { poke(u.install) }

func poke(c chan struct{}) {
	select {
	case c <- struct{}{}:
	default:
	}
}

func (u *Updater) change(f func(*State)) {
	u.mu.Lock()
	f(&u.state)
	now := u.state
	u.mu.Unlock()
	if u.opts.Changed != nil {
		u.opts.Changed(now)
	}
}

func (u *Updater) Run(ctx context.Context) {
	u.clean()
	look := time.NewTimer(firstLook)
	defer look.Stop()
	quiet := time.NewTicker(lookQuiet)
	defer quiet.Stop()
	calm := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-look.C:
			look.Reset(every)
			if u.wants() != config.UpdatesOff {
				u.look(ctx)
			}
		case <-u.ask:
			u.look(ctx)
		case <-u.install:
			u.fetchAndRun(ctx)
		case <-quiet.C:
			if u.State().Phase != Ready || u.wants() != config.UpdatesAuto || u.opts.Quiet == nil || !u.opts.Quiet() {
				calm = 0
				continue
			}
			if calm++; calm >= quietFor {
				calm = 0
				u.run()
			}
		}
	}
}

func (u *Updater) wants() string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.mode
}

type release struct {
	Tag    string `json:"tag_name"`
	Page   string `json:"html_url"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

func (r *release) version() string { return strings.TrimPrefix(r.Tag, "v") }

func (r *release) asset(name string) (string, error) {
	for _, a := range r.Assets {
		if a.Name != name {
			continue
		}
		from, err := url.Parse(a.URL)
		if err != nil {
			return "", err
		}
		if home, err := url.Parse(source); err != nil || from.Scheme != home.Scheme {
			return "", fmt.Errorf("%s is not at a safe address", name)
		}
		return a.URL, nil
	}
	return "", fmt.Errorf("version %s has no file %s", r.version(), name)
}

func (r *release) installer() string {
	arch := map[string]string{"amd64": "x64", "arm64": "arm64"}[runtime.GOARCH]
	return fmt.Sprintf("Jaywalk-%s-%s-setup.exe", r.version(), arch)
}

var errNoRelease = errors.New("no version was published yet")

func (u *Updater) get(ctx context.Context, address string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "jaywalk")
	res, err := u.web.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode == http.StatusOK {
		return res, nil
	}
	res.Body.Close()
	if res.StatusCode == http.StatusNotFound && address == source {
		return nil, errNoRelease
	}
	return nil, fmt.Errorf("%s answered %s", req.URL.Host, res.Status)
}

func (u *Updater) read(ctx context.Context, address string, most int64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	res, err := u.get(ctx, address)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	return io.ReadAll(io.LimitReader(res.Body, most))
}

func (u *Updater) look(ctx context.Context) {
	before := u.State()
	u.change(func(s *State) { s.Phase, s.Err = Checking, "" })
	r, err := u.latest(ctx)
	if ctx.Err() != nil {
		return
	}
	u.log.Info("looked for a new version", "running", u.opts.Version, "err", err)
	switch {
	case errors.Is(err, errNoRelease):
		u.change(func(s *State) { s.Phase, s.Checked = Unpublished, time.Now() })
		return
	case err != nil:
		u.fail(err)
		return
	case !newer(r.Tag, u.opts.Version):
		u.change(func(s *State) { s.Phase, s.Checked, s.Version = Newest, time.Now(), r.version() })
		return
	}
	if before.Phase == Ready && before.Version == r.version() {
		u.change(func(s *State) { s.Phase, s.Checked = Ready, time.Now() })
		return
	}
	u.mu.Lock()
	u.found = r
	u.mu.Unlock()
	u.change(func(s *State) {
		s.Phase, s.Checked, s.Version, s.Page = Found, time.Now(), r.version(), r.Page
	})
	if u.wants() == config.UpdatesAuto && !u.opts.ByHand && u.tried() != r.version() {
		u.download(ctx)
	}
}

func (u *Updater) latest(ctx context.Context) (*release, error) {
	body, err := u.read(ctx, source, mostNotes)
	if err != nil {
		return nil, err
	}
	var r release
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("the answer makes no sense: %w", err)
	}
	if _, ok := parse(r.Tag); !ok {
		return nil, fmt.Errorf("%q is not a version", r.Tag)
	}
	return &r, nil
}

func (u *Updater) fail(err error) {
	u.log.Info("the update did not work", "err", err)
	u.change(func(s *State) { s.Phase, s.Err, s.Checked = Failed, err.Error(), time.Now() })
}

func (u *Updater) download(ctx context.Context) bool {
	u.mu.Lock()
	r := u.found
	u.mu.Unlock()
	if r == nil {
		return false
	}
	u.change(func(s *State) { s.Phase, s.Share = Downloading, 0 })
	file, err := u.fetch(ctx, r)
	if err != nil {
		if ctx.Err() == nil {
			u.fail(err)
		}
		return false
	}
	u.mu.Lock()
	u.file = file
	u.mu.Unlock()
	u.change(func(s *State) { s.Phase, s.Share = Ready, 1 })
	return true
}

func (u *Updater) fetch(ctx context.Context, r *release) (string, error) {
	name := r.installer()
	from, err := r.asset(name)
	if err != nil {
		return "", err
	}
	list, err := r.asset(sums)
	if err != nil {
		return "", err
	}
	text, err := u.read(ctx, list, mostSums)
	if err != nil {
		return "", err
	}
	want, ok := sumOf(string(text), name)
	if !ok {
		return "", fmt.Errorf("%s says nothing about %s", sums, name)
	}
	if err := os.MkdirAll(u.opts.Folder, 0o700); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(u.opts.Folder, "download-")
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	if err = u.save(ctx, from, path); err == nil {
		err = check(path, want)
	}
	if err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return path, nil
}

func (u *Updater) save(ctx context.Context, from, path string) error {
	res, err := u.get(ctx, from)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, &counted{r: io.LimitReader(res.Body, mostInstaller), all: res.ContentLength, tell: func(share float64) {
		u.change(func(s *State) { s.Share = share })
	}})
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if res.ContentLength > 0 && n != res.ContentLength {
		return errors.New("the download stopped halfway")
	}
	return nil
}

type counted struct {
	r         io.Reader
	all, read int64
	last      time.Time
	tell      func(float64)
}

func (c *counted) Read(b []byte) (int, error) {
	n, err := c.r.Read(b)
	c.read += int64(n)
	if c.all > 0 && time.Since(c.last) > 50*time.Millisecond {
		c.last = time.Now()
		c.tell(float64(c.read) / float64(c.all))
	}
	return n, err
}

func sumOf(text, name string) (string, bool) {
	for line := range strings.Lines(text) {
		if parts := strings.Fields(line); len(parts) == 2 && strings.TrimPrefix(parts[1], "*") == name && len(parts[0]) == 2*sha256.Size {
			return strings.ToLower(parts[0]), true
		}
	}
	return "", false
}

func check(path, want string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		return fmt.Errorf("the installer is not the published one: its SHA-256 is %s, want %s", got, want)
	}
	return nil
}

func (u *Updater) fetchAndRun(ctx context.Context) {
	if u.opts.ByHand {
		return
	}
	if s := u.State(); s.Phase != Ready && s.Phase != Found {
		u.look(ctx)
	}
	if u.State().Phase == Found && !u.download(ctx) {
		return
	}
	if u.State().Phase == Ready {
		u.run()
	}
}

func (u *Updater) run() {
	u.mu.Lock()
	file, version := u.file, u.state.Version
	u.mu.Unlock()
	if file == "" {
		return
	}
	u.note(version)
	args := []string{"/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/SP-"}
	if u.opts.Args != nil {
		args = append(args, u.opts.Args()...)
	}
	u.change(func(s *State) { s.Phase = Installing })
	u.log.Info("installing the new version", "version", version, "file", file)
	cmd := exec.Command(file, args...)
	if err := cmd.Start(); err != nil {
		u.fail(err)
		return
	}
	go func() {
		if err := cmd.Wait(); err != nil {
			u.fail(fmt.Errorf("the installer ended with an error: %w", err))
		}
	}()
}

func (u *Updater) note(version string) {
	os.WriteFile(filepath.Join(u.opts.Folder, "tried"), []byte(version), 0o600)
}

func (u *Updater) JustInstalled() bool {
	if u.tried() == "" || u.tried() != strings.TrimPrefix(u.opts.Version, "v") {
		return false
	}
	return os.Remove(filepath.Join(u.opts.Folder, "tried")) == nil
}

func (u *Updater) tried() string {
	b, _ := os.ReadFile(filepath.Join(u.opts.Folder, "tried"))
	return strings.TrimSpace(string(b))
}

func (u *Updater) clean() {
	old, _ := filepath.Glob(filepath.Join(u.opts.Folder, "download-*"))
	for _, dir := range old {
		os.RemoveAll(dir)
	}
}
