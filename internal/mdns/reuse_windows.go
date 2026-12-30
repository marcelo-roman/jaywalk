//go:build windows

package mdns

import (
	"syscall"

	"golang.org/x/sys/windows"
)

func reuse(network, address string, c syscall.RawConn) error {
	var err error
	control := c.Control(func(fd uintptr) {
		err = windows.SetsockoptInt(windows.Handle(fd), windows.SOL_SOCKET, windows.SO_REUSEADDR, 1)
	})
	if control != nil {
		return control
	}
	return err
}
