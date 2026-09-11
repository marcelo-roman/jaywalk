//go:build !(darwin && cgo)

package platform

// Trusted reports whether the process may read and post input events. Only
// macOS gates that, so everywhere else the answer is yes.
func Trusted(prompt bool) bool { return true }
