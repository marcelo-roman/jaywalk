package main

import (
	"flag"

	"flit/internal/gui"
)

func runConfig(args []string) error {
	fs := flag.NewFlagSet("config", flag.ExitOnError)
	cfgPath := fs.String("c", "", "config file to edit (default: the usual places)")
	fs.Parse(args)

	gui.Version = version()
	ctx, stop := signals()
	defer stop()
	return gui.Open(ctx, *cfgPath, nil)
}
