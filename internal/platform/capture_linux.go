//go:build linux

package platform

import "fmt"

func newCapture() (Capture, error) {
	return nil, fmt.Errorf("this machine can only receive: there is no local input to share")
}
