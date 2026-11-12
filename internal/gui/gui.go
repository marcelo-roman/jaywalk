package gui

import "context"

var Version = "dev"

var State = func() string { return "" }

var Arrangement = func() string { return "" }

var Connected = func() []string { return nil }

var Warning = func() string { return "" }

func Open(ctx context.Context, configPath string, onSave func()) error {
	return open(ctx, configPath, onSave)
}
