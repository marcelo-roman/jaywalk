package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/marcelo-roman/jaywalk/internal/edition"
)

func AdoptInstalled() error {
	if !edition.Packaged() {
		return nil
	}
	return adopt(folder(false), folder(true))
}

func adopt(from, to string) error {
	if _, err := os.Stat(to); err == nil {
		return nil
	}
	if _, err := os.Stat(filepath.Join(from, "jaywalk.yaml")); err != nil {
		return nil
	}
	partial := to + ".new"
	if err := os.RemoveAll(partial); err != nil {
		return err
	}
	if err := os.MkdirAll(partial, 0o700); err != nil {
		return err
	}
	for _, name := range []string{"jaywalk.yaml", "secret", "keys"} {
		body, err := os.ReadFile(filepath.Join(from, name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(partial, name), body, 0o600); err != nil {
			return err
		}
	}
	return os.Rename(partial, to)
}
