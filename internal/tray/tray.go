package tray

import "context"

type Item struct {
	Label string
	Do    func()
}

func Run(ctx context.Context, tip string, items ...Item) error { return run(ctx, tip, items) }
