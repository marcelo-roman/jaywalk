package hid

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	rawKey      Usage = 0x8000
	rawExtended Usage = 0x0100

	scanPrefix = "scan-"
)

func Raw(code uint8, extended bool) Usage {
	u := rawKey | Usage(code)
	if extended {
		u |= rawExtended
	}
	return u
}

func (u Usage) raw() (ScanCode, bool) {
	if u&rawKey == 0 {
		return ScanCode{}, false
	}
	return ScanCode{Code: uint16(u & 0xFF), Extended: u&rawExtended != 0}, true
}

func (s ScanCode) name() string {
	if s.Extended {
		return fmt.Sprintf("%se0%02x", scanPrefix, s.Code)
	}
	return fmt.Sprintf("%s%02x", scanPrefix, s.Code)
}

func byScanName(s string) (Usage, bool) {
	digits, ok := strings.CutPrefix(s, scanPrefix)
	if !ok {
		return None, false
	}
	digits, extended := strings.CutPrefix(digits, "e0")
	code, err := strconv.ParseUint(digits, 16, 8)
	if err != nil || code == 0 {
		return None, false
	}
	if u, known := FromScanCode(uint16(code), extended); known {
		return u, true
	}
	return Raw(uint8(code), extended), true
}
