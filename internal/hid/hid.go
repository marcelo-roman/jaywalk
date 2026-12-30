package hid

type Usage uint16

const (
	None Usage = 0x00

	A Usage = 0x04
	B Usage = 0x05
	C Usage = 0x06
	D Usage = 0x07
	E Usage = 0x08
	F Usage = 0x09
	G Usage = 0x0A
	H Usage = 0x0B
	I Usage = 0x0C
	J Usage = 0x0D
	K Usage = 0x0E
	L Usage = 0x0F
	M Usage = 0x10
	N Usage = 0x11
	O Usage = 0x12
	P Usage = 0x13
	Q Usage = 0x14
	R Usage = 0x15
	S Usage = 0x16
	T Usage = 0x17
	U Usage = 0x18
	V Usage = 0x19
	W Usage = 0x1A
	X Usage = 0x1B
	Y Usage = 0x1C
	Z Usage = 0x1D

	Num1 Usage = 0x1E
	Num2 Usage = 0x1F
	Num3 Usage = 0x20
	Num4 Usage = 0x21
	Num5 Usage = 0x22
	Num6 Usage = 0x23
	Num7 Usage = 0x24
	Num8 Usage = 0x25
	Num9 Usage = 0x26
	Num0 Usage = 0x27

	Enter        Usage = 0x28
	Escape       Usage = 0x29
	Backspace    Usage = 0x2A
	Tab          Usage = 0x2B
	Space        Usage = 0x2C
	Minus        Usage = 0x2D
	Equal        Usage = 0x2E
	LeftBracket  Usage = 0x2F
	RightBracket Usage = 0x30
	Backslash    Usage = 0x31
	NonUSHash    Usage = 0x32
	Semicolon    Usage = 0x33
	Quote        Usage = 0x34
	Grave        Usage = 0x35
	Comma        Usage = 0x36
	Period       Usage = 0x37
	Slash        Usage = 0x38
	CapsLock     Usage = 0x39

	F1  Usage = 0x3A
	F2  Usage = 0x3B
	F3  Usage = 0x3C
	F4  Usage = 0x3D
	F5  Usage = 0x3E
	F6  Usage = 0x3F
	F7  Usage = 0x40
	F8  Usage = 0x41
	F9  Usage = 0x42
	F10 Usage = 0x43
	F11 Usage = 0x44
	F12 Usage = 0x45

	PrintScreen Usage = 0x46
	ScrollLock  Usage = 0x47
	Pause       Usage = 0x48
	Insert      Usage = 0x49
	Home        Usage = 0x4A
	PageUp      Usage = 0x4B
	Delete      Usage = 0x4C
	End         Usage = 0x4D
	PageDown    Usage = 0x4E
	Right       Usage = 0x4F
	Left        Usage = 0x50
	Down        Usage = 0x51
	Up          Usage = 0x52

	NumLock     Usage = 0x53
	KpSlash     Usage = 0x54
	KpAsterisk  Usage = 0x55
	KpMinus     Usage = 0x56
	KpPlus      Usage = 0x57
	KpEnter     Usage = 0x58
	Kp1         Usage = 0x59
	Kp2         Usage = 0x5A
	Kp3         Usage = 0x5B
	Kp4         Usage = 0x5C
	Kp5         Usage = 0x5D
	Kp6         Usage = 0x5E
	Kp7         Usage = 0x5F
	Kp8         Usage = 0x60
	Kp9         Usage = 0x61
	Kp0         Usage = 0x62
	KpPeriod    Usage = 0x63
	NonUSBSlash Usage = 0x64
	Application Usage = 0x65
	KpEqual     Usage = 0x67

	F13 Usage = 0x68
	F14 Usage = 0x69
	F15 Usage = 0x6A
	F16 Usage = 0x6B
	F17 Usage = 0x6C
	F18 Usage = 0x6D
	F19 Usage = 0x6E
	F20 Usage = 0x6F
	F21 Usage = 0x70
	F22 Usage = 0x71
	F23 Usage = 0x72
	F24 Usage = 0x73

	KpComma Usage = 0x85
	Intl1   Usage = 0x87
	Intl2   Usage = 0x88
	Intl3   Usage = 0x89
	Intl4   Usage = 0x8A
	Intl5   Usage = 0x8B
	Lang1   Usage = 0x90
	Lang2   Usage = 0x91
	Lang3   Usage = 0x92
	Lang4   Usage = 0x93

	MediaPlay     Usage = 0xE8
	MediaStop     Usage = 0xE9
	MediaPrevious Usage = 0xEA
	MediaNext     Usage = 0xEB

	BrowserHome      Usage = 0xF0
	BrowserBack      Usage = 0xF1
	BrowserForward   Usage = 0xF2
	BrowserStop      Usage = 0xF3
	BrowserSearch    Usage = 0xF4
	BrowserRefresh   Usage = 0xFA
	Calculator       Usage = 0xFB
	BrowserFavorites Usage = 0xFC
	Mail             Usage = 0xFD
	MediaSelect      Usage = 0xFE
	Computer         Usage = 0xFF

	Help       Usage = 0x75
	Menu       Usage = 0x76
	Mute       Usage = 0x7F
	VolumeUp   Usage = 0x80
	VolumeDown Usage = 0x81

	LeftCtrl   Usage = 0xE0
	LeftShift  Usage = 0xE1
	LeftAlt    Usage = 0xE2
	LeftMeta   Usage = 0xE3
	RightCtrl  Usage = 0xE4
	RightShift Usage = 0xE5
	RightAlt   Usage = 0xE6
	RightMeta  Usage = 0xE7
)

