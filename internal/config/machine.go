package config

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/marcelo-roman/jaywalk/internal/hid"
)

type Machine struct {
	Label    string  `yaml:"label,omitempty"`
	Hotkey   string  `yaml:"hotkey,omitempty"`
	Pointer  float64 `yaml:"pointer_speed,omitempty"`
	Wheel    float64 `yaml:"wheel_speed,omitempty"`
	Reverse  bool    `yaml:"reverse_wheel,omitempty"`
	Keyboard string  `yaml:"keyboard,omitempty"`
	Swap     string  `yaml:"swap,omitempty"`
	Address  string  `yaml:"address,omitempty"`
	Last     string  `yaml:"last_address,omitempty"`
	Hardware string  `yaml:"hardware_address,omitempty"`
}

const (
	SwapCtrlWin = "ctrl-win"
	SwapAltWin  = "alt-win"
	SwapCtrlAlt = "ctrl-alt"

	slowest, fastest = 0.1, 10
	longestLabel     = 40
)

func (m Machine) SameCharacters() bool { return m.Keyboard != KeyboardPhysical }

func (m Machine) Reach() string {
	if m.Address != "" {
		return m.Address
	}
	return m.Last
}

func (m Machine) Speeds() (pointer, wheel float64) {
	pick := func(chosen float64) float64 {
		if chosen == 0 {
			return 1
		}
		return min(max(chosen, slowest), fastest)
	}
	pointer, wheel = pick(m.Pointer), pick(m.Wheel)
	if m.Reverse {
		wheel = -wheel
	}
	return pointer, wheel
}

func (m Machine) Swaps() (map[hid.Usage]hid.Usage, error) {
	pairs := map[string][2]hid.Usage{
		"": {}, SwapCtrlWin: {hid.LeftCtrl, hid.LeftMeta}, SwapAltWin: {hid.LeftAlt, hid.LeftMeta}, SwapCtrlAlt: {hid.LeftCtrl, hid.LeftAlt},
	}
	p, ok := pairs[strings.ToLower(m.Swap)]
	if !ok {
		return nil, fmt.Errorf("swap: %q is not known, use %s, %s or %s", m.Swap, SwapCtrlWin, SwapAltWin, SwapCtrlAlt)
	}
	if p[0] == p[1] {
		return nil, nil
	}
	out := map[hid.Usage]hid.Usage{p[0]: p[1], p[1]: p[0]}
	if p[0] != hid.LeftAlt && p[1] != hid.LeftAlt {
		out[p[0]+4], out[p[1]+4] = p[1]+4, p[0]+4
	}
	return out, nil
}

func (c *Config) Adjust(machine string, change func(*Machine)) {
	m := c.Server.Machines[machine]
	change(&m)
	if c.Server.Machines == nil {
		c.Server.Machines = map[string]Machine{}
	}
	if c.Server.Machines[machine] = m; m == (Machine{}) {
		delete(c.Server.Machines, machine)
	}
}

func Label(text string) string {
	clean := strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return ' '
		}
		return r
	}, text)
	letters := []rune(strings.Join(strings.Fields(clean), " "))
	return strings.TrimSpace(string(letters[:min(len(letters), longestLabel)]))
}
