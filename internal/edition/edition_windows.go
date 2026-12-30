package edition

import (
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const longestName = 256

var (
	kernel32          = windows.NewLazySystemDLL("kernel32.dll")
	procGetFamilyName = kernel32.NewProc("GetCurrentPackageFamilyName")
)

var FamilyName = sync.OnceValue(func() string {
	if procGetFamilyName.Find() != nil {
		return ""
	}
	name := make([]uint16, longestName)
	length := uint32(len(name))
	if r, _, _ := procGetFamilyName.Call(uintptr(unsafe.Pointer(&length)), uintptr(unsafe.Pointer(&name[0]))); r != 0 {
		return ""
	}
	return windows.UTF16ToString(name)
})
