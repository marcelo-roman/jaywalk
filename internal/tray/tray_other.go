//go:build !windows

package tray

import (
	"context"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/menu"
)

func run(ctx context.Context, tip string, open func(), items func() []menu.Item) error {
	<-ctx.Done()
	return nil
}

func Running() bool { return false }

func ShowOther() {}

func RequestQuit(limit time.Duration) {}

func retitle(string) {}

func say(string, string, func()) {}

func onLock(func()) {}
