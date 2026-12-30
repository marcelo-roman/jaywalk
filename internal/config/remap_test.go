package config

import (
	"errors"
	"maps"
	"testing"

	"github.com/marcelo-roman/jaywalk/internal/hid"
)

func TestAKeyIsMappedToAnother(t *testing.T) {
	got, err := Machine{Remap: "CapsLock = escape, menu=rightmeta,scan-e05f = f13"}.Swaps()
	want := map[hid.Usage]hid.Usage{hid.CapsLock: hid.Escape, hid.Application: hid.RightMeta, hid.Raw(0x5F, true): hid.F13}
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestAMappedKeyWinsOverASwap(t *testing.T) {
	got, err := Machine{Swap: SwapCtrlWin, Remap: "ctrl = alt"}.Swaps()
	if err != nil || got[hid.LeftCtrl] != hid.LeftAlt || got[hid.LeftMeta] != hid.LeftCtrl || got[hid.RightCtrl] != hid.RightMeta {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestAMappingThatCannotBeReadIsRefused(t *testing.T) {
	var unknown *UnknownKeyError
	if _, err := ParseRemap("capslock = banana"); !errors.As(err, &unknown) || unknown.Name != "banana" {
		t.Errorf("got %v", err)
	}
	for _, text := range []string{"capslock", "a = b,", "= a", "a = ", string(make([]byte, 600))} {
		if got, err := ParseRemap(text); err == nil {
			t.Errorf("%q was read as %v", text, got)
		}
	}
	for _, text := range []string{"", "  "} {
		if got, err := ParseRemap(text); err != nil || got != nil {
			t.Errorf("%q is no mapping, got %v, %v", text, got, err)
		}
	}
}
