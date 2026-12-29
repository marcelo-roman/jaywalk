package tray

import "context"

type Item struct {
	Label func() string
	Do    func()
}

func Run(ctx context.Context, tip string, items ...Item) error { return run(ctx, tip, items) }

func Tip(text string) { retitle(text) }

func Say(title, text string, open func()) { say(title, text, open) }
