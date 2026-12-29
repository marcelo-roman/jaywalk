//go:build !windows && !linux && !(darwin && cgo)

package platform

import (
	"fmt"
	"runtime"
)

func newCapture() (Capture, error) {
	return nil, unsupported()
}

func newInjector() (Injector, error) {
	return nil, unsupported()
}

func unsupported() error {
	if runtime.GOOS == "darwin" {
		return fmt.Errorf("Pointerdeck needs cgo on macOS: build with CGO_ENABLED=1")
	}
	return fmt.Errorf("Pointerdeck has no input backend for %s yet", runtime.GOOS)
}
