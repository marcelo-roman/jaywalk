//go:build darwin && cgo

package platform

import (
	"fmt"
	"os"
)

func notTrusted() error {
	me, err := os.Executable()
	if err != nil {
		me = "the jaywalk binary"
	}
	return fmt.Errorf("not trusted for Accessibility: open System Settings > "+
		"Privacy & Security > Accessibility, remove any older Jaywalk entry with "+
		"the minus button, then add %s and switch it on", me)
}
