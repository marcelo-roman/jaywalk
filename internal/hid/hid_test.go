package hid

import "testing"

func TestScanCodeRoundTrip(t *testing.T) {
	for _, u := range []Usage{A, Z, Num0, F12, Left, Delete, LeftMeta, RightAlt, KpEnter, Space} {
		sc, ok := ToScanCode(u)
		if !ok {
			t.Fatalf("usage %#x has no scan code", u)
		}
		back, ok := FromScanCode(sc.Code, sc.Extended)
		if !ok || back != u {
			t.Errorf("usage %#x -> %v -> %#x", u, sc, back)
		}
	}
}

func TestVirtualKeyRoundTrip(t *testing.T) {
	for _, u := range []Usage{A, Z, Num0, F12, Left, Delete, LeftMeta, RightAlt, KpEnter, Space} {
		vk, ok := ToVirtualKey(u)
		if !ok {
			t.Fatalf("usage %#x has no virtual key", u)
		}
		back, ok := FromVirtualKey(vk)
		if !ok || back != u {
			t.Errorf("usage %#x -> %#x -> %#x", u, vk, back)
		}
	}
}

func TestTablesAgree(t *testing.T) {
	for u := range toScan {
		if IsModifier(u) || u == NonUSHash {
			continue
		}
		if _, ok := toVK[u]; !ok {
			if _, expected := macMissing[u]; !expected {
				t.Errorf("usage %#x reaches Windows but not macOS", u)
			}
		}
	}
	for u := range toVK {
		if _, ok := toScan[u]; !ok {
			if _, expected := windowsMissing[u]; !expected {
				t.Errorf("usage %#x reaches macOS but not Windows", u)
			}
		}
	}
}

var macMissing = map[Usage]struct{}{
	PrintScreen: {}, ScrollLock: {}, Insert: {}, Application: {},
	Intl4: {}, MediaPlay: {}, MediaStop: {}, MediaPrevious: {}, MediaNext: {},
}

var windowsMissing = map[Usage]struct{}{
	Help: {}, KpEqual: {},
}

func TestNoTwoUsagesShareAScanCode(t *testing.T) {
	if len(fromScan) != len(toScan) {
		t.Errorf("%d usages collapse into %d scan codes", len(toScan), len(fromScan))
	}
	if len(fromVK) != len(toVK) {
		t.Errorf("%d usages collapse into %d virtual keys", len(toVK), len(fromVK))
	}
}

func TestModifierMask(t *testing.T) {
	if ModifierOf(LeftCtrl) != ModLeftCtrl || ModifierOf(RightMeta) != ModRightMeta {
		t.Fatal("the modifier bits are not in HID report order")
	}
	if ModifierOf(A) != 0 || IsModifier(A) {
		t.Fatal("a is not a modifier")
	}
}

func TestByName(t *testing.T) {
	for name, want := range map[string]Usage{
		"a": A, "z": Z, "0": Num0, "9": Num9, "f1": F1, "f12": F12,
		"ctrl": LeftCtrl, "cmd": LeftMeta, "option": LeftAlt, "esc": Escape,
	} {
		if got, ok := ByName(name); !ok || got != want {
			t.Errorf("ByName(%q) = %#x %v, want %#x", name, got, ok, want)
		}
	}
	for u := range toScan {
		if got, ok := ByName(Name(u)); Name(u) != "" && (!ok || got != u) {
			t.Errorf("%#x is called %q, which is %#x", u, Name(u), got)
		}
	}
	for _, u := range []Usage{A, L, Z, Num0, F1, F20, Space, Pause, ScrollLock} {
		if Name(u) == "" {
			t.Errorf("%#x has no name", u)
		}
	}
	if _, ok := ByName("banana"); ok {
		t.Error("banana is not a key")
	}
}

func TestEveryKeyReachesLinux(t *testing.T) {
	for _, table := range []map[Usage]uint16{toVK, toKeyCode} {
		for u := range table {
			if _, ok := ToKeyCode(u); !ok {
				t.Errorf("usage %#x has no key code", u)
			}
		}
	}
	for u := range toScan {
		if _, ok := ToKeyCode(u); !ok {
			t.Errorf("usage %#x reaches Windows but not Linux", u)
		}
	}
	seen := map[uint16]Usage{}
	for u, c := range toKeyCode {
		if other, twice := seen[c]; twice && u != NonUSHash && other != NonUSHash {
			t.Errorf("usages %#x and %#x share the key code %d", u, other, c)
		}
		seen[c] = u
	}
}

func TestTheKeysOfOtherCountriesAreKnown(t *testing.T) {
	for code, want := range map[uint16]Usage{0x73: Intl1, 0x7E: KpComma, 0x56: NonUSBSlash, 0x7D: Intl3, 0x70: Intl2, 0x79: Intl4, 0x7B: Intl5} {
		if got, ok := FromScanCode(code, false); !ok || got != want {
			t.Errorf("scan code %#x is %#x, want %#x", code, got, want)
		}
	}
	for code, u := range soundKeys {
		if _, ok := ToScanCode(u); !ok || IsModifier(u) {
			t.Errorf("the sound key %#x cannot be played on Windows", code)
		}
	}
}
