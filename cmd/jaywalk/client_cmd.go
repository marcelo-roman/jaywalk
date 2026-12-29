package main

import (
	"flag"
	"log/slog"

	"github.com/marcelo-roman/jaywalk/internal/client"
	"github.com/marcelo-roman/jaywalk/internal/config"
)

type clientFlags struct {
	cfgPath string
	name    string
	connect string
	from    string
	logTo   string
	inTray  bool
	verbose bool
}

func parseClientFlags(args []string) clientFlags {
	var f clientFlags
	fs := flag.NewFlagSet("client", flag.ExitOnError)
	fs.StringVar(&f.cfgPath, "c", "", "config file (default: ./jaywalk.yaml, then the user config dir)")
	fs.StringVar(&f.name, "name", "", "name of this screen in the layout (default: the hostname)")
	fs.StringVar(&f.connect, "connect", "", "address of the server, host or host:port, or auto to look on the network")
	fs.StringVar(&f.from, "server", "", "name of the server to look for, when several answer")
	fs.StringVar(&f.logTo, "log", "", "append the log to this file instead of the terminal")
	fs.BoolVar(&f.inTray, "tray", false, "sit in the notification area, with a menu to quit")
	fs.BoolVar(&f.verbose, "v", false, "log every message in detail")
	fs.Parse(args)
	return f
}

func clientOptions(cfg *config.Config, log *slog.Logger) (client.Options, error) {
	secret, err := cfg.ClientSecret()
	if err != nil {
		return client.Options{}, err
	}
	swaps, err := cfg.Client.Swaps()
	if err != nil {
		return client.Options{}, err
	}
	return client.Options{
		Name:      cfg.ScreenName(),
		Connect:   dialAddr(cfg.Client.Connect),
		Server:    cfg.Client.Server,
		Last:      cfg.Client.Last,
		Secret:    secret,
		Reconnect: cfg.Client.Reconnect.Or(defaultReconnect),
		Swaps:     swaps,
		Version:   version(),
		Log:       log,

		SameCharacters: cfg.Client.SameCharacters(),
	}, nil
}

func applyClientFlags(opts *client.Options, f clientFlags) {
	if f.connect != "" {
		opts.Connect = dialAddr(f.connect)
	}
	if f.from != "" {
		opts.Server = f.from
	}
}

func runClient(args []string) error {
	f := parseClientFlags(args)

	cfg, err := config.Load(f.cfgPath)
	if err != nil {
		return err
	}
	if f.name != "" {
		cfg.Name = f.name
	}
	logger, closeLog, err := newLogger(f.verbose, f.logTo)
	if err != nil {
		return err
	}
	defer closeLog()

	opts, err := clientOptions(cfg, logger)
	if err != nil {
		return err
	}
	applyClientFlags(&opts, f)
	node := newNode(cfg, false, nil, logger)
	defer node.Close()
	opts.Share = node.Serve
	c, err := client.New(opts)
	if err != nil {
		return err
	}
	ctx, stop := signals()
	defer stop()
	if !f.inTray {
		return c.Run(ctx)
	}
	return withTray(ctx, "Jaywalk client: "+opts.Name, f.cfgPath, c.Run)
}
