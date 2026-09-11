//go:build windows

package mdns

import (
	"syscall"

	"golang.org/x/sys/windows"
)

// reuse lets this socket share the mDNS port with whatever responder the
// machine already runs, which on Windows is usually a browser looking for
// cast devices.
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
