package main

import (
	"strings"
	"time"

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
