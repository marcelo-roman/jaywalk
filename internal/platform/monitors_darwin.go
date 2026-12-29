//go:build darwin && cgo

package platform

/*
#include "mac.h"
*/
import "C"

import "github.com/marcelo-roman/pointerdeck/internal/geom"

func monitors() []geom.Rect {
	var ids [16]C.uint
	var n C.uint
	if C.pointerdeck_displays(&ids[0], 16, &n) == 0 || n == 0 {
		return []geom.Rect{desktopBounds()}
	}
	out := make([]geom.Rect, 0, int(n))
	for i := 0; i < int(n); i++ {
		var x, y, w, h C.double
		C.pointerdeck_display_bounds(ids[i], &x, &y, &w, &h)
		out = append(out, geom.Rect{X: int32(x), Y: int32(y), W: int32(w), H: int32(h)})
	}
	return out
}
