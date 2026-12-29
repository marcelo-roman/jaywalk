package main

import (
	"errors"
	"flag"
	"log/slog"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/layout"
	"github.com/marcelo-roman/jaywalk/internal/server"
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
	fs.StringVar(&f.cfgPath, "c", "", "config file (default: ./jaywalk.yaml, then the user config dir)")
	fs.StringVar(&f.name, "name", "", "name of this screen in the layout (default: the hostname)")
	fs.StringVar(&f.listen, "listen", "", "address to listen on (default: :"+config.DefaultPort+")")
	fs.DurationVar(&f.edge, "edge-delay", -1, "how long the pointer must rest against an edge before it crosses")
	fs.StringVar(&f.logTo, "log", "", "append the log to this file instead of the terminal")
	fs.BoolVar(&f.inTray, "tray", false, "sit in the notification area, with a menu to quit")
	fs.BoolVar(&f.verbose, "v", false, "log every crossing in detail")
	fs.Parse(args)
	return f
}

func serverLayout(cfg *config.Config, screen string) (*layout.Desk, error) {
	l, err := cfg.Layout(screen)
	if err != nil {
		return nil, err
	}
	if len(l.Names()) < 2 {
		return nil, errors.New("the layout has only this machine in it: put the other screens beside it in the window, or under server.screens")
	}
	return l, nil
}

func serverRules(cfg *config.Config) (server.Rules, error) {
	keys := cfg.Server.Hotkeys()
	r := server.Rules{
		EdgeDelay:       cfg.Server.EdgeDelay.Or(0),
		SwitchWhileHeld: cfg.Server.SwitchWhileHeld,
		GuardCorners:    cfg.Server.GuardCorners,
	}
	for _, k := range []struct {
		to   *config.Hotkey
		text string
	}{{&r.LockHotkey, keys.Lock}, {&r.HomeHotkey, keys.Home}, {&r.PauseHotkey, keys.Pause}} {
		var err error
		if *k.to, err = config.ParseHotkey(k.text); err != nil {
			return r, err
		}
	}
	return r, nil
}

func doorOf(cfg *config.Config) (server.Door, error) {
	keys, err := cfg.Keys()
	if err != nil {
		return server.Door{}, err
	}
	secret, err := cfg.ResolveSecret()
	if err != nil && len(keys) == 0 {
		return server.Door{}, err
	}
	return server.Door{Secret: secret, Keys: keys, Removed: cfg.Server.Removed}, nil
}

func serverOptions(cfg *config.Config, log *slog.Logger) (server.Options, error) {
	door, err := doorOf(cfg)
	if err != nil {
		return server.Options{}, err
	}
	rules, err := serverRules(cfg)
	if err != nil {
		return server.Options{}, err
	}
	return server.Options{
		Name:      cfg.ScreenName(),
		Listen:    listenAddr("", cfg.Server.Listen),
		Door:      door,
		Rules:     rules,
		Advertise: cfg.Server.Advertises(),
		Version:   version(),
		Log:       log,
	}, nil
}

func applyServerFlags(opts *server.Options, cfg *config.Config, f serverFlags) {
	opts.Listen = listenAddr(f.listen, cfg.Server.Listen)
	if f.edge >= 0 {
		opts.Rules.EdgeDelay = f.edge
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
	node := newNode(cfg, true, nil, logger)
	defer node.Close()
	opts.Hub = node
	srv, err := server.New(l, opts)
	if err != nil {
		return err
	}
	ctx, stop := signals()
	defer stop()
	if !f.inTray {
		return srv.Run(ctx)
	}
	return withTray(ctx, "Jaywalk server: "+opts.Name, f.cfgPath, srv.Run)
}
