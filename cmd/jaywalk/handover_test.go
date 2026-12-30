package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/marcelo-roman/jaywalk/internal/gui"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

const machinesYAML = `name: srv
secret_file: secret
server:
  double_tap: true
  cross_with_ctrl: true
  keyboard_layout: "00010416"
  screens:
    srv:
      right: cli
  machines:
    cli:
      label: Notebook
      hotkey: ctrl+alt+2
      pointer_speed: 2
      reverse_wheel: true
      keyboard: physical
      swap: ctrl-win
    tv:
      pointer_speed: 0.5
`

func TestTheSettingsOfAMachineBecomeRules(t *testing.T) {
	r := hotkeys(t, machinesYAML)
	if !r.DoubleTap || !r.WithCtrl || r.Layout != "00010416" {
		t.Errorf("got %+v", r)
	}
	cli := r.Machines["cli"]
	if cli.Label != "Notebook" || cli.Pointer != 2 || cli.Wheel != -1 || !cli.Physical || cli.Swaps[hid.LeftCtrl] != hid.LeftMeta {
		t.Errorf("cli got %+v", cli)
	}
	if tv := r.Machines["tv"]; tv.Pointer != 0.5 || tv.Wheel != 1 || tv.Physical || tv.Swaps != nil {
		t.Errorf("tv got %+v", tv)
	}
	if len(r.Jumps) != 1 || r.Jumps[0].Machine != "cli" || !slices.Contains(r.Jumps[0].Keys, hid.Num2) {
		t.Errorf("jumps are %+v", r.Jumps)
	}
}

func TestAWrongSettingOfAMachineIsReported(t *testing.T) {
	for _, wrong := range []string{"swap: ctrl-win", "hotkey: ctrl+alt+2"} {
		body := strings.Replace(machinesYAML, wrong, strings.SplitN(wrong, ":", 2)[0]+": nonsense", 1)
		if _, err := serverRules(load(t, body)); err == nil || !strings.Contains(err.Error(), "cli") {
			t.Errorf("%s: got %v", wrong, err)
		}
	}
}

func TestOneHandOverAtATime(t *testing.T) {
	var h handing
	waiting, ok := h.begin("cli")
	if !ok || h.state() != (gui.Leading{Machine: "cli", Phase: gui.LeadMoving}) {
		t.Fatalf("got %+v", h.state())
	}
	if _, again := h.begin("tv"); again {
		t.Error("a second one started in the middle of the first")
	}
	if h.asks("tv") {
		t.Error("nobody is asked in the middle of a hand-over")
	}
	h.answered("tv", wire.Ready{Port: 1})
	h.answered("cli", wire.Ready{Port: 24801})
	h.answered("cli", wire.Ready{Port: 2})
	if got := <-waiting.answer; got.Port != 24801 {
		t.Errorf("the answer of cli is the one that counts, got %+v", got)
	}
	h.end("cli", gui.LeadDone)
	h.forget(gui.Leading{Machine: "tv", Phase: gui.LeadDone})
	if h.state().Phase != gui.LeadDone {
		t.Error("only what was told is forgotten")
	}
	if h.forget(h.state()); h.state() != (gui.Leading{}) {
		t.Errorf("got %+v", h.state())
	}
}

func TestARefusalLastsAWhile(t *testing.T) {
	var h handing
	if !h.asks("cli") || h.asks("tv") {
		t.Fatal("one question at a time")
	}
	if machine, asked := h.answer(false); machine != "cli" || !asked {
		t.Fatalf("got %q %v", machine, asked)
	}
	if _, asked := h.answer(true); asked {
		t.Error("there is no question to answer twice")
	}
	if h.asks("cli") {
		t.Error("who was refused does not ask again right away")
	}
	if !h.asks("tv") {
		t.Error("another machine may ask")
	}
}
