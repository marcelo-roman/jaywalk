package platform

// NewCapture opens the local keyboard and mouse for reading.
func NewCapture() (Capture, error) { return newCapture() }

// NewInjector opens the local keyboard and mouse for writing.
func NewInjector() (Injector, error) { return newInjector() }
