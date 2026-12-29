//go:build !windows

package reach

import "errors"

func open(Way, string) error { return errors.New("only on Windows") }

func Hardware(string) string { return "" }
