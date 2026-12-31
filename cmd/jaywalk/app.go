package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/client"
	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/edition"
	"github.com/marcelo-roman/jaywalk/internal/finder"
	"github.com/marcelo-roman/jaywalk/internal/gui"
	"github.com/marcelo-roman/jaywalk/internal/history"
	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"github.com/marcelo-roman/jaywalk/internal/layout"
	"github.com/marcelo-roman/jaywalk/internal/mdns"
	"github.com/marcelo-roman/jaywalk/internal/menu"
	"github.com/marcelo-roman/jaywalk/internal/pair"
	"github.com/marcelo-roman/jaywalk/internal/platform"
	"github.com/marcelo-roman/jaywalk/internal/server"
	"github.com/marcelo-roman/jaywalk/internal/setup"
	"github.com/marcelo-roman/jaywalk/internal/share"
	"github.com/marcelo-roman/jaywalk/internal/stats"
	"github.com/marcelo-roman/jaywalk/internal/tray"
	"github.com/marcelo-roman/jaywalk/internal/update"
)

const (
	settleAfter = 30 * time.Second
	closeWithin = 2 * time.Second
	joinedFor   = 700 * time.Millisecond
	knockAfter  = 10 * time.Second
)

type running struct {
	name string
	opts server.Options
	srv  *server.Server
	cli  *client.Client
	node *share.Node
	room *pair.Room
	cfg  atomic.Pointer[config.Config]
	ctx  context.Context

	secret []byte
}

type app struct {
	path string
	log  *slog.Logger
	ctx  context.Context

	mu      sync.Mutex
	stop    context.CancelFunc
	ended   chan struct{}
	now     *running
	stopped bool

	paused  atomic.Bool
	others  atomic.Pointer[[]string]
	found   atomic.Pointer[[]finder.Found]
	looking atomic.Bool
	updates *update.Updater
	stats   *stats.Recorder
	handing handing
	helping helping

	files    *history.Log
	checking atomic.Bool
	scanning atomic.Bool
	scan     atomic.Pointer[gui.Scan]
}

func (a *app) current() (*running, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.now, a.stopped
}

func (a *app) begin(r *running) {
	a.mu.Lock()
	a.now, a.stopped = r, false
	a.mu.Unlock()
	r.node.Rest(a.paused.Load())
	if a.paused.Load() {
		a.pause(r, true)
	}
}

func (a *app) end(r *running) {
	r.node.Close()
	a.mu.Lock()
	if a.now == r {
		a.now = nil
	}
	a.mu.Unlock()
}

func (a *app) watchForOtherServers(ctx context.Context, self string) {
	for {
		all, _ := mdns.Browse(ctx, 2*time.Second, nil)
		var names []string
		for _, s := range all {
			if s.Instance != self {
				names = append(names, s.Instance+" ("+s.Addr()+")")
			}
		}
		a.others.Store(&names)
		select {
		case <-ctx.Done():
			return
		case <-time.After(20 * time.Second):
		}
	}
}

func (a *app) Status() gui.Status {
	r, stopped := a.current()
	s := gui.Status{Link: gui.Starting, Paused: a.paused.Load(), Update: a.updates.State(), Looking: a.looking.Load(), CanCount: a.stats.Available(), Administrator: a.administrator(), Scan: a.scanned(), Files: a.files.Files(), Leading: a.handing.state()}
	if all := a.found.Load(); all != nil {
		s.Found = *all
	}
	switch {
	case stopped:
		s.Link = gui.NotRunning
	case r == nil:
	case r.srv != nil:
		s.Link, s.Paused, s.Arrangement = gui.Linked, r.srv.Paused(), r.srv.Arrangement()
		for _, m := range r.srv.Members() {
			s.Machines = append(s.Machines, gui.Machine{
				Name: m.Machine, Address: hostOf(m.Address), Version: m.Version, Delay: m.Delay, Keyboard: platform.KeyboardName(m.Keyboard),
			})
		}
		if others := a.others.Load(); others != nil {
			s.Others = *others
		}
		s.Nearby = a.nearby(r)
	case r.cli != nil:
		var phase client.Phase
		phase, s.Server = r.cli.Status()
		s.Problem, s.Arrangement = r.cli.Problem(), r.cli.Arrangement()
		s.Link = map[client.Phase]gui.Link{client.Starting: gui.Starting, client.Searching: gui.Searching, client.Connected: gui.Linked}[phase]
	default:
		s.Link, s.Unpaired = gui.Searching, true
	}
	if r != nil {
		s.Transfers, s.Pairing = r.node.Transfers(), r.room.State()
	}
	return s
}

