//go:build !windows

package main

import "runtime/debug"

func giveMemoryBack() { debug.FreeOSMemory() }
