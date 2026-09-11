//go:build windows

package platform

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procSetWindowsHookEx      = user32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx   = user32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx        = user32.NewProc("CallNextHookEx")
	procGetMessage            = user32.NewProc("GetMessageW")
	procTranslateMessage      = user32.NewProc("TranslateMessage")
	procDispatchMessage       = user32.NewProc("DispatchMessageW")
	procPostMessage           = user32.NewProc("PostMessageW")
	procDefWindowProc         = user32.NewProc("DefWindowProcW")
	procRegisterClassEx       = user32.NewProc("RegisterClassExW")
	procCreateWindowEx        = user32.NewProc("CreateWindowExW")
	procDestroyWindow         = user32.NewProc("DestroyWindow")
	procShowWindow            = user32.NewProc("ShowWindow")
	procSetLayeredWindowAttrs = user32.NewProc("SetLayeredWindowAttributes")
	procSetCursor             = user32.NewProc("SetCursor")
	procGetCursorPos          = user32.NewProc("GetCursorPos")
	procSetCursorPos          = user32.NewProc("SetCursorPos")
	procGetSystemMetrics      = user32.NewProc("GetSystemMetrics")
	procSendInput             = user32.NewProc("SendInput")
	procPostQuitMessage       = user32.NewProc("PostQuitMessage")
	procSetProcessDPIAware    = user32.NewProc("SetProcessDpiAwarenessContext")
	procGetModuleHandle       = kernel32.NewProc("GetModuleHandleW")
)

const (
	whKeyboardLL = 13
	whMouseLL    = 14

	wmQuit         = 0x0012
	wmSetCursor    = 0x0020
	wmMouseMove    = 0x0200
	wmLButtonDown  = 0x0201
	wmLButtonUp    = 0x0202
	wmRButtonDown  = 0x0204
	wmRButtonUp    = 0x0205
	wmMButtonDown  = 0x0207
	wmMButtonUp    = 0x0208
	wmMouseWheel   = 0x020A
	wmXButtonDown  = 0x020B
	wmXButtonUp    = 0x020C
	wmMouseHWheel  = 0x020E
	wmKeyDown      = 0x0100
	wmKeyUp        = 0x0101
	wmSysKeyDown   = 0x0104
	wmSysKeyUp     = 0x0105
	wmAppSetGrab   = 0x8001
	wmAppShowArrow = 0x8002

	llkhfExtended = 0x01
	llkhfInjected = 0x10
	llkhfUp       = 0x80
	llmhfInjected = 0x01

	smXVirtualScreen  = 76
	smYVirtualScreen  = 77
	smCXVirtualScreen = 78
	smCYVirtualScreen = 79

	wsPopup          = 0x80000000
	wsExLayered      = 0x00080000
	wsExToolWindow   = 0x00000080
	wsExTopMost      = 0x00000008
	wsExNoActivate   = 0x08000000
	swHide           = 0
	swShowNoActivate = 4
	lwaAlpha         = 0x02

	inputMouse    = 0
	inputKeyboard = 1

	mouseEventFMove       = 0x0001
	mouseEventFLeftDown   = 0x0002
	mouseEventFLeftUp     = 0x0004
	mouseEventFRightDown  = 0x0008
	mouseEventFRightUp    = 0x0010
	mouseEventFMiddleDown = 0x0020
	mouseEventFMiddleUp   = 0x0040
	mouseEventFXDown      = 0x0080
	mouseEventFXUp        = 0x0100
	mouseEventFWheel      = 0x0800
	mouseEventFHWheel     = 0x1000
	mouseEventFAbsolute   = 0x8000
	mouseEventFNoCoalesce = 0x2000
	mouseEventFVirtualDsk = 0x4000

	keyEventFExtended = 0x0001
	keyEventFKeyUp    = 0x0002
	keyEventFScanCode = 0x0008
	keyEventFUnicode  = 0x0004

	xButton1 = 0x0001

	vkPause = 0x13

	// flitTag marks the events this process injects, so a capture running on
	// the same machine can tell them apart from the real user.
	flitTag = 0x464C4954

	dpiAwarePerMonitorV2 = ^uintptr(3) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2, which is -4
)

type point struct{ X, Y int32 }

type msg struct {
	hwnd     windows.Handle
	message  uint32
	wParam   uintptr
	lParam   uintptr
	time     uint32
	pt       point
	lPrivate uint32
}

type kbdLLHook struct {
	VkCode      uint32
	ScanCode    uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

type msLLHook struct {
	Pt          point
	MouseData   uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     windows.Handle
	hIcon         windows.Handle
	hCursor       windows.Handle
	hbrBackground windows.Handle
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       windows.Handle
}

type mouseInput struct {
	dx          int32
	dy          int32
	mouseData   uint32
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

type keybdInput struct {
	wVk         uint16
	wScan       uint16
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

type input struct {
	typ  uint32
	_    uint32
	data [32]byte
}

func mouseEvent(flags uint32, dx, dy int32, data uint32) input {
	var in input
	in.typ = inputMouse
	*(*mouseInput)(unsafe.Pointer(&in.data[0])) = mouseInput{
		dx: dx, dy: dy, mouseData: data, dwFlags: flags, dwExtraInfo: flitTag,
	}
	return in
}

func keyEvent(vk, scan uint16, flags uint32) input {
	var in input
	in.typ = inputKeyboard
	*(*keybdInput)(unsafe.Pointer(&in.data[0])) = keybdInput{
		wVk: vk, wScan: scan, dwFlags: flags, dwExtraInfo: flitTag,
	}
	return in
}

func sendInputs(ins ...input) {
	if len(ins) == 0 {
		return
	}
	procSendInput.Call(
		uintptr(len(ins)),
		uintptr(unsafe.Pointer(&ins[0])),
		unsafe.Sizeof(ins[0]),
	)
}

func getSystemMetric(i int32) int32 {
	r, _, _ := procGetSystemMetrics.Call(uintptr(i))
	return int32(r)
}

func getCursorPos() point {
	var p point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	return p
}

func setCursorPos(x, y int32) {
	procSetCursorPos.Call(uintptr(x), uintptr(y))
}

// markDPIAware asks Windows for real pixels, so coordinates match what the
// other machines see instead of being scaled behind our back.
func markDPIAware() {
	if procSetProcessDPIAware.Find() == nil {
		procSetProcessDPIAware.Call(dpiAwarePerMonitorV2)
	}
}
