//go:build !windows && !(darwin && cgo)

package platform

import "github.com/marcelo-roman/jaywalk/internal/geom"

func monitors() []geom.Rect { return nil }
