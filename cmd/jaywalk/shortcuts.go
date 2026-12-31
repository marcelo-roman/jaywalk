package main

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/gui"
	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"github.com/marcelo-roman/jaywalk/internal/layout"
	"github.com/marcelo-roman/jaywalk/internal/menu"
	"github.com/marcelo-roman/jaywalk/internal/platform"
	"github.com/marcelo-roman/jaywalk/internal/reach"
	"github.com/marcelo-roman/jaywalk/internal/setup"
	"github.com/marcelo-roman/jaywalk/internal/update"
)

const learnEvery = 20 * time.Second

func (a *app) Reach(machine string, way reach.Way) error {
	known := config.Machine{}
	if cfg, err := config.LoadOrNew(a.path); err == nil {
		known = cfg.Server.Machines[machine]
	}
	address := known.Reach()
	if r, _ := a.current(); r != nil && known.Address == "" {
		switch {
		case r.srv != nil:
			for _, m := range r.srv.Members() {
				if m.Machine == machine {
					address = hostOf(m.Address)
				}
			}
		case r.cli != nil:
			if _, server := r.cli.Status(); server == machine {
				address = hostOf(r.cli.Address())
			}
		}
	}
	err := reach.Open(way, address, known.Hardware)
	if err != nil {
		a.log.Info("a shortcut did not open", "machine", machine, "way", way, "err", err)
	}
	return err
}

func (a *app) Lock(machine string) {
	r, _ := a.current()
	if r != nil && r.srv != nil && machine != r.name {
		go r.srv.Lock(machine)
	}
	if machine == "" || r != nil && machine == r.name {
		platform.Lock()
	}
}

func (a *app) lockedHere() {
	r, _ := a.current()
	if r == nil || r.srv == nil {
		return
	}
	if cfg := r.cfg.Load(); cfg != nil && cfg.Server.LockTogether {
		a.log.Info("this machine was locked, locking the others")
		go r.srv.Lock("")
	}
}

func (a *app) learnAddresses(ctx context.Context, r *running) {
	t := time.NewTicker(learnEvery)
	defer t.Stop()
	seen := map[string]string{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		for _, m := range r.srv.Members() {
			host := hostOf(m.Address)
			if host == "" || seen[m.Machine] == host {
				continue
			}
			seen[m.Machine] = host
			hardware := reach.Hardware(host)
			err := setup.Adjust(a.path, m.Machine, func(known *config.Machine) {
				if known.Last = host; hardware != "" {
					known.Hardware = hardware
				}
			})
			if err != nil {
				a.log.Error("cannot keep the address of a machine", "machine", m.Machine, "err", err)
			}
		}
	}
}

func deskOf(text string) (*layout.Desk, []setup.Tile) {
	tiles := setup.OfText(text)
	d := layout.New()
	for _, t := range tiles {
		d.Put(t.Name, t.Place)
		d.Part(t.Name, t.Apart)
	}
	return d, tiles
}

func (a *app) offerFrom(r *running) func(screen string, side geom.Side, at geom.Point) {
	return func(screen string, side geom.Side, at geom.Point) {
		d, tiles := deskOf(r.srv.Arrangement())
		a.offer(r, tiles, setup.MachineOf(screen, d.Has), side, at)
	}
}

func (a *app) offerBeyond(r *running) func(side geom.Side, at geom.Point) {
	return func(side geom.Side, at geom.Point) {
		d, tiles := deskOf(r.cli.Arrangement())
		area := r.cli.Area()
		screen := layout.PartOf(r.name, max(slices.Index(platform.Monitors(), area), 0))
		here, ok := d.Place(screen)
		if !ok || area.Empty() {
			return
		}
		open := func(name string) bool {
			return slices.ContainsFunc(tiles, func(t setup.Tile) bool { return t.Name == name && t.Online && !t.Paused })
		}
		next, _, ok := d.Next(screen, side, geom.Project(at, area, here), open)
		if machine := setup.MachineOf(next, d.Has); ok && machine != r.name {
			a.offer(r, tiles, machine, side, at)
		}
	}
}