type Modifier uint8

const (
	ModLeftCtrl Modifier = 1 << iota
	ModLeftShift
	ModLeftAlt
	ModLeftMeta
	ModRightCtrl
	ModRightShift
	ModRightAlt
	ModRightMeta
)

const (
	ModCtrl  = ModLeftCtrl | ModRightCtrl
	ModShift = ModLeftShift | ModRightShift
	ModAlt   = ModLeftAlt | ModRightAlt
	ModMeta  = ModLeftMeta | ModRightMeta
)

func ModifierOf(u Usage) Modifier {
	if u < LeftCtrl || u > RightMeta {
		return 0
	}
	return Modifier(1) << (u - LeftCtrl)
}

func IsModifier(u Usage) bool { return ModifierOf(u) != 0 }

var names = func() map[Usage]string {
	m := map[Usage]string{
		Enter: "enter", Escape: "escape", Backspace: "backspace", Tab: "tab",
		Space: "space", Minus: "minus", Equal: "equal", LeftBracket: "leftbracket",
		RightBracket: "rightbracket", Backslash: "backslash", Semicolon: "semicolon",
		Quote: "quote", Grave: "grave", Comma: "comma", Period: "period", Slash: "slash",
		CapsLock: "capslock", PrintScreen: "printscreen", ScrollLock: "scrolllock",
		Pause: "pause", Insert: "insert", Home: "home", PageUp: "pageup", Delete: "delete",
		End: "end", PageDown: "pagedown", Right: "right", Left: "left", Down: "down", Up: "up",
		LeftCtrl: "ctrl", LeftShift: "shift", LeftAlt: "alt", LeftMeta: "meta",
		RightCtrl: "rightctrl", RightShift: "rightshift", RightAlt: "rightalt", RightMeta: "rightmeta",
		Application: "menu", NumLock: "numlock", NonUSBSlash: "iso", Help: "help",
		KpSlash: "kpslash", KpAsterisk: "kpasterisk", KpMinus: "kpminus", KpPlus: "kpplus",
		KpEnter: "kpenter", KpPeriod: "kpperiod", KpComma: "kpcomma", KpEqual: "kpequal", Kp0: "kp0",
		Intl1: "intl1", Intl2: "intl2", Intl3: "intl3", Intl4: "intl4", Intl5: "intl5",
		Lang1: "lang1", Lang2: "lang2", Lang3: "lang3", Lang4: "lang4",
		Mute: "mute", VolumeUp: "volumeup", VolumeDown: "volumedown",
		MediaPlay: "play", MediaStop: "stop", MediaPrevious: "previous", MediaNext: "next", MediaSelect: "media",
		BrowserHome: "browserhome", BrowserBack: "browserback", BrowserForward: "browserforward",
		BrowserStop: "browserstop", BrowserSearch: "browsersearch", BrowserRefresh: "browserrefresh",
		BrowserFavorites: "browserfavorites", Mail: "mail", Computer: "computer", Calculator: "calculator",
	}
	for i := Usage(0); i < 26; i++ {
		m[A+i] = string(rune('a' + i))
	}
	for i := Usage(0); i < 9; i++ {
		m[Num1+i] = string(rune('1' + i))
		m[Kp1+i] = "kp" + string(rune('1'+i))
	}
	m[Num0] = "0"
	for i := Usage(0); i < 12; i++ {
		m[F1+i] = "f" + itoa(int(i)+1)
	}
	for i := Usage(0); i < 12; i++ {
		m[F13+i] = "f" + itoa(int(i)+13)
	}
	return m
}()

var byName = func() map[string]Usage {
	m := map[string]Usage{}
	for u, n := range names {
		m[n] = u
	}
	m["control"] = LeftCtrl
	m["command"] = LeftMeta
	m["cmd"] = LeftMeta
	m["super"] = LeftMeta
	m["win"] = LeftMeta
	m["option"] = LeftAlt
	m["esc"] = Escape
	m["return"] = Enter
	return m
}()

func ByName(s string) (Usage, bool) {
	if u, ok := byName[s]; ok {
		return u, true
	}
	return byScanName(s)
}

func Name(u Usage) string {
	if sc, ok := u.raw(); ok {
		return sc.name()
	}
	return names[u]
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}
