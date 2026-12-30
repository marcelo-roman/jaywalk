//go:build !windows

package finder

import (
	"os"
	"slices"
	"strings"
)

func suffixes() []string {
	b, err := os.ReadFile("/etc/resolv.conf")
	if err != nil {
		return nil
	}
	return searched(string(b))
}

func searched(text string) []string {
	var out []string
	for line := range strings.Lines(text) {
		words := strings.Fields(line)
		if len(words) < 2 || words[0] != "search" && words[0] != "domain" {
			continue
		}
		for _, w := range words[1:] {
			if w = strings.Trim(w, "."); w != "" && !strings.EqualFold(w, "local") && !slices.Contains(out, w) {
				out = append(out, w)
			}
		}
	}
	return out
}
