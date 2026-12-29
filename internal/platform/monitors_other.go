//go:build !windows && !(darwin && cgo)

package platform

import "github.com/marcelo-roman/pointerdeck/internal/geom"

func monitors() []geom.Rect { return nil }