func (a *app) nearby(r *running) []pair.Peer {
	out := r.room.Present()
	if all := a.found.Load(); all != nil {
		for _, f := range *all {
			if f.Name == r.name || slices.ContainsFunc(out, func(p pair.Peer) bool { return p.Name == f.Name }) {
				continue
			}
			p := pair.Peer{Name: f.Name, Version: f.Version, Server: true}
			if len(f.Addrs) > 0 {
				p.Address = hostOf(f.Addrs[0])
			}
			out = append(out, p)
		}
	}
	return slices.DeleteFunc(out, func(p pair.Peer) bool { return r.srv.Connected(p.Name) })
}

func hostOf(address string) string {
	if i := strings.LastIndex(address, ":"); i > 0 {
		return strings.Trim(address[:i], "[]")
	}
	return address
}

func (a *app) Saved() {
	cfg, err := config.LoadOrNew(a.path)
	if err != nil {
		a.log.Error("cannot read the configuration again", "err", err)
		a.stats.Met(stats.SettingsFailed)
		return
	}
	i18n.Use(cfg.Language)
	a.updates.Mode(cfg.UpdateMode())
	a.stats.Allow(cfg.Statistics, cfg.IsServer())
	if !a.adopt(cfg) {
		a.restart()
	}
}

func sameWork(a, b *config.Config) bool {
	if a == nil || b == nil {
		return false
	}
	x, y := *a, *b
	for _, c := range []*config.Config{&x, &y} {
		c.Language, c.Updates, c.Statistics, c.Share = "", "", nil, config.Share{}
	}
	return reflect.DeepEqual(x, y)
}

func (a *app) adopt(cfg *config.Config) bool {
	r, _ := a.current()
	if r == nil {
		return false
	}
	if sameWork(r.cfg.Load(), cfg) {
		r.node.Rule(shareRules(cfg))
		return a.sameKeys(r, cfg)
	}
	if r.srv == nil || !cfg.IsServer() {
		return false
	}
	opts, err := serverOptions(cfg, a.log)
	if err != nil {
		return false
	}
	rules, door := opts.Rules, opts.Door
	opts.Rules, opts.Door = r.opts.Rules, r.opts.Door
	if !reflect.DeepEqual(opts, r.opts) {
		return false
	}
	l, err := cfg.Layout(opts.Name)
	if err != nil {
		return false
	}
	r.srv.Rule(rules)
	r.srv.Guard(door)
	r.node.Rule(shareRules(cfg))
	if now, _ := deskOf(r.srv.Arrangement()); !l.Same(now) {
		r.srv.Arrange(l)
	}
	r.cfg.Store(cfg)
	return true
}

func (a *app) sameKeys(r *running, cfg *config.Config) bool {
	if r.srv == nil {
		secret, _ := cfg.ClientSecret()
		return bytes.Equal(secret, r.secret)
	}
	door, err := doorOf(cfg)
	if err != nil {
		a.log.Error("cannot read the keys again", "err", err)
		return false
	}
	r.srv.Guard(door)
	return true
}

func (a *app) pause(r *running, on bool) {
	switch {
	case r.srv != nil:
		go r.srv.Pause(on)
	case r.cli != nil:
		r.cli.Pause(on)
	}
}

