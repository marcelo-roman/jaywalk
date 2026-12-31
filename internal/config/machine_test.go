package config

import (
	"strings"
	"testing"

	"github.com/marcelo-roman/jaywalk/internal/hid"
)

func TestTheSpeedsOfAMachineHaveLimits(t *testing.T) {
	for _, c := range []struct {
		m              Machine
		pointer, wheel float64
	}{
		{Machine{}, 1, 1},
		{Machine{Pointer: 2, Wheel: 0.5, Reverse: true}, 2, -0.5},
		{Machine{Pointer: -3, Wheel: 900}, slowest, fastest},
	} {
		if p, w := c.m.Speeds(); p != c.pointer || w != c.wheel {
			t.Errorf("%+v: got %v and %v", c.m, p, w)
		}
	}
}

func TestTheSwapOfAMachineLeavesAltGrAlone(t *testing.T) {
	swaps, err := Machine{Swap: SwapAltWin}.Swaps()
	if err != nil || swaps[hid.LeftAlt] != hid.LeftMeta || swaps[hid.LeftMeta] != hid.LeftAlt || swaps[hid.RightAlt] != hid.None {
		t.Errorf("got %v, %v", swaps, err)
	}
	if swaps, _ = (Machine{Swap: SwapCtrlWin}).Swaps(); swaps[hid.RightCtrl] != hid.RightMeta || len(swaps) != 4 {
		t.Errorf("got %v", swaps)
	}
	if swaps, err = (Machine{}).Swaps(); swaps != nil || err != nil {
		t.Errorf("got %v, %v", swaps, err)
	}
	if _, err = (Machine{Swap: "shift-f1"}).Swaps(); err == nil {
		t.Error("want an error")
	}
}

func TestANameThatIsWrittenByHandFitsInALine(t *testing.T) {
	for in, want := range map[string]string{
		"  Living \t room\nlamp ": "Living room lamp",
		"\x00\x01":                "",
		"Café is 100%":            "Café is 100%",
		strings.Repeat("ã", 90):   strings.Repeat("ã", longestLabel),
	} {
		if got := Label(in); got != want {
			t.Errorf("%q became %q", in, got)
		}
	}
}
