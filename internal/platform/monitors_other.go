//go:build !windows && !(darwin && cgo)

package platform

import "flit/internal/geom"

func monitors() []geom.Rect { return nil }
