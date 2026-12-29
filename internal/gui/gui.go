package gui

import (
	"context"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/client"
	"github.com/marcelo-roman/jaywalk/internal/finder"
	"github.com/marcelo-roman/jaywalk/internal/pair"
	"github.com/marcelo-roman/jaywalk/internal/share"
	"github.com/marcelo-roman/jaywalk/internal/stats"
	"github.com/marcelo-roman/jaywalk/internal/update"
)

var Version = "dev"

type Link uint8

const (
	NotRunning Link = iota
	Starting
	Searching
	Linked
)

type Machine struct {
	Name    string
	Address string
	Version string
	Delay   time.Duration
}

type Status struct {
	Link    Link
	Problem client.Problem
	Server  string
	Paused  bool

	Arrangement string
	Machines    []Machine
	Others      []string

	Nearby   []pair.Peer
	Pairing  pair.State
	Unpaired bool

	Found   []finder.Found
	Looking bool

	Transfers []share.Transfer
	Update    update.State
	CanCount  bool
}

type App interface {
	Status() Status
	Saved()
	Pause(on bool)
	Visit(screen string)
	SendFiles(machine string, paths []string)
	Cancel(transfer int)
	Look()
	Invite(machine string)
	Answer(yes bool)
	Dismiss()
	CheckForUpdate()
	InstallUpdate()
	Viewed(p stats.Page)
	Did(a stats.Action, o stats.Outcome)
}

type nobody struct{}

func (nobody) Status() Status                  { return Status{} }
func (nobody) Saved()                          {}
func (nobody) Pause(bool)                      {}
func (nobody) Visit(string)                    {}
func (nobody) SendFiles(string, []string)      {}
func (nobody) Cancel(int)                      {}
func (nobody) Look()                           {}
func (nobody) Invite(string)                   {}
func (nobody) Answer(bool)                     {}
func (nobody) Dismiss()                        {}
func (nobody) CheckForUpdate()                 {}
func (nobody) InstallUpdate()                  {}
func (nobody) Viewed(stats.Page)               {}
func (nobody) Did(stats.Action, stats.Outcome) {}

func Open(ctx context.Context, configPath string, app App) error {
	if app == nil {
		app = nobody{}
	}
	return open(ctx, configPath, app)
}

func Showing() bool { return showing() }
