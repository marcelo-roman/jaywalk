//go:build !windows

package gui

import (
	"context"
	"fmt"
	"runtime"
)

func open(ctx context.Context, configPath string, onSave func()) error {
	return fmt.Errorf("a janela de configuração ainda é só do Windows, e isto é %s", runtime.GOOS)
}
