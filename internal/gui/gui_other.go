//go:build !windows

package gui

import (
	"context"
	"fmt"
	"runtime"
)

func open(ctx context.Context, configPath string, app App, at Place) error {
	return fmt.Errorf("the settings window is Windows only, and this is %s", runtime.GOOS)
}

func showing() bool { return false }

func StartsWithSystem() bool { return false }
func Firewall() Wall         { return WallUnknown }
func Address() string        { return "" }
func offerEdge(Edge)         {}
func pickFiles() []string    { return nil }
func openReceived(string)    {}
