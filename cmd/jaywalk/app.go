package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/client"
	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/gui"
	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"github.com/marcelo-roman/jaywalk/internal/layout"
	"github.com/marcelo-roman/jaywalk/internal/mdns"
	"github.com/marcelo-roman/jaywalk/internal/server"
	"github.com/marcelo-roman/jaywalk/internal/tray"
)

type app struct {
	path string
	log  *slog.Logger
	ctx  context.Context

	mu      sync.Mutex
	stop    context.CancelFunc
	ended   chan struct{}
	running server.Options
	cli     *client.Client
	srv     *server.Server
	name    string
	stopped bool
	others  atomic.Value
}

func (a *app) watchForOtherServers(ctx context.Context, self string) {
	for {
		others, _ := mdns.Browse(ctx, 2*time.Second, nil)
		var names []string
		for _, s := range others {
			if s.Instance != self {
				names = append(names, s.Instance+" ("+s.Addr()+")")
			}
		}
		a.others.Store(strings.Join(names, ", "))
		select {
		case <-ctx.Done():
			return
		case <-time.After(20 * time.Second):
		}
	}
}

func (a *app) status() gui.Status {
	a.mu.Lock()
	cli, srv, name, stopped := a.cli, a.srv, a.name, a.stopped
	a.mu.Unlock()
	switch {
	case stopped:
		return gui.Status{Link: gui.NotRunning}
	case srv != nil:
		others, _ := a.others.Load().(string)
		return gui.Status{Link: gui.Linked, Machines: srv.Machines(), Connected: srv.Connected(), Active: srv.Active(), Others: others}
	case cli != nil:
		return clientStatus(cli, name)
	}
	return gui.Status{Link: gui.Starting}
}

func clientStatus(cli *client.Client, name string) gui.Status {
	phase, server := cli.Status()
	s := gui.Status{Server: server, Arrangement: cli.Arrangement()}
	switch phase {
	case client.Starting:
		s.Link = gui.Starting
	case client.Searching:
		s.Link = gui.Searching
	case client.Connected:
		s.Link = gui.Linked
	}
	if cli.Here() {
		s.Active = name
	}
	return s
}

func (a *app) now(srv *server.Server, cli *client.Client, name string, stopped bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.srv, a.cli, a.name, a.stopped = srv, cli, name, stopped
}

func (a *app) apply() {
	if srv, l := a.rearranged(); srv != nil {
		srv.Arrange(l)
		return
	}
	a.restart()
}

func (a *app) rearranged() (*server.Server, *layout.Layout) {
	a.mu.Lock()
	srv, running := a.srv, a.running
	a.mu.Unlock()
	if srv == nil {
		return nil, nil
	}
	cfg, err := config.Load(a.path)
	if err != nil || !cfg.IsServer() {
		return nil, nil
	}
	opts, err := serverOptions(cfg, a.log)
	if err != nil || !reflect.DeepEqual(opts, running) {
		return nil, nil
	}
	l, err := cfg.Layout(opts.Name)
	if err != nil {
		return nil, nil
	}
	return srv, l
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
			a.now(nil, nil, "", true)
			a.log.Error("stopped", "err", err)
		}
	}()
}

func (a *app) run(ctx context.Context) error {
	cfg, err := config.Load(a.path)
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
	opts, err := serverOptions(cfg, a.log)
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.running = opts
	a.mu.Unlock()
	opts.OnLayout = a.storeArrangement

	srv, err := server.New(l, opts)
	if err != nil {
		return err
	}
	a.now(srv, nil, opts.Name, false)
	go a.watchForOtherServers(ctx, opts.Name)
	return srv.Run(ctx)
}

func (a *app) runClient(ctx context.Context, cfg *config.Config) error {
	opts, err := clientOptions(cfg, a.log)
	if err != nil {
		return err
	}
	c, err := client.New(opts)
	if err != nil {
		return err
	}
	a.now(nil, c, opts.Name, false)
	return c.Run(ctx)
}

func (a *app) storeArrangement(screens map[string]map[string]string) {
	cfg, err := config.Load(a.path)
	if err != nil {
		a.log.Error("cannot read the configuration again", "err", err)
		return
	}
	cfg.Server.Screens = screens
	if err := cfg.Save(a.path); err != nil {
		a.log.Error("cannot store the arrangement", "err", err)
	}
}

func runApp(args []string) error {
	fs := flag.NewFlagSet("app", flag.ExitOnError)
	cfgPath := fs.String("c", "", "config file")
	quiet := fs.Bool("background", false, "start without opening the window")
	fs.Parse(args)

	path := *cfgPath
	if path == "" {
		path = config.Find()
	}
	logDest := filepath.Join(filepath.Dir(config.Expand(path)), "jaywalk.log")
	if cfg, err := config.Load(path); err == nil {
		logDest = cfg.LogPath()
	}
	log, closeLog, err := newLogger(false, logDest)
	if err != nil {
		return err
	}
	defer closeLog()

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
	a := &app{path: path, log: log, ctx: ctx}
	gui.Now = a.status
	a.restart()

	open := func() {
		if err := gui.Open(ctx, path, a.apply); err != nil {
			log.Error("window", "err", err)
		}
	}
	if !*quiet {
		go open()
	}
	err = tray.Run(ctx, "Jaywalk", tray.Item{Label: i18n.Current().Open, Do: open})
	log.Info("closed", "err", err)
	return err
}

func withTray(ctx context.Context, tip, cfgPath string, work func(context.Context) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errc := make(chan error, 1)
	go func() {
		errc <- work(ctx)
		cancel()
	}()

	configure := tray.Item{Label: i18n.Current().Open, Do: func() {
		if err := gui.Open(ctx, cfgPath, nil); err != nil {
			fmt.Fprintln(os.Stderr, "jaywalk:", err)
		}
	}}
	if err := tray.Run(ctx, tip, configure); err != nil {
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
