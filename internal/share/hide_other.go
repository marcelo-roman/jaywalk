//go:build !windows

package share

import "golang.org/x/sys/unix"

func hide(string) error { return nil }

func room(folder string) (free int64, known bool) {
	var disk unix.Statfs_t
	if err := unix.Statfs(folder, &disk); err != nil {
		return 0, false
	}
	return int64(disk.Bavail) * int64(disk.Bsize), true
}
