//go:build !windows

package mdns

import (
	"syscall"

	"golang.org/x/sys/unix"
)

func reuse(network, address string, c syscall.RawConn) error {
	var err error
	control := c.Control(func(fd uintptr) {
		if err = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_REUSEADDR, 1); err != nil {
			return
		}
		err = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_REUSEPORT, 1)
	})
	if control != nil {
		return control
	}
	return err
}