func (a *app) Pause(on bool) {
	a.paused.Store(on)
	if on {
		a.Did(stats.Paused, stats.Done)
	}
	if r, _ := a.current(); r != nil {
		r.node.Rest(on)
		a.pause(r, on)
	}
	a.title()
}

func (a *app) title() {
	tip := "Jaywalk"
	if a.paused.Load() {
		tip += ": " + i18n.Current().Paused
	}
	tray.Tip(tip)
}

func (a *app) followHotkeys(ctx context.Context, r *running) {
	t := time.NewTicker(200 * time.Millisecond)
	defer t.Stop()
	before := a.paused.Load()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			now := r.srv.Paused()
			if now != before && now != a.paused.Load() {
				a.paused.Store(now)
				r.node.Rest(now)
				a.title()
				text := i18n.Current().ResumedByKey
				if now {
					text = i18n.Current().PausedByKey
				}
				a.say("Jaywalk", text, nil)
			}
			before = now
		}
	}
}

func (a *app) Visit(screen string) {
	if r, _ := a.current(); r != nil && r.srv != nil {
		go r.srv.Visit(screen)
	}
}

func (a *app) SendFiles(machine string, paths []string) {
	if r, _ := a.current(); r != nil {
		r.node.SendFiles(machine, paths)
	}
}

func (a *app) Cancel(transfer int) {
	if r, _ := a.current(); r != nil {
		r.node.Cancel(transfer)
	}
}

func (a *app) Look() {
	if a.looking.Swap(true) {
		return
	}
	go func() {
		defer a.looking.Store(false)
		all := finder.Find(a.ctx, 1500*time.Millisecond, a.log)
		a.found.Store(&all)
	}()
}

func (a *app) Invite(machine string) {
	r, _ := a.current()
	if r == nil || r.srv == nil {
		return
	}
	var addrs []string
	if all := a.found.Load(); all != nil {
		if i := slices.IndexFunc(*all, func(f finder.Found) bool { return f.Name == machine }); i >= 0 {
			addrs = (*all)[i].Addrs
		}
	}
	r.room.Invite(r.ctx, machine, addrs)
}

func (a *app) Answer(yes bool) {
	if r, _ := a.current(); r != nil {
		r.room.Answer(yes)
	}
}

func (a *app) Dismiss() {
	if r, _ := a.current(); r != nil {
		r.room.Dismiss()
	}
}

func (a *app) asked(r *running) {
	if !gui.Showing() {
		tray.Say("Jaywalk", fmt.Sprintf(i18n.Current().WantsThis, r.room.State().With.Name), a.open)
	}
	go a.open()
}

func (a *app) CheckForUpdate() { a.updates.Check() }

func (a *app) InstallUpdate() { a.updates.Install() }

func (a *app) Viewed(p stats.Page) { a.stats.Viewed(p) }

func (a *app) Did(what stats.Action, how stats.Outcome) { a.stats.Did(what, how) }

func (a *app) quiet() bool {
	if gui.Showing() {
		return false
	}
	r, _ := a.current()
	if r == nil {
		return true
	}
	for _, t := range r.node.Transfers() {
		if t.Ended.IsZero() {
			return false
		}
	}
	if r.room.State().Phase.Going() {
		return false
	}
	if r.srv != nil {
		return r.srv.Active() == r.name
	}
	return r.cli == nil || !r.cli.Here()
}

func outcomeOf(err error) stats.Outcome {
	switch {
	case err == nil:
		return stats.Done
	case errors.Is(err, share.ErrCancelled):
		return stats.Cancelled
	}
	return stats.Failed
}

