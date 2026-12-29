//go:build !windows

package tray

import (
	"context"
	"time"
)

func run(ctx context.Context, tip string, items []Item) error {
	<-ctx.Done()
	return nil
}

func Running() bool { return false }

func ShowOther() {}

func RequestQuit(limit time.Duration) {}

func retitle(string) {}

func say(string, string, func()) {}
