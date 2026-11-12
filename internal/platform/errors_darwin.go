//go:build darwin && cgo

package platform

import (
	"fmt"
	"os"
)

func notTrusted() error {
	me, err := os.Executable()
	if err != nil {
		me = "the flit binary"
	}
	return fmt.Errorf("not trusted for Accessibility: open System Settings > "+
		"Privacy & Security > Accessibility, remove any older flit entry with "+
		"the minus button, then add %s and switch it on", me)
}
