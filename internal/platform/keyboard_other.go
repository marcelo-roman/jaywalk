//go:build !windows

package platform

func Keyboard() string { return "" }

func Keyboards() []string { return nil }

func KeyboardName(string) string { return "" }

func Lock() {}
