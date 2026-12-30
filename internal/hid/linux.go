package hid

var toKeyCode = map[Usage]uint16{
	A: 30, B: 48, C: 46, D: 32, E: 18, F: 33, G: 34, H: 35, I: 23, J: 36, K: 37, L: 38, M: 50,
	N: 49, O: 24, P: 25, Q: 16, R: 19, S: 31, T: 20, U: 22, V: 47, W: 17, X: 45, Y: 21, Z: 44,
	Num1: 2, Num2: 3, Num3: 4, Num4: 5, Num5: 6, Num6: 7, Num7: 8, Num8: 9, Num9: 10, Num0: 11,
	Enter: 28, Escape: 1, Backspace: 14, Tab: 15, Space: 57, Minus: 12, Equal: 13,
	LeftBracket: 26, RightBracket: 27, Backslash: 43, NonUSHash: 43, Semicolon: 39, Quote: 40,
	Grave: 41, Comma: 51, Period: 52, Slash: 53, CapsLock: 58,
	F1: 59, F2: 60, F3: 61, F4: 62, F5: 63, F6: 64, F7: 65, F8: 66, F9: 67, F10: 68, F11: 87, F12: 88,
	PrintScreen: 99, ScrollLock: 70, Pause: 119, Insert: 110, Home: 102, PageUp: 104,
	Delete: 111, End: 107, PageDown: 109, Right: 106, Left: 105, Down: 108, Up: 103,
	NumLock: 69, KpSlash: 98, KpAsterisk: 55, KpMinus: 74, KpPlus: 78, KpEnter: 96,
	Kp1: 79, Kp2: 80, Kp3: 81, Kp4: 75, Kp5: 76, Kp6: 77, Kp7: 71, Kp8: 72, Kp9: 73, Kp0: 82,
	KpPeriod: 83, NonUSBSlash: 86, Application: 127, KpEqual: 117,
	F13: 183, F14: 184, F15: 185, F16: 186, F17: 187, F18: 188, F19: 189, F20: 190,
	F21: 191, F22: 192, F23: 193, F24: 194, Lang1: 122, Lang2: 123, Lang3: 90, Lang4: 91,
	KpComma: 121, Intl1: 89, Intl2: 93, Intl3: 124, Intl4: 92, Intl5: 94,
	MediaPlay: 164, MediaStop: 166, MediaPrevious: 165, MediaNext: 163,
	BrowserHome: 172, BrowserBack: 158, BrowserForward: 159, BrowserStop: 128, BrowserSearch: 217,
	BrowserRefresh: 173, BrowserFavorites: 156, Mail: 155, MediaSelect: 226, Computer: 157, Calculator: 140,
	Help: 138, Menu: 139, Mute: 113, VolumeUp: 115, VolumeDown: 114,
	LeftCtrl: 29, LeftShift: 42, LeftAlt: 56, LeftMeta: 125,
	RightCtrl: 97, RightShift: 54, RightAlt: 100, RightMeta: 126,
}

func ToKeyCode(u Usage) (uint16, bool) {
	c, ok := toKeyCode[u]
	return c, ok
}

func KeyCodes() []uint16 {
	out := make([]uint16, 0, len(toKeyCode))
	for _, c := range toKeyCode {
		out = append(out, c)
	}
	return out
}