func (a *app) transferred(t share.Transfer) {
	if err := a.files.Add(t); err != nil {
		a.log.Warn("the list of files was not saved", "err", err)
	}
	switch {
	case t.Paste && t.Incoming:
		a.Did(stats.FilesPasted, outcomeOf(t.Err))
	case !t.Paste && !t.Incoming:
		a.Did(stats.FilesSent, outcomeOf(t.Err))
	}
	if gui.Showing() {
		return
	}
	w := i18n.Current()
	switch {
	case t.Err == nil && t.Incoming && !t.Paste && len(t.Paths) == 0:
	case t.Err == nil && t.Incoming && !t.Paste:
		a.say(fmt.Sprintf(w.FilesFrom, t.From), strings.Join(t.Names, ", "), func() { a.openAt(gui.AtFiles) })
	case t.Err == nil && !t.Incoming && !t.Paste:
		a.say("Jaywalk", fmt.Sprintf(w.Sent, t.To, strings.Join(t.Names, ", ")), nil)
	case !t.Incoming && !t.Paste && !errors.Is(t.Err, share.ErrCancelled):
		a.say("Jaywalk", fmt.Sprintf(w.TransferFailed, t.Err), a.open)
	case t.Err != nil && t.Paste && !t.Incoming:
		a.say("Jaywalk", w.TooBigToPaste, nil)
	}
}

func (a *app) updated(s update.State) {
	if s.Phase == update.Failed {
		a.stats.Met(stats.UpdateFailed)
	}
	if s.Phase != update.Found || gui.Showing() {
		return
	}
	if cfg, err := config.LoadOrNew(a.path); err == nil && cfg.UpdateMode() == config.UpdatesNotify {
		a.say("Jaywalk", fmt.Sprintf(i18n.Current().NewVersion, s.Version), a.open)
	}
}

func (a *app) open() { a.openAt(gui.AtScreens) }

func (a *app) openAt(place gui.Place) {
	if err := gui.OpenAt(a.ctx, a.path, a, place); err != nil {
		a.log.Error("window", "err", err)
	}
	a.settle()
}

func (a *app) settle() {
	if !gui.Showing() {
		giveMemoryBack()
	}
}

func (a *app) restart() {
	a.mu.Lock()
	if a.stop != nil {
		a.stop()
	}
	ctx, cancel := context.WithCancel(a.ctx)
	before, ended := a.ended, make(chan struct{})
	a.stop, a.ended = cancel, ended
	a.mu.Unlock()
	go func() {
		defer close(ended)
		if before != nil {
			<-before
		}
		if err := a.run(ctx); err != nil && ctx.Err() == nil {
			a.mu.Lock()
			a.now, a.stopped = nil, true
			a.mu.Unlock()
			a.log.Error("stopped", "err", err)
			a.stats.Met(stats.Stopped)
		}
	}()
}

func (a *app) run(ctx context.Context) error {
	cfg, err := config.LoadOrNew(a.path)
	if err != nil {
		return err
	}
	if cfg.IsServer() {
		return a.runServer(ctx, cfg)
	}
	return a.runClient(ctx, cfg)
}

func (a *app) runServer(ctx context.Context, cfg *config.Config) error {
	l, err := cfg.Layout(cfg.ScreenName())
	if err != nil {
		return err
	}
	if _, err := cfg.ResolveSecret(); errors.Is(err, os.ErrNotExist) {
		a.log.Info("creating the secret of the machines that are set up by hand")
		if err := setup.Change(a.path, func(c *config.Config) error { return c.SaveSecret(config.NewSecret()) }); err != nil {
			return err
		}
	}
	r := &running{name: cfg.ScreenName()}
	if r.opts, err = serverOptions(cfg, a.log); err != nil {
		return err
	}
	r.ctx, r.node = ctx, newNode(cfg, true, a.transferred, a.log)
	r.room = pair.New(roomOptions(cfg, a.path, a.log, pairing{
		connected: func(machine string) bool { return r.srv.Connected(machine) },
		saved:     a.Saved,
		free:      func() bool { return alone(r.cfg.Load()) },
		asked:     func() { a.asked(r) },
		joined: func() {
			a.Did(stats.MachineAdded, stats.Done)
			time.AfterFunc(joinedFor, a.Saved)
		},
	}))
	r.cfg.Store(cfg)
	opts := r.opts
	opts.OnLayout, opts.Hub, opts.Lobby = a.storeArrangement, r.node, r.room
	opts.Asked, opts.Ready, opts.Offered = func(machine string) { a.askedToLead(r, machine) }, a.handing.answered, a.offerFrom(r)
	if opts.Capture, err = a.helping.capture(); err != nil {
		r.node.Close()
		return err
	}
	if r.srv, err = server.New(l, opts); err != nil {
		r.node.Close()
		return err
	}
	a.begin(r)
	defer a.end(r)
	go a.watchForOtherServers(ctx, r.name)
	go a.followHotkeys(ctx, r)
	go a.followUse(ctx, r)
	go a.learnAddresses(ctx, r)
	return r.srv.Run(ctx)
}

