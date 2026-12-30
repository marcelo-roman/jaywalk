//go:build !windows && !linux && !(darwin && cgo)

package platform

import (
	"errors"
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
		return errors.New("on macOS, Jaywalk needs cgo: build with CGO_ENABLED=1")
	}
	return fmt.Errorf("no input backend for %s yet", runtime.GOOS)
}
