//go:build !windows

package assist

import "errors"

var ErrRefused = errors.New("the request for an administrator was refused")

func Installed() string { return "" }

func Beside() string { return "" }

func Start(string, bool) (*Link, error) { return nil, errors.ErrUnsupported }

func Blocked() (string, bool) { return "", false }

func Privileged() bool { return false }
