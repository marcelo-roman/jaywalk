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
	glyphPause      = "\uE769"
	glyphResume     = "\uE768"
	glyphSend       = "\uE898"
	glyphReceive    = "\uE896"
	glyphSearch     = "\uE721"
	glyphLanguage   = "\uF2B7"
	glyphClipboard  = "\uE77F"
	glyphEdge       = "\uE90D"
	glyphCorner     = "\uE72E"
	glyphHome       = "\uE72B"
	glyphLock       = "\uE72E"
	glyphUpdate     = "\uE895"
	glyphReport     = "\uED15"
	glyphLicense    = "\uE8D4"
	glyphCode       = "\uE943"
	glyphFile       = "\uE8A5"
	glyphTouch      = "\uE815"
	glyphLetters    = "\uE8D2"
	glyphAdd        = "\uE710"
	glyphDelete     = "\uE74D"
	glyphChart      = "\uE9D2"
	glyphShield     = "\uE83D"
	glyphBack       = "\uE72B"
	glyphEdit       = "\uE70F"
	glyphMove       = "\uE7C2"
	glyphUnplugged  = "\uE8CD"
	glyphSpeed      = "\uEC4A"
	glyphPicture    = "\uE8B9"
	glyphVideo      = "\uE714"
	glyphAudio      = "\uE8D6"
	glyphArchive    = "\uF012"
	glyphDiagnosis  = "\uE9D9"
	glyphStar       = "\uE734"
	glyphStore      = "\uE719"
	glyphBell       = "\uEA8F"
	glyphHelp       = "\uE897"
	glyphMore       = "\uE712"
)

const (
	blue   = colour(0xFF2F81E0)
	teal   = colour(0xFF129486)
	green  = colour(0xFF2C9647)
	amber  = colour(0xFFB87A0E)
	orange = colour(0xFFD8661C)
	purple = colour(0xFF936AE8)
	gray   = colour(0xFF788290)
	red    = colour(0xFFC93C37)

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
	glyphPause:      amber,
	glyphResume:     green,
	glyphSend:       blue,
	glyphReceive:    teal,
	glyphSearch:     blue,
	glyphLanguage:   purple,
	glyphClipboard:  teal,
	glyphEdge:       orange,
	glyphHome:       green,
	glyphLock:       purple,
	glyphUpdate:     green,
	glyphReport:     orange,
	glyphLicense:    amber,
	glyphCode:       blue,
	glyphFile:       teal,
	glyphLetters:    purple,
	glyphChart:      green,
	glyphShield:     teal,
	glyphDiagnosis:  green,
	glyphPicture:    purple,
	glyphVideo:      orange,
	glyphAudio:      green,
	glyphArchive:    amber,
	glyphStar:       amber,
	glyphAdd:        green,
	glyphStore:      blue,
	glyphBell:       amber,
	glyphHelp:       blue,
	glyphSettings:   gray,
}

var machineTones = []colour{blue, teal, purple, green, amber}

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
	Float, Field            colour
	Dot                     colour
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
		Float: 0xFFFFFFFF, Field: 0xFFFFFFFF,
		Dot: 0x1F000000,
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
		Float: 0xFF2C2C2C, Field: 0xFF1F1F1F,
		Dot: 0x1CFFFFFF,
	}
}

const (
	defaultLightAccent = colour(0xFF005FB8)
	defaultDarkAccent  = colour(0xFF60CDFF)
)
