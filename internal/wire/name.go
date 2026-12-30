package wire

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const longestName = 60

func UsableName(name string) bool {
	return name != "" && len(name) <= longestName && utf8.ValidString(name) && strings.TrimSpace(name) == name &&
		!strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsPrint(r) })
}
