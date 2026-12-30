package tray

import (
	"context"

	"github.com/marcelo-roman/jaywalk/internal/menu"
)

func Run(ctx context.Context, tip string, open func(), items func() []menu.Item) error {
	return run(ctx, tip, open, items)
}

func OnLock(locked func()) { onLock(locked) }

func Tip(text string) { retitle(text) }

func Say(title, text string, open func()) { say(title, text, open) }
