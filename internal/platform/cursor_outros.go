//go:build !windows

package platform

import "flit/internal/geom"

// Confinamento only means something on Windows, where a program can keep the
// pointer inside a box for everybody.
func Confinamento() (geom.Rect, bool) { return geom.Rect{}, false }

// Soltar has nothing to release.
func Soltar() {}
