package gui

const (
	glyphScreen     = "\uE7F4"
	glyphConnection = "\uE839"
	glyphSettings   = "\uE713"
	glyphKey        = "\uE8D7"
	glyphPower      = "\uE7E8"
	glyphKeyboard   = "\uE765"
	glyphFolder     = "\uE838"
	glyphInfo       = "\uE946"
	glyphWarning    = "\uE7BA"
	glyphSuccess    = "\uE73E"
	glyphCopy       = "\uE8C8"
	glyphMouse      = "\uE962"
	glyphRemove     = "\uE711"
	glyphGlobe      = "\uE774"
	glyphMachine    = "\uE977"
)

const (
	blue   = colour(0xFF2F81E0)
	teal   = colour(0xFF129486)
	green  = colour(0xFF2C9647)
	amber  = colour(0xFFB87A0E)
	orange = colour(0xFFD8661C)
	purple = colour(0xFF936AE8)
	gray   = colour(0xFF788290)

	activeDot   = colour(0xFF3FB950)
	warningMark = colour(0xFFE8852B)
	inactiveDot = colour(0xFF8B949E)
)

var tones = map[string]colour{
	glyphScreen:     orange,
	glyphMachine:    orange,
	glyphConnection: blue,
	glyphKey:        amber,
	glyphPower:      green,
	glyphKeyboard:   blue,
	glyphFolder:     amber,
	glyphInfo:       purple,
	glyphWarning:    orange,
	glyphMouse:      teal,
	glyphGlobe:      blue,
}

func toneOf(glyph string) colour {
	if c, ok := tones[glyph]; ok {
		return c
	}
	return gray
}

type theme struct {
	Dark bool

	Window, Page            colour
	Card, CardStroke        colour
	Divider                 colour
	Text, Quiet             colour
	Hover, Pressed          colour
	Button, ButtonHover     colour
	ButtonPressed           colour
	ButtonStroke, ButtonLip colour
	Slot, SwitchStroke      colour
	Accent, OnAccent        colour
	Float                   colour
}

func lightTheme(accent colour) theme {
	return theme{
		Window: 0xFFF3F3F3, Page: 0x80FFFFFF,
		Card: 0xB3FFFFFF, CardStroke: 0x0F000000,
		Divider: 0x14000000,
		Text:    0xE4000000, Quiet: 0x9E000000,
		Hover: 0x09000000, Pressed: 0x06000000,
		Button: 0xB3FFFFFF, ButtonHover: 0x80F9F9F9, ButtonPressed: 0x4DF9F9F9,
		ButtonStroke: 0x0F000000, ButtonLip: 0x29000000,
		Slot: 0x08000000, SwitchStroke: 0x9C000000,
		Accent: accent, OnAccent: 0xFFFFFFFF,
		Float: 0xFFFFFFFF,
	}
}

func darkTheme(accent colour) theme {
	return theme{
		Dark:   true,
		Window: 0xFF202020, Page: 0x4C3A3A3A,
		Card: 0x0DFFFFFF, CardStroke: 0x19000000,
		Divider: 0x15FFFFFF,
		Text:    0xFFFFFFFF, Quiet: 0xC5FFFFFF,
		Hover: 0x0FFFFFFF, Pressed: 0x0AFFFFFF,
		Button: 0x0FFFFFFF, ButtonHover: 0x15FFFFFF, ButtonPressed: 0x08FFFFFF,
		ButtonStroke: 0x12FFFFFF, ButtonLip: 0x18FFFFFF,
		Slot: 0x06FFFFFF, SwitchStroke: 0x9AFFFFFF,
		Accent: accent, OnAccent: 0xFF000000,
		Float: 0xFF2C2C2C,
	}
}

const (
	defaultLightAccent = colour(0xFF005FB8)
	defaultDarkAccent  = colour(0xFF60CDFF)
)