func (a *app) runClient(ctx context.Context, cfg *config.Config) error {
	r := &running{name: cfg.ScreenName(), node: newNode(cfg, false, a.transferred, a.log), ctx: ctx}
	away := func() bool {
		if r.cli == nil {
			return false
		}
		phase, _ := r.cli.Status()
		return phase == client.Connected
	}
	r.room = pair.New(roomOptions(cfg, a.path, a.log, pairing{
		asked:  func() { a.asked(r) },
		joined: func() { time.AfterFunc(joinedFor, a.Saved) },
		free:   func() bool { return !away() },
	}))
	r.cfg.Store(cfg)
	var err error
	if r.secret, err = cfg.ClientSecret(); err != nil {
		a.log.Info("waiting to be added", "why", err)
		a.begin(r)
		defer a.end(r)
		r.room.Visit(ctx, waitingAt(cfg, a.log), away)
		return nil
	}
	opts, err := clientOptions(cfg, a.log)
	if err != nil {
		r.node.Close()
		return err
	}
	opts.Share = r.node.Serve
	opts.Lead, opts.Moved, opts.Refused, opts.Lock, opts.Offered = a.takeOver(r), a.follow, a.refused(r), platform.Lock, a.offerBeyond(r)
	if opts.Paired = cfg.Client.Paired != ""; opts.Paired {
		opts.Removed = a.leave
	}
	if opts.Injector, err = a.helping.injector(); err != nil {
		r.node.Close()
		return err
	}
	if r.cli, err = client.New(opts); err != nil {
		r.node.Close()
		return err
	}
	a.begin(r)
	defer a.end(r)
	go a.followProblems(ctx, r.cli)
	go func() {
		select {
		case <-ctx.Done():
		case <-time.After(knockAfter):
			r.room.Visit(ctx, waitingAt(cfg, a.log), away)
		}
	}()
	return r.cli.Run(ctx)
}

func (a *app) leave() {
	if err := setup.Change(a.path, (*config.Config).Leave); err != nil {
		a.log.Error("cannot forget the server", "err", err)
		return
	}
	a.Saved()
}

var problems = map[client.Problem]stats.Problem{
	client.Nobody: stats.NoServer, client.Several: stats.ManyServers, client.Unreachable: stats.ServerSilent,
	client.WrongSecret: stats.WrongSecret, client.OtherVersion: stats.OtherVersion, client.Removed: stats.NotAccepted,
	client.NameClash: stats.NotAccepted,
}

func (a *app) followUse(ctx context.Context, r *running) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			a.stats.InUse(len(r.srv.Members()))
		}
	}
}

func (a *app) followProblems(ctx context.Context, cli *client.Client) {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			a.stats.Met(problems[cli.Problem()])
			if cli.Problem() == client.OtherVersion && time.Since(a.updates.State().Checked) > time.Hour {
				a.updates.Check()
			}
		}
	}
}

func (a *app) storeArrangement(d *layout.Desk) {
	if err := setup.Draw(a.path, d); err != nil {
		a.log.Error("cannot store the arrangement", "err", err)
	}
}

