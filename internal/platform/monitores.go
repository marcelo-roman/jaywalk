package platform

import "flit/internal/geom"

// Monitors lists the screens this machine has, in the order the system gives
// them. A client can be told to use only one of them, and then that monitor
// behaves as if it were the whole desktop.
func Monitors() []geom.Rect { return monitors() }
