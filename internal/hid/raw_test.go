package hid

import "testing"

func TestAKeyWithoutANameGoesByItsScanCode(t *testing.T) {
	for name, want := range map[string]ScanCode{"scan-5a": {0x5A, false}, "scan-e05f": {0x5F, true}} {
		u, ok := ByName(name)
		if !ok || Name(u) != name || IsModifier(u) {
			t.Errorf("%s is %#x %v, called %q", name, u, ok, Name(u))
		}
		if got, ok := ToScanCode(u); !ok || got != want {
			t.Errorf("%s is played as %v %v, want %v", name, got, ok, want)
		}
		if _, ok := ToKeyCode(u); ok {
			t.Errorf("%s has a key code on Linux", name)
		}
	}
}

func TestAScanCodeOfAKnownKeyIsThatKey(t *testing.T) {
	for name, want := range map[string]Usage{"scan-1e": A, "scan-e01d": RightCtrl, "scan-e036": RightShift} {
		if got, ok := ByName(name); !ok || got != want {
			t.Errorf("%s is %#x %v, want %#x", name, got, ok, want)
		}
	}
	for _, name := range []string{"scan-", "scan-0", "scan-xyz", "scan-1ff", "scan-e0"} {
		if got, ok := ByName(name); ok {
			t.Errorf("%s is the key %#x", name, got)
		}
	}
}

func TestEveryKeyThatIsPlayedHasAName(t *testing.T) {
	for u := range toScan {
		if u != NonUSHash && Name(u) == "" {
			t.Errorf("%#x has no name", u)
		}
	}
}