func runApp(args []string) error {
	fs := flag.NewFlagSet("app", flag.ExitOnError)
	cfgPath := fs.String("c", "", "config file")
	quiet := fs.Bool("background", false, "start without opening the window")
	fs.Parse(args)

	adopted := config.AdoptInstalled()
	path := *cfgPath
	if path == "" {
		path = config.Find()
	}
	answered := setup.TakeAnswer(path)
	logDest := filepath.Join(filepath.Dir(config.Expand(path)), "jaywalk.log")
	mode := config.UpdatesAuto
	if cfg, err := config.Load(path); err == nil {
		logDest, mode = cfg.LogPath(), cfg.UpdateMode()
		i18n.Use(cfg.Language)
	}
	log, closeLog, err := newLogger(false, logDest)
	if err != nil {
		return err
	}
	defer closeLog()
	if err := errors.Join(adopted, answered); err != nil {
		log.Error("cannot take the first settings", "err", err)
	}

	ctx, stop := signals()
	defer stop()

	switch {
	case path != config.DefaultConfigFile():
		tray.RequestQuit(5 * time.Second)
	case tray.Running():
		if !*quiet {
			tray.ShowOther()
		}
		return nil
	}

	gui.Version = version()
	a := &app{path: path, log: log, ctx: ctx, stats: newRecorder(), files: history.Open(filesList(path))}
	if cfg, err := config.Load(path); err == nil {
		a.stats.Allow(cfg.Statistics, cfg.IsServer())
	}
	go a.stats.Run(ctx)
	a.updates = update.New(update.Options{
		Version: version(), Folder: update.DefaultFolder(), Mode: mode, ByHand: !installedByInstaller(),
		Quiet: a.quiet, Args: installerArgs, Changed: a.updated, Log: log,
	})
	if a.updates.JustInstalled() {
		a.Did(stats.Updated, stats.Done)
		time.AfterFunc(3*time.Second, func() {
			a.say("Jaywalk", fmt.Sprintf(i18n.Current().UpdatedTo, strings.TrimPrefix(version(), "v")), a.open)
		})
	}
	if !edition.Packaged() {
		go a.updates.Run(ctx)
	}
	a.reachInstalled()
	a.restart()
	go a.followAdministrators(ctx)

	if !*quiet {
		go a.open()
	}
	time.AfterFunc(settleAfter, a.settle)
	tray.OnLock(a.lockedHere)
	err = tray.Run(ctx, "Jaywalk", func() { a.open() }, a.menu)
	a.finish()
	a.helping.close()
	log.Info("closed", "err", err)
	return err
}

func (a *app) finish() {
	a.mu.Lock()
	stop, ended := a.stop, a.ended
	a.mu.Unlock()
	if stop == nil {
		return
	}
	stop()
	select {
	case <-ended:
	case <-time.After(closeWithin):
	}
}

func installerArgs() []string {
	start := "autostart"
	if !gui.StartsWithSystem() {
		start = "!autostart"
	}
	return []string{"/MERGETASKS=!firewall,!administrator," + start}
}

func withTray(ctx context.Context, tip, cfgPath string, work func(context.Context) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errc := make(chan error, 1)
	go func() {
		errc <- work(ctx)
		cancel()
	}()

	configure := func() {
		if err := gui.Open(ctx, cfgPath, nil); err != nil {
			fmt.Fprintln(os.Stderr, "jaywalk:", err)
		}
	}
	items := func() []menu.Item { return []menu.Item{{Label: i18n.Current().Open, Do: configure, Main: true}} }
	if err := tray.Run(ctx, tip, configure, items); err != nil {
		fmt.Fprintln(os.Stderr, "jaywalk:", err)
		return <-errc
	}
	cancel()
	select {
	case err := <-errc:
		return err
	case <-time.After(3 * time.Second):
		return nil
	}
}

func (a *app) say(title, text string, clicked func()) {
	if cfg, err := config.LoadOrNew(a.path); err == nil && !cfg.Notifies() {
		return
	}
	tray.Say(title, text, clicked)
}
