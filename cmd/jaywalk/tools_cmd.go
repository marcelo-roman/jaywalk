package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/finder"
	"github.com/marcelo-roman/jaywalk/internal/platform"
)

func runDiscover(args []string) error {
	fs := flag.NewFlagSet("discover", flag.ExitOnError)
	wait := fs.Duration("wait", 2*time.Second, "how long to listen for answers")
	verbose := fs.Bool("v", false, "say which interfaces the question went out of")
	fs.Parse(args)

	ctx, stop := signals()
	defer stop()

	log, _, err := newLogger(*verbose, "")
	if err != nil {
		return err
	}
	found := finder.Find(ctx, *wait, log)
	if len(found) == 0 {
		fmt.Println("no Jaywalk server answered on this network")
		return nil
	}
	for _, s := range found {
		from := "local network"
		if s.ByDNS {
			from = "DNS"
		}
		fmt.Printf("%-16s %-22s %s\n", s.Name, strings.Join(s.Addrs, " "), from)
	}
	return nil
}

func runTrust() error {
	if platform.Trusted(true) {
		fmt.Println("Jaywalk is already trusted to read and post input")
		return nil
	}
	fmt.Println("asked for permission. Allow jaywalk under System Settings >")
	fmt.Println("Privacy & Security > Accessibility, and it starts working on its own.")
	return nil
}

func runKeygen(args []string) error {
	fs := flag.NewFlagSet("keygen", flag.ExitOnError)
	out := fs.String("o", config.DefaultSecretFile(), "where to write the secret")
	force := fs.Bool("f", false, "overwrite a secret that is already there")
	fs.Parse(args)

	path := config.Expand(*out)
	if _, err := os.Stat(path); err == nil && !*force {
		return fmt.Errorf("%s already exists, pass -f to replace it", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	secret := config.NewSecret() + "\n"
	if err := os.WriteFile(path, []byte(secret), 0o600); err != nil {
		return err
	}
	fmt.Printf("wrote %s\ncopy this same file to every machine, or export it as JAYWALK_SECRET\n", path)
	return nil
}
