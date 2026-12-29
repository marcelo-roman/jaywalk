package main

import (
	"errors"
	"flag"
	"log/slog"
	"time"

	"github.com/marcelo-roman/pointerdeck/internal/config"
	"github.com/marcelo-roman/pointerdeck/internal/layout"
	"github.com/marcelo-roman/pointerdeck/internal/server"
)

type serverFlags struct {
	cfgPath string
	name    string
	listen  string
	edge    time.Duration
	logTo   string
	inTray  bool
	verbose bool
}

func parseServerFlags(args []string) serverFlags {
	var f serverFlags
	fs := flag.NewFlagSet("server", flag.ExitOnError)
	fs.StringVar(&f.cfgPath, "c", "", "config file (default: ./pointerdeck.yaml, then the user config dir)")
	fs.StringVar(&f.name, "name", "", "name of this screen in the layout (default: the hostname)")
	fs.StringVar(&f.listen, "listen", "", "address to listen on (default: :"+config.DefaultPort+")")
	fs.DurationVar(&f.edge, "edge-delay", -1, "how long the pointer must rest against an edge before it crosses")
	fs.StringVar(&f.logTo, "log", "", "append the log to this file instead of the terminal")
	fs.BoolVar(&f.inTray, "tray", false, "sit in the notification area, with a menu to quit")
	fs.BoolVar(&f.verbose, "v", false, "log every crossing in detail")
	fs.Parse(args)
	return f
}

func serverLayout(cfg *config.Config, screen string) (*layout.Layout, error) {
	l, err := cfg.Layout(screen)
	if err != nil {
		return nil, err
	}
	if len(l.Names()) < 2 {
		return nil, errors.New("the layout has only this machine in it: describe the neighbours under server.screens")
	}
	return l, nil
}

func serverHotkeys(cfg *config.Config) (lock, home config.Hotkey, err error) {
	lock, err = config.ParseHotkey(cfg.Server.LockHotkey)
	if err != nil {
		return lock, home, err
	}
	home, err = config.ParseHotkey(orElse(cfg.Server.HomeHotkey, defaultHomeHotkey))
	return lock, home, err
}

func serverOptions(cfg *config.Config, log *slog.Logger) (server.Options, error) {
	secret, err := cfg.ResolveSecret()
	if err != nil {
		return server.Options{}, err
	}
	lock, home, err := serverHotkeys(cfg)
	if err != nil {
		return server.Options{}, err
	}
	return server.Options{
		Name:            cfg.ScreenName(),
		Listen:          listenAddr("", cfg.Server.Listen),
		Secret:          secret,
		EdgeDelay:       cfg.Server.EdgeDelay.Or(0),
		SwitchWhileHeld: cfg.Server.SwitchWhileHeld,
		LockHotkey:      lock,
		HomeHotkey:      home,
		Advertise:       cfg.Server.Advertises(),
		Version:         version(),
		Log:             log,
	}, nil
}

func applyServerFlags(opts *server.Options, cfg *config.Config, f serverFlags) {
	opts.Listen = listenAddr(f.listen, cfg.Server.Listen)
	if f.edge >= 0 {
		opts.EdgeDelay = f.edge
	}
}

func runServer(args []string) error {
	f := parseServerFlags(args)

	cfg, err := config.Load(f.cfgPath)
	if err != nil {
		return err
	}
	if f.name != "" {
		cfg.Name = f.name
	}
	l, err := serverLayout(cfg, cfg.ScreenName())
	if err != nil {
		return err
	}
	logger, closeLog, err := newLogger(f.verbose, f.logTo)
	if err != nil {
		return err
	}
	defer closeLog()

	opts, err := serverOptions(cfg, logger)
	if err != nil {
		return err
	}
	applyServerFlags(&opts, cfg, f)
	srv, err := server.New(l, opts)
	if err != nil {
		return err
	}
	ctx, stop := signals()
	defer stop()
	if !f.inTray {
		return srv.Run(ctx)
	}
	return withTray(ctx, "Pointerdeck server: "+opts.Name, f.cfgPath, srv.Run)
}
