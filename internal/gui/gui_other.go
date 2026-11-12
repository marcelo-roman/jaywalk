//go:build !windows

package gui

import (
	"context"
	"fmt"
	"runtime"
)

func open(ctx context.Context, configPath string, onSave func()) error {
	return fmt.Errorf("the settings window is Windows only, and this is %s", runtime.GOOS)
}
