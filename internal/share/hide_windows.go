package share

import (
	"math"

	"golang.org/x/sys/windows"
)

func hide(path string) error {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	return windows.SetFileAttributes(p, windows.FILE_ATTRIBUTE_HIDDEN)
}

func room(folder string) (free int64, known bool) {
	p, err := windows.UTF16PtrFromString(folder)
	if err != nil {
		return 0, false
	}
	var mine uint64
	if err := windows.GetDiskFreeSpaceEx(p, &mine, nil, nil); err != nil {
		return 0, false
	}
	return int64(min(mine, math.MaxInt64)), true
}
