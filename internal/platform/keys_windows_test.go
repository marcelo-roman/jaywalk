package platform

import (
	"testing"

	"github.com/marcelo-roman/jaywalk/internal/hid"
)

func TestAKeyWithoutAScanCodeIsFoundByItsVirtualKey(t *testing.T) {
	c := &winCapture{}
	for key, want := range map[uint32]hid.Usage{
		0x41: hid.A, 0x0D: hid.Enter, 0x70: hid.F1, 0x25: hid.Left, 0x2E: hid.Delete, 0x27: hid.Right, 0x21: hid.PageUp, 0x61: hid.Kp1, 0x5B: hid.LeftMeta,
		0xA0: hid.LeftShift, 0xA1: hid.RightShift, 0xA3: hid.RightCtrl, 0x90: hid.NumLock,
		0x2C: hid.PrintScreen, 0x13: hid.Pause, 0xA6: hid.BrowserBack, 0xB7: hid.Calculator,
	} {
		if got, ok := c.usageOf(&kbdLLHook{VkCode: key}); !ok || got != want {
			t.Errorf("the virtual key %#x is %#x %v, want %#x", key, got, ok, want)
		}
	}
}

func TestACharacterWithoutAKeyIsNotAKey(t *testing.T) {
	c := &winCapture{}
	if got, ok := c.usageOf(&kbdLLHook{VkCode: 0xE7, ScanCode: 0x41}); ok {
		t.Errorf("a character packet is the key %#x", got)
	}
	if got, ok := c.usageOf(&kbdLLHook{VkCode: 0xE7}); ok {
		t.Errorf("a character packet without a scan code is the key %#x", got)
	}
}

func TestTheHookReadsTheRightShiftAndNumLock(t *testing.T) {
	c := &winCapture{}
	for _, k := range []struct {
		hook kbdLLHook
		want hid.Usage
	}{
		{kbdLLHook{VkCode: 0xA1, ScanCode: 0x36, Flags: llkhfExtended}, hid.RightShift},
		{kbdLLHook{VkCode: 0xA1, ScanCode: 0x36, Flags: llkhfExtended | llkhfUp}, hid.RightShift},
		{kbdLLHook{VkCode: 0x90, ScanCode: 0x45, Flags: llkhfExtended}, hid.NumLock},
		{kbdLLHook{VkCode: 0x03, ScanCode: 0x46, Flags: llkhfExtended}, hid.Pause},
		{kbdLLHook{VkCode: 0x2C, ScanCode: 0x54}, hid.PrintScreen},
	} {
		if got, ok := c.usageOf(&k.hook); !ok || got != k.want {
			t.Errorf("%+v is %#x %v, want %#x", k.hook, got, ok, k.want)
		}
	}
	if got, ok := c.usageOf(&kbdLLHook{VkCode: 0xA0, ScanCode: 0x22A}); ok {
		t.Errorf("a shift that Windows made up is the key %#x", got)
	}
}

func TestAKeyThatIsNoLongerPressedIsReleased(t *testing.T) {
	events := make(chan Event, 8)
	c := &winCapture{events: events, held: map[hid.Usage]uint32{hid.LeftCtrl: 0xA2, hid.LeftAlt: 0}, mods: hid.ModLeftCtrl | hid.ModLeftAlt}
	c.liftLost(0xA2)
	if len(events) != 0 {
		t.Fatalf("the key of the event itself was released: %+v", <-events)
	}
	c.liftLost(0)
	if len(events) != 1 {
		t.Fatalf("%d keys were released, want only the one that Windows knows about", len(events))
	}
	if e := <-events; e.Usage != hid.LeftCtrl || e.Down || c.mods != hid.ModLeftAlt {
		t.Errorf("got %+v, modifiers %b", e, c.mods)
	}
	c.liftAll()
	if e := <-events; e.Usage != hid.LeftAlt || e.Down || c.mods != 0 || len(c.held) != 0 {
		t.Errorf("got %+v, modifiers %b", e, c.mods)
	}
}
