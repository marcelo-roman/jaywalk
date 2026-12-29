package platform

import "os"

func newInjector() (Injector, error) {
	if _, err := os.Stat(hidKeyboard); err == nil {
		return newHidgInjector()
	}
	return newUinputInjector()
}
