package main

import (
	"crypto/rand"
	"encoding/base64"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/marcelo-roman/pointerdeck/internal/config"
	"github.com/marcelo-roman/pointerdeck/internal/mdns"
	"github.com/marcelo-roman/pointerdeck/internal/platform"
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
	found, err := mdns.Browse(ctx, *wait, log)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		fmt.Println("no Pointerdeck server answered on this network")
		return nil
	}
	for _, s := range found {
		fmt.Printf("%-16s %-22s %s\n", s.Instance, s.Addr(), s.Text["screens"])
	}
	return nil
}

func runTrust() error {
	if platform.Trusted(true) {
		fmt.Println("Pointerdeck is already trusted to read and post input")
		return nil
	}
	fmt.Println("asked for permission. Allow pointerdeck under System Settings >")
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
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	secret := base64.RawStdEncoding.EncodeToString(key) + "\n"
	if err := os.WriteFile(path, []byte(secret), 0o600); err != nil {
		return err
	}
	fmt.Printf("wrote %s\ncopy this same file to every machine, or export it as POINTERDECK_SECRET\n", path)
	return nil
}
