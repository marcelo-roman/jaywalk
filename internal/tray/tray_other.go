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

func AlreadyExists() bool { return false }

func RequestQuit(limit time.Duration) {}
