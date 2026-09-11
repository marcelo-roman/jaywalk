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

// JaExiste is only a question worth asking where windows have classes.
func JaExiste() bool { return false }

// PedirSaida has nobody to ask.
func PedirSaida(limite time.Duration) {}
