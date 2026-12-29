package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/marcelo-roman/pointerdeck/internal/config"
	"github.com/marcelo-roman/pointerdeck/internal/geom"
	"github.com/marcelo-roman/pointerdeck/internal/mdns"
	"github.com/marcelo-roman/pointerdeck/internal/platform"
)

func runDoctor(args []string) error {
	fs := flag.NewFlagSet("doctor", flag.ExitOnError)
	cfgPath := fs.String("c", "", "config file")
	fs.Parse(args)

	w := os.Stdout
	reportBuild(w)

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Fprintln(w, "config  BROKEN:", err)
		return nil
	}
	fmt.Fprintln(w, "screen ", cfg.ScreenName())
	reportSecret(w, cfg)
	reportLayout(w, cfg)

	if !reportInput(w) {
		return nil
	}

	ctx, stop := signals()
	defer stop()
	reportNetwork(ctx, w)
	return nil
}

func reportBuild(w io.Writer) {
	fmt.Fprintf(w, "version %s on %s/%s\n", version(), runtime.GOOS, runtime.GOARCH)
}

func reportSecret(w io.Writer, cfg *config.Config) {
	if _, err := cfg.ResolveSecret(); err != nil {
		fmt.Fprintln(w, "secret  MISSING:", err)
		return
	}
	fmt.Fprintln(w, "secret  found")
}

func reportLayout(w io.Writer, cfg *config.Config) {
	if len(cfg.Server.Screens) == 0 {
		return
	}
	l, err := cfg.Layout(cfg.ScreenName())
	if err != nil {
		fmt.Fprintln(w, "layout  BROKEN:", err)
		return
	}
	fmt.Fprintln(w, "layout ", strings.Join(l.Names(), " "))
	for _, n := range l.Names() {
		for _, link := range sortedLinks(l.Links(n)) {
			fmt.Fprintf(w, "        %s %s of %s\n", link.to, link.side, n)
		}
	}
}

type link struct{ side, to string }

func sortedLinks(links map[geom.Side]string) []link {
	out := make([]link, 0, len(links))
	for side, to := range links {
		out = append(out, link{side: side.String(), to: to})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].side < out[j].side })
	return out
}

func reportInput(w io.Writer) bool {
	if !platform.Trusted(platform.Interactive()) {
		fmt.Fprintln(w, "input   NOT ALLOWED: open System Settings > Privacy & Security >")
		fmt.Fprintln(w, "        Accessibility, remove any older Pointerdeck entry with the minus")
		fmt.Fprintln(w, "        button, then add this binary and switch it on")
		return false
	}
	in, err := platform.NewInjector()
	if err != nil {
		fmt.Fprintln(w, "input   BROKEN:", err)
		return false
	}
	defer in.Close()

	b := in.Bounds()
	fmt.Fprintf(w, "desktop %dx%d at %d,%d\n", b.W, b.H, b.X, b.Y)
	for i, t := range platform.Monitors() {
		fmt.Fprintf(w, "monitor %d: %dx%d at %d,%d\n", i+1, t.W, t.H, t.X, t.Y)
	}
	reportConfinement(w)
	fmt.Fprintln(w, "input   ok")
	return true
}

func reportConfinement(w io.Writer) {
	box, held := platform.Confinement()
	if !held {
		return
	}
	fmt.Fprintf(w, "cursor  HELD by another program, %dx%d from %d,%d\n", box.W, box.H, box.X, box.Y)
	fmt.Fprintln(w, "        while that lasts, moving the pointer from here changes nothing:")
	fmt.Fprintln(w, "        the system takes the call and pins the cursor anyway.")
	fmt.Fprintln(w, "        Synergy, Barrier and the like do this. Stop theirs first.")
}

func reportNetwork(ctx context.Context, w io.Writer) {
	found, err := mdns.Browse(ctx, 2*time.Second, nil)
	if err != nil || len(found) == 0 {
		fmt.Fprintln(w, "network no Pointerdeck server answered")
		return
	}
	for i, s := range found {
		label := "network"
		if i > 0 {
			label = ""
		}
		fmt.Fprintf(w, "%-7s %s\n", label, s.String())
	}
}
