package setup

import (
	"errors"
	"fmt"
	"net"
	"slices"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/reach"
	"github.com/marcelo-roman/jaywalk/internal/wire"
	"gopkg.in/yaml.v3"
)

const (
	mostMachines = 64
	farthest     = 1 << 20
)

type plan struct {
	Server config.Server     `yaml:"server"`
	Keys   map[string]string `yaml:"keys,omitempty"`
	Secret string            `yaml:"secret,omitempty"`
}

func HandOver(path, to string, monitors []geom.Rect) ([]byte, error) {
	cfg, err := config.LoadOrNew(path)
	if err != nil {
		return nil, err
	}
	me := cfg.ScreenName()
	d, err := cfg.Layout(me)
	if err != nil {
		return nil, err
	}
	var theirs []string
	machines := map[string]bool{}
	for _, name := range d.Names() {
		if machine := MachineOf(name, d.Has); machine == to {
			theirs = append(theirs, name)
		} else {
			machines[machine] = true
		}
	}
	if len(theirs) == 0 || to == me {
		return nil, fmt.Errorf("%s is not on the desk", to)
	}
	d.Merge(to, theirs)
	d.Split(me, monitors)
	d.Gather(to)
	cfg.Draw(d)

	keys, err := cfg.Keys()
	if err != nil {
		return nil, err
	}
	p := plan{Server: cfg.Server, Keys: keys}
	p.Server.Removed = slices.DeleteFunc(slices.Clone(cfg.Server.Removed), func(name string) bool { return name == to || name == me })
	p.Server.Machines = map[string]config.Machine{}
	for name, m := range cfg.Server.Machines {
		p.Server.Machines[name] = m
	}
	delete(machines, me)
	shared := false
	for machine := range machines {
		shared = shared || keys[machine] == ""
	}
	if keys[to] != "" && shared {
		secret, err := cfg.ResolveSecret()
		if err != nil {
			return nil, err
		}
		p.Secret = string(secret)
	}
	delete(p.Keys, to)
	return yaml.Marshal(p)
}

func Lead(path, from string, body []byte) (listen string, err error) {
	var p plan
	if err := yaml.Unmarshal(body, &p); err != nil {
		return "", err
	}
	if from == "" || len(p.Server.Desk) == 0 {
		return "", errors.New("the arrangement did not arrive")
	}
	if err := p.sound(from); err != nil {
		return "", fmt.Errorf("the arrangement cannot be used: %w", err)
	}
	err = Change(path, func(c *config.Config) error {
		if _, own := p.Server.Desk[c.ScreenName()]; !own {
			return errors.New("the arrangement cannot be used: this machine is not in it")
		}
		if err := c.Lead(from, p.Server, p.Keys, p.Secret); err != nil {
			return err
		}
		listen = c.Server.Listen
		return nil
	})
	return listen, err
}

func (p plan) sound(from string) error {
	if !wire.UsableName(from) {
		return fmt.Errorf("%q cannot be the name of a machine", from)
	}
	if len(p.Keys) > mostMachines || len(p.Server.Desk) > 4*mostMachines || len(p.Server.Machines) > mostMachines || len(p.Server.Removed) > 4*mostMachines {
		return errors.New("it has too many machines")
	}
	for machine, key := range p.Keys {
		if !wire.UsableName(machine) || len(key) < config.LeastKey {
			return fmt.Errorf("the key of %q is not a key", machine)
		}
	}
	if p.Secret != "" && len(p.Secret) < config.LeastSecret {
		return fmt.Errorf("the shared secret has fewer than %d characters", config.LeastSecret)
	}
	for name, at := range p.Server.Desk {
		if !wire.UsableName(name) || at.W <= 0 || at.H <= 0 || max(at.X, -at.X, at.Y, -at.Y, at.W, at.H) > farthest {
			return fmt.Errorf("the screen %q has no usable place", name)
		}
	}
	for _, name := range p.Server.Removed {
		if !wire.UsableName(name) {
			return fmt.Errorf("%q cannot be the name of a machine", name)
		}
	}
	if len(p.Server.Screens) > 0 {
		return errors.New("it has screens that were linked by hand")
	}
	keys := p.Server.Hotkeys()
	for _, text := range []string{keys.Lock, keys.Home, keys.Pause} {
		if _, err := config.ParseHotkey(text); err != nil {
			return err
		}
	}
	for name, m := range p.Server.Machines {
		if err := sound(name, m); err != nil {
			return fmt.Errorf("machine %q: %w", name, err)
		}
	}
	return nil
}

func sound(name string, m config.Machine) error {
	if !wire.UsableName(name) || config.Label(m.Label) != m.Label {
		return errors.New("the name cannot be shown")
	}
	if _, err := config.ParseHotkey(m.Hotkey); err != nil {
		return err
	}
	if _, err := m.Swaps(); err != nil {
		return err
	}
	for _, address := range []string{m.Address, m.Last} {
		if address != "" && !reach.Usable(address) {
			return fmt.Errorf("%q is not an address", address)
		}
	}
	if m.Hardware != "" {
		if _, err := net.ParseMAC(m.Hardware); err != nil {
			return err
		}
	}
	if m.Keyboard != "" && m.Keyboard != config.KeyboardPhysical {
		return fmt.Errorf("keyboard: %q is not known", m.Keyboard)
	}
	return nil
}

func Yield(path, to, address string) error {
	return Change(path, func(c *config.Config) error { return c.Yield(to, address) })
}

func Moved(path, to, address string) error {
	return Change(path, func(c *config.Config) error { return c.Moved(to, address) })
}

func Adjust(path, machine string, change func(*config.Machine)) error {
	return Change(path, func(c *config.Config) error {
		c.Adjust(machine, change)
		return nil
	})
}
