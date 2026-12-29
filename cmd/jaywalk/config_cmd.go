package main

import (
	"flag"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/gui"
	"github.com/marcelo-roman/jaywalk/internal/i18n"
)

func runConfig(args []string) error {
	fs := flag.NewFlagSet("config", flag.ExitOnError)
	cfgPath := fs.String("c", "", "config file to edit (default: the usual places)")
	fs.Parse(args)

	gui.Version = version()
	if cfg, err := config.Load(*cfgPath); err == nil {
		i18n.Use(cfg.Language)
	}
	ctx, stop := signals()
	defer stop()
	return gui.Open(ctx, *cfgPath, nil)
}
