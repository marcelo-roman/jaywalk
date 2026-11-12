//go:build !windows

package platform

import "flit/internal/geom"

func Confinement() (geom.Rect, bool) { return geom.Rect{}, false }

func Release() {}
