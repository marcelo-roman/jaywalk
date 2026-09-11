// Package tray puts flit in the notification area, so a thing that runs with
// no window of its own can still be seen and stopped by hand.
package tray

import "context"

// Item is one line of the menu that opens on the icon.
type Item struct {
	Label string
	Do    func()
}

// Run shows the icon and blocks until the person chooses to quit or ctx is
// done. Where there is no notification area it simply waits for ctx.
func Run(ctx context.Context, tip string, items ...Item) error { return run(ctx, tip, items) }
