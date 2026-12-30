package main

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"sync"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/gui"
	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"github.com/marcelo-roman/jaywalk/internal/platform"
	"github.com/marcelo-roman/jaywalk/internal/setup"
	"github.com/marcelo-roman/jaywalk/internal/stats"
	"github.com/marcelo-roman/jaywalk/internal/tray"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

const (
	handOverWait = 10 * time.Second
	flushFor     = 400 * time.Millisecond
	refusedFor   = time.Minute
	toldFor      = 8 * time.Second
)

type awaited struct {
	machine string
	answer  chan wire.Ready
}

type handing struct {
	mu      sync.Mutex
	now     gui.Leading
	busy    bool
	waiting *awaited
	refused map[string]time.Time
}

func (h *handing) state() gui.Leading {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.now
}

func (h *handing) show(machine string, phase gui.LeadPhase) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.now = gui.Leading{Machine: machine, Phase: phase}
}

func (h *handing) begin(machine string) (*awaited, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.busy {
		return nil, false
	}
	h.busy, h.waiting = true, &awaited{machine: machine, answer: make(chan wire.Ready, 1)}
	h.now = gui.Leading{Machine: machine, Phase: gui.LeadMoving}
	return h.waiting, true
}

func (h *handing) end(machine string, phase gui.LeadPhase) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.busy, h.waiting = false, nil
	h.now = gui.Leading{Machine: machine, Phase: phase}
}

func (h *handing) forget(told gui.Leading) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.now == told {
		h.now = gui.Leading{}
	}
}

func (a *app) conclude(machine string, phase gui.LeadPhase) {
	a.handing.end(machine, phase)
	w := i18n.Current()
	text := ""
	switch r, _ := a.current(); {
	case phase == gui.LeadDone && r != nil && r.name == machine:
		text = w.NowLeadsHere
	case phase == gui.LeadDone:
		text = fmt.Sprintf(w.NowLeads, machine)
	case phase == gui.LeadRefused:
		text = fmt.Sprintf(w.LeadRefused, machine)
	case phase == gui.LeadFailed:
		text = fmt.Sprintf(w.LeadFailed, machine)
	}
	if text != "" && !gui.Showing() {
		tray.Say("Jaywalk", text, a.open)
	}
	time.AfterFunc(toldFor, func() { a.handing.forget(gui.Leading{Machine: machine, Phase: phase}) })
}

func (h *handing) answered(machine string, answer wire.Ready) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if w := h.waiting; w != nil && w.machine == machine {
		select {
		case w.answer <- answer:
		default:
		}
	}
}

func (h *handing) asks(machine string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.busy || h.now.Phase == gui.LeadAsked || time.Since(h.refused[machine]) < refusedFor {
		return false
	}
	h.now = gui.Leading{Machine: machine, Phase: gui.LeadAsked}
	return true
}

func (h *handing) answer(yes bool) (machine string, asked bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	machine, asked = h.now.Machine, h.now.Phase == gui.LeadAsked
	if h.now = (gui.Leading{}); asked && !yes {
		if h.refused == nil {
			h.refused = map[string]time.Time{}
		}
		h.refused[machine] = time.Now()
	}
	return machine, asked
}

func (a *app) Lead(machine string) {
	r, _ := a.current()
	switch {
	case r == nil:
	case r.srv != nil && machine != r.name:
		go a.handOver(r, machine)
	case r.cli != nil && machine == r.name:
		_, server := r.cli.Status()
		if !r.cli.Ask() {
			a.conclude(server, gui.LeadFailed)
			return
		}
		a.handing.show(server, gui.LeadWaiting)
	}
}

func (a *app) AnswerLead(yes bool) {
	machine, asked := a.handing.answer(yes)
	r, _ := a.current()
	if !asked || r == nil || r.srv == nil {
		return
	}
	if yes {
		go a.handOver(r, machine)
		return
	}
	go r.srv.Refuse(machine)
}

func (a *app) DismissLead() { a.handing.show("", gui.LeadIdle) }

func (a *app) askedToLead(r *running, machine string) {
	if !a.handing.asks(machine) {
		go r.srv.Refuse(machine)
		return
	}
	a.log.Info("a machine asks for the mouse and keyboard", "machine", machine)
	if !gui.Showing() {
		tray.Say("Jaywalk", fmt.Sprintf(i18n.Current().WantsToLead, machine), a.open)
	}
	go a.open()
}

var errSilent = errors.New("the machine did not answer")

func (a *app) handOver(r *running, machine string) {
	waiting, ok := a.handing.begin(machine)
	if !ok {
		return
	}
	address, err := a.passTo(r, machine, waiting)
	if err != nil {
		a.log.Error("the mouse and keyboard stayed here", "machine", machine, "err", err)
		a.conclude(machine, gui.LeadFailed)
		a.Did(stats.RoleChanged, stats.Failed)
		return
	}
	a.log.Info("another machine has the mouse and keyboard now", "machine", machine, "at", address)
	a.conclude(machine, gui.LeadDone)
	a.Did(stats.RoleChanged, stats.Done)
	a.Saved()
}

func (a *app) passTo(r *running, machine string, waiting *awaited) (address string, err error) {
	host := ""
	for _, m := range r.srv.Members() {
		if m.Machine == machine {
			host = hostOf(m.Address)
		}
	}
	if host == "" {
		return "", errSilent
	}
	plan, err := setup.HandOver(a.path, machine, platform.Monitors())
	if err != nil {
		return "", err
	}
	r.srv.Lead(machine, plan)
	var answer wire.Ready
	select {
	case answer = <-waiting.answer:
	case <-time.After(handOverWait):
		return "", errSilent
	case <-r.ctx.Done():
		return "", r.ctx.Err()
	}
	if answer.Error != "" {
		return "", errors.New(answer.Error)
	}
	address = net.JoinHostPort(host, strconv.Itoa(int(answer.Port)))
	r.srv.Move(machine, address)
	time.Sleep(flushFor)
	return address, setup.Yield(a.path, machine, address)
}

func (a *app) takeOver(r *running) func(server string, plan []byte) (uint16, error) {
	return func(server string, plan []byte) (uint16, error) {
		listen, err := setup.Lead(a.path, server, plan)
		if err != nil {
			return 0, err
		}
		a.conclude(r.name, gui.LeadDone)
		a.Did(stats.RoleChanged, stats.Done)
		time.AfterFunc(joinedFor, a.Saved)
		return portOf(listenAddr("", listen)), nil
	}
}

func (a *app) follow(server, address string) {
	if err := setup.Moved(a.path, server, address); err != nil {
		a.log.Error("cannot follow the new server", "server", server, "err", err)
		return
	}
	a.conclude(server, gui.LeadDone)
	time.AfterFunc(joinedFor, a.Saved)
}

func (a *app) refused(r *running) func() {
	return func() {
		if now := a.handing.state(); now.Phase == gui.LeadWaiting {
			a.conclude(now.Machine, gui.LeadRefused)
		}
	}
}
