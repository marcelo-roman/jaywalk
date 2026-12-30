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
	PrintScreen: {}, ScrollLock: {},
	Intl4: {}, MediaPlay: {}, MediaStop: {}, MediaPrevious: {}, MediaNext: {},
	BrowserHome: {}, BrowserBack: {}, BrowserForward: {}, BrowserStop: {}, BrowserSearch: {},
	BrowserRefresh: {}, BrowserFavorites: {}, Mail: {}, MediaSelect: {}, Computer: {}, Calculator: {},
	F21: {}, F22: {}, F23: {}, F24: {}, Lang1: {}, Lang2: {}, Lang3: {}, Lang4: {},
}

var windowsMissing = map[Usage]struct{}{
	KpEqual: {},
}

func TestNoTwoUsagesShareAScanCode(t *testing.T) {
	if len(fromScan) != len(toScan)+len(alsoScan) {
		t.Errorf("%d usages and %d other scan codes collapse into %d scan codes", len(toScan), len(alsoScan), len(fromScan))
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
	for _, u := range []Usage{A, L, Z, Num0, F1, F20, F24, Space, Pause, ScrollLock} {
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
	for code, u := range namedKeys {
		if _, ok := ToScanCode(u); u != Pause && (!ok || IsModifier(u)) {
			t.Errorf("the key %#x cannot be played on Windows", code)
		}
	}
}

func TestWindowsReportsSomeKeysWithOtherScanCodes(t *testing.T) {
	for _, k := range []struct {
		name      string
		key, scan uint32
		extended  bool
		want      Usage
	}{
		{"left shift", 0xA0, 0x2A, false, LeftShift},
		{"right shift", 0xA1, 0x36, true, RightShift},
		{"num lock", 0x90, 0x45, true, NumLock},
		{"pause", 0x13, 0x45, false, Pause},
		{"ctrl+pause", 0x03, 0x46, true, Pause},
		{"ctrl+num lock", 0x13, 0x45, true, Pause},
		{"scroll lock", 0x91, 0x46, false, ScrollLock},
		{"print screen", 0x2C, 0x37, true, PrintScreen},
		{"alt+print screen", 0x2C, 0x54, false, PrintScreen},
		{"end", 0x23, 0x4F, true, End},
		{"1 on the number pad without num lock", 0x23, 0x4F, false, Kp1},
		{"1 on the number pad with num lock", 0x61, 0x4F, false, Kp1},
		{"enter on the number pad", 0x0D, 0x1C, true, KpEnter},
		{"browser back", 0xA6, 0x6A, true, BrowserBack},
		{"browser back without a scan code", 0xA6, 0, false, BrowserBack},
		{"calculator without a scan code", 0xB7, 0, false, Calculator},
		{"volume up without a scan code", 0xAF, 0, false, VolumeUp},
		{"left without a scan code", 0x25, 0, false, Left},
		{"delete without a scan code", 0x2E, 0, false, Delete},
		{"f24", 0x87, 0x76, false, F24},
		{"hangul", 0x15, 0xF2, false, Lang1},
		{"hanja", 0x19, 0xF1, false, Lang2},
		{"katakana", 0xF1, 0x78, false, Lang3},
		{"hiragana", 0xF2, 0x77, false, Lang4},
	} {
		if got, ok := FromWindows(k.key, k.scan, k.extended); !ok || got != k.want {
			t.Errorf("%s is %#x %v, want %#x", k.name, got, ok, k.want)
		}
	}
}

func TestAShiftThatWindowsMakesUpIsNotAKey(t *testing.T) {
	for _, k := range []struct{ key, scan uint32 }{{0xA0, 0x22A}, {0xA1, 0x236}, {0x10, 0x22A}} {
		if got, ok := FromWindows(k.key, k.scan, false); ok {
			t.Errorf("the scan code %#x is the key %#x", k.scan, got)
		}
		if got, ok := FromWindows(k.key, k.scan, true); ok {
			t.Errorf("the extended scan code %#x is the key %#x", k.scan, got)
		}
	}
}

func TestAMacPlaysTheKeysThatOnlyOtherKeyboardsHave(t *testing.T) {
	for u, want := range map[Usage]uint16{PrintScreen: 0x69, ScrollLock: 0x6B, Pause: 0x71, Insert: 0x72, Application: 0x6E} {
		if got, ok := ToVirtualKey(u); !ok || got != want {
			t.Errorf("%#x is played as %#x %v, want %#x", u, got, ok, want)
		}
	}
	for u, v := range alsoVK {
		if back, ok := FromVirtualKey(v); !ok || back == u {
			t.Errorf("the key %#x of a Mac is read as %#x %v", v, back, ok)
		}
	}
}

func TestACharacterPacketIsNotAKey(t *testing.T) {
	if got, ok := FromWindows(0xE7, 0x41, false); ok {
		t.Errorf("a character packet is the key %#x", got)
	}
}

func TestEveryKeyOfWindowsGoesBackToItself(t *testing.T) {
	for u, sc := range toScan {
		if back, ok := FromWindows(0, uint32(sc.Code), sc.Extended); !ok || back != u {
			t.Errorf("%#x is played as %v, which is read as %#x", u, sc, back)
		}
	}
}