func (a *app) offer(r *running, tiles []setup.Tile, machine string, side geom.Side, at geom.Point) {
	if cfg := r.cfg.Load(); cfg == nil || !cfg.Share.TakesFiles() || a.paused.Load() {
		return
	}
	label := machine
	for _, t := range tiles {
		if t.Name == machine {
			label = t.Label
		}
	}
	gui.OfferEdge(gui.Edge{Machine: machine, Label: label, Side: side, At: at, Send: a.SendFiles})
}

func (a *app) menu() []menu.Item {
	w := i18n.Current()
	items := []menu.Item{{Label: w.Open, Do: a.open, Main: true}, menu.Line}
	r, _ := a.current()
	if r != nil && r.srv != nil {
		d, tiles := deskOf(r.srv.Arrangement())
		for _, t := range tiles {
			if setup.MachineOf(t.Name, d.Has) != t.Name || t.Name == r.name {
				continue
			}
			items = append(items, menu.Item{
				Label: fmt.Sprintf(w.GoTo, t.Label), Checked: t.Active, Off: !t.Online || t.Paused || t.Apart || a.paused.Load(),
				Do: func() { a.Visit(t.Name) },
			})
		}
		items = append(items, menu.Item{Label: w.BringMouse, Off: r.srv.Active() == r.name, Do: func() { a.Visit(r.name) }}, menu.Line)
	}
	items = append(items, a.sendItem(r)...)
	pause := menu.Item{Label: w.Pause, Do: func() { a.Pause(true) }}
	if a.paused.Load() {
		pause = menu.Item{Label: w.Resume, Do: func() { a.Pause(false) }}
	}
	items = append(items, pause)
	if r != nil && r.srv != nil && len(r.srv.Members()) > 0 {
		items = append(items, menu.Item{Label: w.LockAll, Do: func() { a.Lock("") }})
	}
	items = append(items, a.administratorItem()...)
	items = append(items, menu.Line)
	if cfg, err := config.LoadOrNew(a.path); err == nil {
		shared := cfg.Share.SharesClipboard()
		items = append(items, menu.Item{Label: w.Clipboard, Checked: shared, Do: func() { a.shareClipboard(!shared) }},
			menu.Item{Label: w.ReceivedFiles, Do: func() { gui.OpenReceived(cfg.Share.Folder) }})
	}
	items = append(items, menu.Line, menu.Item{Label: w.SeeTour, Do: func() { a.openAt(gui.AtTour) }},
		menu.Item{Label: w.Diagnosis, Do: func() { a.openAt(gui.AtDiagnosis) }},
		menu.Item{Label: w.Settings, Do: func() { a.openAt(gui.AtSettings) }})
	if s := a.updates.State(); !s.ByHand && (s.Phase == update.Found || s.Phase == update.Ready) {
		items = append(items, menu.Line, menu.Item{Label: fmt.Sprintf(w.InstallVersion, s.Version), Do: a.InstallUpdate})
	}
	return items
}

func (a *app) shareClipboard(on bool) {
	err := setup.Change(a.path, func(c *config.Config) error {
		c.Share.Clipboard = &on
		return nil
	})
	if err != nil {
		a.log.Error("cannot save the settings", "err", err)
		return
	}
	a.Saved()
}

func (a *app) sendItem(r *running) []menu.Item {
	if r == nil || a.paused.Load() {
		return nil
	}
	var arrangement string
	switch {
	case r.srv != nil:
		arrangement = r.srv.Arrangement()
	case r.cli != nil:
		arrangement = r.cli.Arrangement()
	}
	var to []menu.Item
	d, tiles := deskOf(arrangement)
	for _, t := range tiles {
		if setup.MachineOf(t.Name, d.Has) != t.Name || t.Name == r.name || !t.Online || t.Paused || t.Apart {
			continue
		}
		to = append(to, menu.Item{Label: t.Label, Do: func() {
			if paths := gui.PickFiles(); len(paths) > 0 {
				a.SendFiles(t.Name, paths)
			}
		}})
	}
	if len(to) == 0 {
		return nil
	}
	return []menu.Item{{Label: i18n.Current().SendFiles, Items: to}, menu.Line}
}
