package main

import (
	"runtime/debug"

	"golang.org/x/sys/windows"
)

var procEmptyWorkingSet = windows.NewLazySystemDLL("kernel32.dll").NewProc("K32EmptyWorkingSet")

func giveMemoryBack() {
	debug.FreeOSMemory()
	procEmptyWorkingSet.Call(uintptr(windows.CurrentProcess()))
}
