package reach

import (
	"bytes"
	"errors"
	"testing"
)

func TestOnlyAnAddressIsOpened(t *testing.T) {
	for address, want := range map[string]bool{
		"192.168.0.10": true, "desk.company.com": true, "fe80::1": true, "roman-desk": true,
		"": false, "-v": false, "a b": false, "a&calc": false, `..\x`: false, "host/x": false, `"`: false,
	} {
		if Usable(address) != want {
			t.Errorf("%q: got %v", address, !want)
		}
	}
	if err := Open(Desktop, "a & calc", ""); !errors.Is(err, ErrAddress) {
		t.Errorf("got %v", err)
	}
}

func TestTheCallThatWakesAMachine(t *testing.T) {
	body, err := packet("00-1A-2b:3c:4d:5e")
	if err != nil || len(body) != 102 || !bytes.Equal(body[:6], bytes.Repeat([]byte{0xFF}, 6)) || !bytes.Equal(body[96:], []byte{0, 0x1A, 0x2B, 0x3C, 0x4D, 0x5E}) {
		t.Errorf("got %x, %v", body, err)
	}
	for _, bad := range []string{"", "00-11", "zz-zz-zz-zz-zz-zz"} {
		if err := Open(Wake, "", bad); !errors.Is(err, ErrHardware) {
			t.Errorf("%q: got %v", bad, err)
		}
	}
}

func TestAnIPv6AddressIsWrittenAsEachProgramWantsIt(t *testing.T) {
	if got := bracketed("fd00::1"); got != "[fd00::1]" {
		t.Errorf("got %s", got)
	}
	if got := shared("fd00::1"); got != `\\fd00--1.ipv6-literal.net` {
		t.Errorf("got %s", got)
	}
	if bracketed("10.0.0.1") != "10.0.0.1" || shared("study") != `\\study` {
		t.Error("other addresses stay as they are")
	}
}
