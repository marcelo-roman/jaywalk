//go:build windows

package platform

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procRegisterRawInputDevices = user32.NewProc("RegisterRawInputDevices")
	procGetRawInputData         = user32.NewProc("GetRawInputData")
)

const (
	wmInput = 0x00FF

	ridevInputSink = 0x00000100
	ridInput       = 0x10000003
	rimTypeMouse   = 0

	mouseMoveAbsolute = 0x01

	usagePageGeneric = 0x01
	usageMouse       = 0x02
)

type rawInputDevice struct {
	usUsagePage uint16
	usUsage     uint16
	dwFlags     uint32
	hwndTarget  windows.Handle
}

type rawInputHeader struct {
	dwType  uint32
	dwSize  uint32
	hDevice windows.Handle
	wParam  uintptr
}

type rawMouse struct {
	usFlags            uint16
	_                  uint16
	ulButtons          uint32
	ulRawButtons       uint32
	lLastX             int32
	lLastY             int32
	ulExtraInformation uint32
}

type rawInput struct {
	header rawInputHeader
	mouse  rawMouse
}

func listenDevice(hwnd windows.Handle) bool {
	rid := rawInputDevice{
		usUsagePage: usagePageGeneric,
		usUsage:     usageMouse,
		dwFlags:     ridevInputSink,
		hwndTarget:  hwnd,
	}
	r, _, _ := procRegisterRawInputDevices.Call(
		uintptr(unsafe.Pointer(&rid)), 1, unsafe.Sizeof(rid))
	return r != 0
}

func rawMotion(lParam uintptr) (int32, int32, bool) {
	var data rawInput
	size := uint32(unsafe.Sizeof(data))
	r, _, _ := procGetRawInputData.Call(lParam, ridInput,
		uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&size)),
		unsafe.Sizeof(rawInputHeader{}))
	if int32(r) < 0 || data.header.dwType != rimTypeMouse {
		return 0, 0, false
	}
	if data.mouse.usFlags&mouseMoveAbsolute != 0 {
		return 0, 0, false
	}
	if data.mouse.lLastX == 0 && data.mouse.lLastY == 0 {
		return 0, 0, false
	}
	return data.mouse.lLastX, data.mouse.lLastY, true
}
