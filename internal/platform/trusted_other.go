//go:build !(darwin && cgo)

package platform

func Trusted(prompt bool) bool { return true }
