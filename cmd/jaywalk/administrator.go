package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/assist"
	"github.com/marcelo-roman/jaywalk/internal/gui"
	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"github.com/marcelo-roman/jaywalk/internal/menu"
	"github.com/marcelo-roman/jaywalk/internal/platform"
	"github.com/marcelo-roman/jaywalk/internal/tray"
)

const lookForAdministrators = time.Second

type helping struct {
	link   atomic.Pointer[assist.Link]
	asking sync.Mutex
}

func (h *helping) capture() (platform.Capture, error) {
	link := h.link.Load()
	if link == nil {
		return nil, nil
	}
	near, err := platform.NewCapture()
	if err != nil {
		return nil, err
	}
	return link.Capture(near), nil
}

func (h *helping) injector() (platform.Injector, error) {
	link := h.link.Load()
	if link == nil {
		return nil, nil
	}
	near, err := platform.NewInjector()
	if err != nil {
		return nil, err
	}
	return link.Injector(near), nil
}

func (h *helping) close() {
	if link := h.link.Swap(nil); link != nil {
		link.Close()
	}
}

type notices map[string]bool

func (n notices) first(program string) bool {
	if n[program] {
		return false
	}
	n[program] = true
	return true
}

func (a *app) reachInstalled() {
	path := assist.Installed()
	if path == "" || assist.Privileged() {
		return
	}
	if err := a.reachWith(path, false); err != nil {
		a.log.Error("cannot control administrator windows", "helper", path, "err", err)
	}
}

func (a *app) reachWith(path string, asAdministrator bool) error {
	link, err := assist.Start(path, asAdministrator)
	if err != nil {
		return err
	}
	a.helping.link.Store(link)
	a.log.Info("controlling administrator windows", "helper", path)
	go func() {
		<-link.Done()
		if a.helping.link.CompareAndSwap(link, nil) && a.ctx.Err() == nil {
			a.log.Error("no longer controlling administrator windows", "err", assist.ErrLost)
			a.restart()
		}
	}()
	return nil
}

func (a *app) AllowAdministrator() {
	if !a.helping.asking.TryLock() {
		return
	}
	defer a.helping.asking.Unlock()
	path := assist.Beside()
	if path == "" || a.helping.link.Load() != nil {
		return
	}
	switch err := a.reachWith(path, true); {
	case errors.Is(err, assist.ErrRefused):
		a.log.Info("administrator windows stay out of reach", "why", err)
	case err != nil:
		a.log.Error("cannot control administrator windows", "err", err)
		tray.Say("Jaywalk", i18n.Current().AdministratorFailed, nil)
	default:
		a.restart()
		tray.Say("Jaywalk", i18n.Current().AdministratorAllowed, nil)
	}
}

func (a *app) followAdministrators(ctx context.Context) {
	if assist.Beside() == "" {
		return
	}
	told := notices{}
	t := time.NewTicker(lookForAdministrators)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if a.helping.link.Load() != nil || a.paused.Load() {
				continue
			}
			if program, blocked := assist.Blocked(); blocked && told.first(program) {
				tray.Say("Jaywalk", fmt.Sprintf(i18n.Current().AdministratorBlocks, program), a.AllowAdministrator)
			}
		}
	}
}

func (a *app) administrator() gui.Administrator {
	switch {
	case a.helping.link.Load() != nil:
		return gui.Allowed
	case assist.Beside() == "" || assist.Privileged():
		return gui.NeverAsks
	}
	return gui.Asks
}

func (a *app) administratorItem() []menu.Item {
	state := a.administrator()
	if state == gui.NeverAsks {
		return nil
	}
	on := state == gui.Allowed
	return []menu.Item{{Label: i18n.Current().ControlAdministrator, Checked: on, Off: on, Do: a.AllowAdministrator}}
}
