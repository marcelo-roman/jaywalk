//go:build !windows

package platform

import "github.com/marcelo-roman/pointerdeck/internal/geom"

func Confinement() (geom.Rect, bool) { return geom.Rect{}, false }

func Release() {}
