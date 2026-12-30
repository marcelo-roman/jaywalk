package update

import (
	"strconv"
	"strings"
)

type number struct {
	parts [3]int
	pre   string
}

func parse(v string) (number, bool) {
	var n number
	v, _, _ = strings.Cut(strings.TrimPrefix(v, "v"), "+")
	v, n.pre, _ = strings.Cut(v, "-")
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return n, false
	}
	for i, p := range parts {
		value, err := strconv.ParseUint(p, 10, 31)
		if err != nil {
			return n, false
		}
		n.parts[i] = int(value)
	}
	return n, true
}

func newer(offered, running string) bool {
	a, ok := parse(offered)
	b, known := parse(running)
	if !ok || !known {
		return false
	}
	for i := range a.parts {
		if a.parts[i] != b.parts[i] {
			return a.parts[i] > b.parts[i]
		}
	}
	return a.pre == "" && b.pre != ""
}
