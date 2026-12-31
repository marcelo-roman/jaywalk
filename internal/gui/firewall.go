package gui

import "strings"

func wallOf(rules []string, program string) Wall {
	found := WallClosed
	for _, rule := range rules {
		has := map[string]string{}
		for _, part := range strings.Split(rule, "|") {
			if name, value, ok := strings.Cut(part, "="); ok {
				has[strings.ToLower(name)] = value
			}
		}
		if !strings.EqualFold(has["app"], program) || !strings.EqualFold(has["dir"], "in") || !strings.EqualFold(has["active"], "true") {
			continue
		}
		if strings.EqualFold(has["action"], "block") {
			return WallBlocked
		}
		found = WallOpen
	}
	return found
}
