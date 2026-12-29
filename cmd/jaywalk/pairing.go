package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/finder"
	"github.com/marcelo-roman/jaywalk/internal/layout"
	"github.com/marcelo-roman/jaywalk/internal/pair"
	"github.com/marcelo-roman/jaywalk/internal/setup"
)

type pairing struct {
	connected func(machine string) bool
	saved     func()
	asked     func()
	joined    func()
	free      func() bool
}

func roomOptions(cfg *config.Config, path string, log *slog.Logger, p pairing) pair.Options {
	port := uint16(0)
	if cfg.IsServer() {
		port = portOf(listenAddr("", cfg.Server.Listen))
	}
	return pair.Options{
		Name: cfg.ScreenName(), Version: version(), Server: cfg.IsServer(), Port: port, Log: log,
		Asked: p.asked, Joined: p.joined, Free: p.free,
		Grant: func(machine string) (key string, err error) {
			if p.connected(machine) {
				return "", pair.ErrTaken
			}
			err = setup.Change(path, func(c *config.Config) error {
				keys, err := c.Keys()
				if err != nil {
					return err
				}
				if other := layout.Clash(machine, append(slices.Collect(maps.Keys(keys)), c.ScreenName())); other != "" {
					return fmt.Errorf("the name %s is too close to %s, rename one of the two", machine, other)
				}
				key, err = c.Welcome(machine)
				return err
			})
			if err == nil {
				p.saved()
			}
			return key, err
		},
		Revoke: func(machine string) {
			err := setup.Change(path, func(c *config.Config) error { return c.DropKey(machine) })
			if err != nil {
				log.Error("cannot take the key back", "machine", machine, "err", err)
			}
			p.saved()
		},
		Keep: func(server, key, address string) error {
			return setup.Change(path, func(c *config.Config) error { return c.Follow(server, key, address) })
		},
	}
}

func alone(cfg *config.Config) bool {
	me := cfg.ScreenName()
	d, err := cfg.Layout(me)
	if err != nil {
		return false
	}
	for _, name := range d.Names() {
		if setup.MachineOf(name, d.Has) != me {
			return false
		}
	}
	return true
}

func portOf(address string) uint16 {
	n, _ := strconv.ParseUint(address[strings.LastIndex(address, ":")+1:], 10, 16)
	return uint16(n)
}

func waitingAt(cfg *config.Config, log *slog.Logger) func(context.Context) []finder.Found {
	written := cfg.Client.Connect
	if strings.EqualFold(written, "auto") {
		written = ""
	}
	return func(ctx context.Context) []finder.Found {
		var out []finder.Found
		if addrs := finder.Written(written); len(addrs) > 0 {
			out = append(out, finder.Found{Addrs: addrs})
		}
		for _, f := range finder.Find(ctx, 1500*time.Millisecond, log) {
			if cfg.Client.Paired == "" || strings.EqualFold(cfg.Client.Paired, f.Name) {
				out = append(out, f)
			}
		}
		return out
	}
}

func runPair(args []string) error {
	fs := flag.NewFlagSet("pair", flag.ExitOnError)
	cfgPath := fs.String("c", "", "config file (default: jaywalk.yaml in the user config dir)")
	connect := fs.String("connect", "", "address of the server, when it does not show up on its own")
	fs.Parse(args)

	path := *cfgPath
	if path == "" {
		path = config.Find()
	}
	cfg, err := config.Load(path)
	if errors.Is(err, os.ErrNotExist) {
		cfg, err = &config.Config{}, nil
	}
	if err != nil {
		return err
	}
	if *connect != "" {
		cfg.Client.Connect = *connect
	}
	cfg.Role, cfg.Client.Paired = config.RoleClient, ""

	ctx, stop := signals()
	defer stop()
	log, _, err := newLogger(false, os.DevNull)
	if err != nil {
		return err
	}
	joined := make(chan struct{})
	opts := roomOptions(cfg, path, log, pairing{joined: func() { close(joined) }})
	room := pair.New(opts)
	go room.Visit(ctx, waitingAt(cfg, log), func() bool { return false })

	fmt.Printf("this machine is %s\non the machine that has the mouse and keyboard, open Jaywalk and click Add machine\n", opts.Name)
	return converse(ctx, room, joined, bufio.NewScanner(os.Stdin))
}

func converse(ctx context.Context, room *pair.Room, joined <-chan struct{}, in *bufio.Scanner) error {
	lines := make(chan string)
	go func() {
		for in.Scan() {
			lines <- strings.ToLower(strings.TrimSpace(in.Text()))
		}
	}()
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	before := pair.Idle
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-joined:
			fmt.Printf("done, this machine follows %s now. Start it with: jaywalk client\n", room.State().With.Name)
			return nil
		case line := <-lines:
			if room.State().Phase == pair.Asked {
				room.Answer(line == "y" || line == "yes")
			}
		case <-t.C:
			s := room.State()
			if s.Phase == before {
				continue
			}
			before = s.Phase
			switch s.Phase {
			case pair.Asked:
				fmt.Printf("%s (%s) wants to control this machine\nit must show this same code: %s\naccept? [y/N] ", s.With.Name, s.With.Address, spaced(s.Code))
			case pair.Trusting:
				fmt.Printf("now confirm on %s\n", s.With.Name)
			case pair.Cancelled:
				fmt.Println("cancelled on the other machine")
			case pair.Failed:
				fmt.Println("it did not work:", s.Err)
			}
		}
	}
}

func spaced(code string) string { return code[:len(code)/2] + " " + code[len(code)/2:] }
