package hid

type ScanCode struct {
	Code     uint16
	Extended bool
}

var toScan = map[Usage]ScanCode{
	Escape: {0x01, false}, Num1: {0x02, false}, Num2: {0x03, false}, Num3: {0x04, false},
	Num4: {0x05, false}, Num5: {0x06, false}, Num6: {0x07, false}, Num7: {0x08, false},
	Num8: {0x09, false}, Num9: {0x0A, false}, Num0: {0x0B, false}, Minus: {0x0C, false},
	Equal: {0x0D, false}, Backspace: {0x0E, false}, Tab: {0x0F, false},
	Q: {0x10, false}, W: {0x11, false}, E: {0x12, false}, R: {0x13, false}, T: {0x14, false},
	Y: {0x15, false}, U: {0x16, false}, I: {0x17, false}, O: {0x18, false}, P: {0x19, false},
	LeftBracket: {0x1A, false}, RightBracket: {0x1B, false}, Enter: {0x1C, false},
	LeftCtrl: {0x1D, false},
	A:        {0x1E, false}, S: {0x1F, false}, D: {0x20, false}, F: {0x21, false}, G: {0x22, false},
	H: {0x23, false}, J: {0x24, false}, K: {0x25, false}, L: {0x26, false},
	Semicolon: {0x27, false}, Quote: {0x28, false}, Grave: {0x29, false},
	LeftShift: {0x2A, false}, Backslash: {0x2B, false},
	Z: {0x2C, false}, X: {0x2D, false}, C: {0x2E, false}, V: {0x2F, false}, B: {0x30, false},
	N: {0x31, false}, M: {0x32, false}, Comma: {0x33, false}, Period: {0x34, false},
	Slash: {0x35, false}, RightShift: {0x36, false}, KpAsterisk: {0x37, false},
	LeftAlt: {0x38, false}, Space: {0x39, false}, CapsLock: {0x3A, false},
	F1: {0x3B, false}, F2: {0x3C, false}, F3: {0x3D, false}, F4: {0x3E, false}, F5: {0x3F, false},
	F6: {0x40, false}, F7: {0x41, false}, F8: {0x42, false}, F9: {0x43, false}, F10: {0x44, false},
	NumLock: {0x45, false}, ScrollLock: {0x46, false},
	Kp7: {0x47, false}, Kp8: {0x48, false}, Kp9: {0x49, false}, KpMinus: {0x4A, false},
	Kp4: {0x4B, false}, Kp5: {0x4C, false}, Kp6: {0x4D, false}, KpPlus: {0x4E, false},
	Kp1: {0x4F, false}, Kp2: {0x50, false}, Kp3: {0x51, false}, Kp0: {0x52, false},
	KpPeriod: {0x53, false}, NonUSBSlash: {0x56, false}, F11: {0x57, false}, F12: {0x58, false},
	F13: {0x64, false}, F14: {0x65, false}, F15: {0x66, false}, F16: {0x67, false},
	KpComma: {0x7E, false}, Intl1: {0x73, false}, Intl2: {0x70, false}, Intl3: {0x7D, false},
	Intl4: {0x79, false}, Intl5: {0x7B, false},
	F17: {0x68, false}, F18: {0x69, false}, F19: {0x6A, false}, F20: {0x6B, false},
	F21: {0x6C, false}, F22: {0x6D, false}, F23: {0x6E, false}, F24: {0x76, false},
	Lang1: {0x72, false}, Lang2: {0x71, false}, Lang3: {0x78, false}, Lang4: {0x77, false},

	KpEnter: {0x1C, true}, RightCtrl: {0x1D, true}, KpSlash: {0x35, true},
	PrintScreen: {0x37, true}, RightAlt: {0x38, true}, Home: {0x47, true}, Up: {0x48, true},
	PageUp: {0x49, true}, Left: {0x4B, true}, Right: {0x4D, true}, End: {0x4F, true},
	Down: {0x50, true}, PageDown: {0x51, true}, Insert: {0x52, true}, Delete: {0x53, true},
	LeftMeta: {0x5B, true}, RightMeta: {0x5C, true}, Application: {0x5D, true},
	MediaPlay: {0x22, true}, MediaStop: {0x24, true}, MediaPrevious: {0x10, true}, MediaNext: {0x19, true},
	Mute: {0x20, true}, VolumeDown: {0x2E, true}, VolumeUp: {0x30, true},
	BrowserHome: {0x32, true}, BrowserBack: {0x6A, true}, BrowserForward: {0x69, true},
	BrowserStop: {0x68, true}, BrowserSearch: {0x65, true}, BrowserRefresh: {0x67, true},
	BrowserFavorites: {0x66, true}, Mail: {0x6C, true}, MediaSelect: {0x6D, true},
	Computer: {0x6B, true}, Calculator: {0x21, true},
}

var alsoScan = map[ScanCode]Usage{
	{0x36, true}: RightShift, {0x45, true}: NumLock, {0x54, false}: PrintScreen,
	{0xF2, false}: Lang1, {0xF1, false}: Lang2,
}

var fromScan = func() map[ScanCode]Usage {
	m := make(map[ScanCode]Usage, len(toScan)+len(alsoScan))
	for u, s := range toScan {
		m[s] = u
	}
	for s, u := range alsoScan {
		m[s] = u
	}
	return m
}()

func ToScanCode(u Usage) (ScanCode, bool) {
	if s, ok := u.raw(); ok {
		return s, true
	}
	s, ok := toScan[u]
	return s, ok
}

func FromScanCode(code uint16, extended bool) (Usage, bool) {
	u, ok := fromScan[ScanCode{code, extended}]
	return u, ok
}

var namedKeys = map[uint32]Usage{
	0x03: Pause, 0x13: Pause,
	0xA6: BrowserBack, 0xA7: BrowserForward, 0xA8: BrowserRefresh, 0xA9: BrowserStop,
	0xAA: BrowserSearch, 0xAB: BrowserFavorites, 0xAC: BrowserHome,
	0xAD: Mute, 0xAE: VolumeDown, 0xAF: VolumeUp,
	0xB0: MediaNext, 0xB1: MediaPrevious, 0xB2: MediaStop, 0xB3: MediaPlay,
	0xB4: Mail, 0xB5: MediaSelect, 0xB6: Computer, 0xB7: Calculator,
}

var withoutScan = map[uint32]Usage{
	0x21: PageUp, 0x22: PageDown, 0x23: End, 0x24: Home, 0x25: Left, 0x26: Up, 0x27: Right, 0x28: Down,
	0x2C: PrintScreen, 0x2D: Insert, 0x2E: Delete, 0x5B: LeftMeta, 0x5C: RightMeta, 0x5D: Application,
	0x6F: KpSlash, 0x90: NumLock, 0xA1: RightShift, 0xA3: RightCtrl, 0xA5: RightAlt,
}

const CharacterPacket = 0xE7

func FromWindows(key, scan uint32, extended bool) (Usage, bool) {
	if u, ok := namedKeys[key]; ok {
		return u, true
	}
	if key == CharacterPacket || scan > 0xFF {
		return None, false
	}
	if scan == 0 {
		u, ok := withoutScan[key]
		return u, ok
	}
	return FromScanCode(uint16(scan), extended)
}
