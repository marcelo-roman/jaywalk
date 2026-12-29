package gui

import "context"

var Version = "dev"

type Link uint8

const (
	NotRunning Link = iota
	Starting
	Searching
	Linked
)

type Status struct {
	Link Link

	Server      string
	Arrangement string

	Machines  int
	Connected []string
	Others    string

	Active string
}

var Now = func() Status { return Status{} }

func Open(ctx context.Context, configPath string, onSave func()) error {
	return open(ctx, configPath, onSave)
}
