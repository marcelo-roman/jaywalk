package server

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/marcelo-roman/jaywalk/internal/wire"
)

type Door struct {
	Secret  []byte
	Keys    map[string]string
	Removed []string
}

const leastKey = 32

var errRemoved = errors.New("this machine was removed")

func (d *Door) known() []wire.Known {
	var out []wire.Known
	for _, machine := range slices.Sorted(maps.Keys(d.Keys)) {
		if key := d.Keys[machine]; len(key) >= leastKey {
			out = append(out, wire.Known{Machine: machine, Secret: []byte(key)})
		}
	}
	if len(d.Secret) > 0 {
		out = append(out, wire.Known{Secret: d.Secret})
	}
	return out
}

type clash struct{ name, other string }

func (c clash) Error() string {
	return fmt.Sprintf("the name %s is too close to %s: one reads as a monitor of the other, so one of the two needs another name", c.name, c.other)
}

func (s *Server) known(d *Door) []string {
	names := append(slices.Collect(maps.Keys(d.Keys)), s.opts.Name)
	for _, m := range s.Members() {
		names = append(names, m.Machine)
	}
	return names
}

func (d *Door) lets(machine, key string) error {
	_, own := d.Keys[machine]
	switch {
	case key != "" && key != machine:
		return fmt.Errorf("the key belongs to %s", key)
	case key != "" && !own, key == "" && slices.Contains(d.Removed, machine):
		return errRemoved
	case key == "" && own:
		return errors.New("this machine has a key of its own")
	}
	return nil
}

func nameOf(first wire.Message) (string, error) {
	switch m := first.(type) {
	case wire.Share:
		return m.Name, nil
	case wire.Hello:
		if !wire.UsableName(m.Name) {
			return "", fmt.Errorf("%q cannot be the name of a machine", m.Name)
		}
		if m.W <= 0 || m.H <= 0 {
			return m.Name, errors.New("the desktop is empty")
		}
		return m.Name, nil
	}
	return "", fmt.Errorf("expected hello, got %s", first.Type())
}

func (s *Server) Guard(d Door) {
	s.door.Store(&d)
	s.order(func() {
		for _, ses := range s.clients {
			if d.lets(ses.name, ses.key) != nil {
				s.log.Info("a machine was removed", "machine", ses.name)
				ses.send(wire.Removed{})
				s.part(ses)
			}
		}
	})
}

func (s *Server) Connected(machine string) bool {
	return slices.ContainsFunc(s.Members(), func(m Member) bool { return m.Machine == machine })
}
