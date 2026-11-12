//go:build !windows

package setup

import "fmt"

func Restart(role string) error {
	return fmt.Errorf("restarting from the window is Windows only; here, stop and start flit by hand")
}
