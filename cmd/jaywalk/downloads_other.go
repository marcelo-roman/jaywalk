//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"runtime"
)

func downloads() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return filepath.Join(home, "Downloads")
}

func openFolder(string) {}

func installedByInstaller() bool { return false }

func systemVersion() (name, number string) { return runtime.GOOS, "" }
