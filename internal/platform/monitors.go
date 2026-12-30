package platform

import (
	"slices"

	"github.com/marcelo-roman/jaywalk/internal/geom"
)

func Monitors() []geom.Rect {
	all := monitors()
	if i := slices.IndexFunc(all, func(r geom.Rect) bool { return r.Contains(geom.Point{}) }); i > 0 {
		main := all[i]
		all = slices.Insert(slices.Delete(slices.Clone(all), i, i+1), 0, main)
	}
	return all
}
