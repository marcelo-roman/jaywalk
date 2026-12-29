package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/marcelo-roman/pointerdeck/internal/client"
	"github.com/marcelo-roman/pointerdeck/internal/config"
	"github.com/marcelo-roman/pointerdeck/internal/gui"
	"github.com/marcelo-roman/pointerdeck/internal/mdns"
	"github.com/marcelo-roman/pointerdeck/internal/server"
	"github.com/marcelo-roman/pointerdeck/internal/tray"
)

type app struct {
	path string
	log  *slog.Logger
	ctx  context.Context

	mu      sync.Mutex
	stop    context.CancelFunc
	cli     *client.Client
	srv     *server.Server
	warning atomic.Value
}

func (a *app) currentWarning() string {
	if v, ok := a.warning.Load().(string); ok {
		return v
	}
	return ""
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
		if len(names) > 0 {
			a.warning.Store("another server is already on the network: " + strings.Join(names, ", "))
		} else {
			a.warning.Store("")
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(20 * time.Second):
		}
	}
}

func (a *app) arrangement() string {
	a.mu.Lock()
	cli := a.cli
	a.mu.Unlock()
	if cli == nil {
		return ""
	}
	return cli.Arrangement()
}

func (a *app) connected() []string {
	a.mu.Lock()
	srv := a.srv
	a.mu.Unlock()
	if srv == nil {
		return nil
	}
	return srv.Connected()
}

func (a *app) state() string {
	a.mu.Lock()
	cli, srv := a.cli, a.srv
	a.mu.Unlock()
	switch {
	case srv != nil:
		return srv.Status()
	case cli != nil:
		return cli.Status()
	}
	return "starting"
}

func (a *app) restart() {
	a.mu.Lock()
	if a.stop != nil {
		a.stop()
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.stop = cancel
	a.mu.Unlock()
	go func() {
		if err := a.run(ctx); err != nil && ctx.Err() == nil {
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
	opts.OnLayout = a.storeArrangement

	srv, err := server.New(l, opts)
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.srv, a.cli = srv, nil
	a.mu.Unlock()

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
	a.mu.Lock()
	a.cli, a.srv = c, nil
	a.mu.Unlock()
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
	logDest := filepath.Join(filepath.Dir(config.Expand(path)), "pointerdeck.log")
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

	if len(args) > 0 || path != config.DefaultConfigFile() {
		tray.RequestQuit(5 * time.Second)
	} else if tray.AlreadyExists() {
		return nil
	}

	gui.Version = version()
	a := &app{path: path, log: log, ctx: ctx}
	gui.State = a.state
	gui.Arrangement = a.arrangement
	gui.Connected = a.connected
	gui.Warning = a.currentWarning
	a.restart()

	open := func() {
		if err := gui.Open(ctx, path, a.restart); err != nil {
			log.Error("window", "err", err)
		}
	}
	if !*quiet {
		go open()
	}
	return tray.Run(ctx, "Pointerdeck", tray.Item{Label: "Configure the screens", Do: open})
}

func withTray(ctx context.Context, tip, cfgPath string, work func(context.Context) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errc := make(chan error, 1)
	go func() {
		errc <- work(ctx)
		cancel()
	}()

	configure := tray.Item{Label: "Configure the screens", Do: func() {
		if err := gui.Open(ctx, cfgPath, nil); err != nil {
			fmt.Fprintln(os.Stderr, "pointerdeck:", err)
		}
	}}
	if err := tray.Run(ctx, tip, configure); err != nil {
		fmt.Fprintln(os.Stderr, "pointerdeck:", err)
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
