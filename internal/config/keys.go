package config

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"gopkg.in/yaml.v3"
)

type Keys map[string]string

func (c *Config) keysPath() string { return filepath.Join(filepath.Dir(c.secretPath()), "keys") }

func (c *Config) Keys() (Keys, error) {
	b, err := os.ReadFile(c.keysPath())
	if errors.Is(err, fs.ErrNotExist) {
		return Keys{}, nil
	}
	if err != nil {
		return nil, err
	}
	keys := Keys{}
	if err := yaml.Unmarshal(b, &keys); err != nil {
		return nil, fmt.Errorf("%s: %w", c.keysPath(), err)
	}
	return keys, nil
}

func (c *Config) changeKeys(change func(Keys)) error {
	keys, err := c.Keys()
	if err != nil {
		return err
	}
	change(keys)
	body, err := yaml.Marshal(keys)
	if err != nil {
		return err
	}
	return replace(c.keysPath(), append([]byte("# One key for each machine that was added. Treat this file like a password.\n"), body...))
}

func (c *Config) Welcome(machine string) (key string, err error) {
	key = NewSecret()
	if err := c.changeKeys(func(k Keys) { k[machine] = key }); err != nil {
		return "", err
	}
	c.Server.Removed = slices.DeleteFunc(c.Server.Removed, func(name string) bool { return name == machine })
	return key, nil
}

func (c *Config) Forget(machine string) error {
	if !slices.Contains(c.Server.Removed, machine) {
		c.Server.Removed = append(c.Server.Removed, machine)
	}
	delete(c.Server.Machines, machine)
	return c.DropKey(machine)
}

func (c *Config) DropKey(machine string) error {
	return c.changeKeys(func(k Keys) { delete(k, machine) })
}

func (c *Config) Follow(server, key, address string) error {
	if err := c.changeKeys(func(k Keys) { k[server] = key }); err != nil {
		return err
	}
	c.Role = RoleClient
	c.Client.Server, c.Client.Paired, c.Client.Last = server, server, address
	if c.Client.Connect == "" {
		c.Client.Connect = "auto"
	}
	return nil
}

func (c *Config) Yield(to, address string) error {
	keys, err := c.Keys()
	if err != nil {
		return err
	}
	c.Client.Connect = "auto"
	if keys[to] != "" {
		return c.Follow(to, keys[to], address)
	}
	c.Role = RoleClient
	c.Client.Server, c.Client.Paired, c.Client.Last = to, "", address
	return nil
}

func (c *Config) Moved(to, address string) error {
	keys, err := c.Keys()
	if err != nil {
		return err
	}
	key := keys[c.Client.Paired]
	c.Client.Connect = "auto"
	if c.Client.Paired != "" && key != "" {
		return c.Follow(to, key, address)
	}
	c.Client.Server, c.Client.Last = to, address
	return nil
}

func (c *Config) Lead(from string, chosen Server, others Keys, secret string) error {
	keys, err := c.Keys()
	if err != nil {
		return err
	}
	mine := keys[from]
	if c.Client.Paired != from {
		mine = ""
	}
	if err := c.changeKeys(func(k Keys) {
		clear(k)
		maps.Copy(k, others)
		if mine != "" {
			k[from] = mine
		}
	}); err != nil {
		return err
	}
	chosen.Listen, chosen.Advertise, chosen.KeyboardLayout = c.Server.Listen, c.Server.Advertise, c.Server.KeyboardLayout
	if chosen.Listen == "" {
		chosen.Listen = "0.0.0.0:" + DefaultPort
	}
	c.Role, c.Server = RoleServer, chosen
	c.Client.Connect, c.Client.Server, c.Client.Paired, c.Client.Last = "auto", "", "", ""
	if secret != "" {
		return c.SaveSecret(secret)
	}
	if _, err := c.ResolveSecret(); err != nil {
		return c.SaveSecret(NewSecret())
	}
	return nil
}

func (c *Config) Leave() error {
	server := c.Client.Paired
	c.Client.Paired, c.Client.Last = "", ""
	if server == "" {
		return nil
	}
	return c.DropKey(server)
}

func (c *Config) ClientSecret() ([]byte, error) {
	if c.Client.Paired != "" {
		keys, err := c.Keys()
		if err != nil {
			return nil, err
		}
		if key := keys[c.Client.Paired]; key != "" {
			return []byte(key), nil
		}
	}
	return c.ResolveSecret()
}
