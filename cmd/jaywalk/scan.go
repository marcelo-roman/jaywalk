package main

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/finder"
	"github.com/marcelo-roman/jaywalk/internal/gui"
	"github.com/marcelo-roman/jaywalk/internal/platform"
)

const scanFor = 2500 * time.Millisecond

func (a *app) Scan() {
	if a.scanning.Swap(true) {
		return
	}
	go func() {
		defer a.scanning.Store(false)
		name, number := systemVersion()
		s := gui.Scan{System: strings.TrimSpace(name + " " + number), Address: gui.Address(), Firewall: gui.Firewall()}
		_, s.Held = platform.Confinement()
		s.Found = finder.Find(a.ctx, scanFor, a.log)
		s.At = time.Now()
		a.scan.Store(&s)
	}()
}

func (a *app) scanned() gui.Scan {
	s := gui.Scan{}
	if last := a.scan.Load(); last != nil {
		s = *last
	}
	s.Running = a.scanning.Load()
	return s
}

func filesList(path string) string {
	if path == "" {
		path = config.Find()
	}
	return filepath.Join(filepath.Dir(config.Expand(path)), "files.json")
}

func (a *app) CheckFiles() {
	if a.checking.Swap(true) {
		return
	}
	go func() {
		defer a.checking.Store(false)
		a.files.Check()
	}()
}

func (a *app) ClearFiles() error { return a.files.Clear() }
