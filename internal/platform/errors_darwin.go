//go:build darwin && cgo

package platform

import (
	"fmt"
	"os"
)

// notTrusted spells out the whole cure, because the usual reason for landing
// here twice is a stale entry: the permission is bound to the signature of the
// executable, so a rebuilt binary is a stranger to it even though the old name
// is still sitting in the list, switched on.
func notTrusted() error {
	me, err := os.Executable()
	if err != nil {
		me = "the flit binary"
	}
	return fmt.Errorf("not trusted for Accessibility: open System Settings > "+
		"Privacy & Security > Accessibility, remove any older flit entry with "+
		"the minus button, then add %s and switch it on", me)
}
