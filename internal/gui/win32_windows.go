package gui

import (
	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	dwmapi   = windows.NewLazySystemDLL("dwmapi.dll")

	procRegisterClassEx         = user32.NewProc("RegisterClassExW")
	procCreateWindowEx          = user32.NewProc("CreateWindowExW")
	procDefWindowProc           = user32.NewProc("DefWindowProcW")
	procCallWindowProc          = user32.NewProc("CallWindowProcW")
	procSetWindowLongPtr        = user32.NewProc("SetWindowLongPtrW")
	procGetDlgCtrlID            = user32.NewProc("GetDlgCtrlID")
	procDestroyWindow           = user32.NewProc("DestroyWindow")
	procShowWindow              = user32.NewProc("ShowWindow")
	procUpdateWindow            = user32.NewProc("UpdateWindow")
	procRedrawWindow            = user32.NewProc("RedrawWindow")
	procIsIconic                = user32.NewProc("IsIconic")
	procIsDialogMessage         = user32.NewProc("IsDialogMessageW")
	procGetMessage              = user32.NewProc("GetMessageW")
	procTranslateMessage        = user32.NewProc("TranslateMessage")
	procDispatchMessage         = user32.NewProc("DispatchMessageW")
	procPostQuitMessage         = user32.NewProc("PostQuitMessage")
	procPostMessage             = user32.NewProc("PostMessageW")
	procSetWindowText           = user32.NewProc("SetWindowTextW")
	procGetClientRect           = user32.NewProc("GetClientRect")
	procBeginPaint              = user32.NewProc("BeginPaint")
	procEndPaint                = user32.NewProc("EndPaint")
	procSetCapture              = user32.NewProc("SetCapture")
	procReleaseCapture          = user32.NewProc("ReleaseCapture")
	procTrackMouseEvent         = user32.NewProc("TrackMouseEvent")
	procGetDpiForWindow         = user32.NewProc("GetDpiForWindow")
	procSetWindowPos            = user32.NewProc("SetWindowPos")
	procSetForeground           = user32.NewProc("SetForegroundWindow")
	procLoadCursor              = user32.NewProc("LoadCursorW")
	procLoadIcon                = user32.NewProc("LoadIconW")
	procSetFocus                = user32.NewProc("SetFocus")
	procSetTimer                = user32.NewProc("SetTimer")
	procGetSysColor             = user32.NewProc("GetSysColor")
	procSystemParametersInfo    = user32.NewProc("SystemParametersInfoW")
	procOpenClipboard           = user32.NewProc("OpenClipboard")
	procCloseClipboard          = user32.NewProc("CloseClipboard")
	procEmptyClipboard          = user32.NewProc("EmptyClipboard")
	procSetClipboardData        = user32.NewProc("SetClipboardData")
	procRegisterClipboardFormat = user32.NewProc("RegisterClipboardFormatW")

	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	procBitBlt             = gdi32.NewProc("BitBlt")
	procGdiFlush           = gdi32.NewProc("GdiFlush")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procSetBkMode          = gdi32.NewProc("SetBkMode")
	procSetTextColor       = gdi32.NewProc("SetTextColor")
	procCreateFont         = gdi32.NewProc("CreateFontW")
	procGetTextFace        = gdi32.NewProc("GetTextFaceW")
	procGetTextExtent      = gdi32.NewProc("GetTextExtentPoint32W")
	procTextOut            = gdi32.NewProc("TextOutW")

	procGetModuleHandle = kernel32.NewProc("GetModuleHandleW")
	procGlobalAlloc     = kernel32.NewProc("GlobalAlloc")
	procGlobalLock      = kernel32.NewProc("GlobalLock")
	procGlobalUnlock    = kernel32.NewProc("GlobalUnlock")
	procMoveMemory      = kernel32.NewProc("RtlMoveMemory")

	procDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
)

const (
	wsOverlappedWindow = 0x00CF0000
	wsClipChildren     = 0x02000000
	wsClipSiblings     = 0x04000000
	wsChild            = 0x40000000
	wsVisible          = 0x10000000
	wsTabStop          = 0x00010000
	bsOwnerDraw        = 0x000B

	wmCreate         = 0x0001
	wmDestroy        = 0x0002
	wmSize           = 0x0005
	wmSetFocus       = 0x0007
	wmKillFocus      = 0x0008
	wmPaint          = 0x000F
	wmClose          = 0x0010
	wmEraseBkgnd     = 0x0014
	wmSysColorChange = 0x0015
	wmSettingChange  = 0x001A
	wmGetMinMaxInfo  = 0x0024
	wmDrawItem       = 0x002B
	wmGetDlgCode     = 0x0087
	wmKeyDown        = 0x0100
	wmCommand        = 0x0111
	wmTimer          = 0x0113
	wmMouseMove      = 0x0200
	wmLButtonDown    = 0x0201
	wmLButtonUp      = 0x0202
	wmLButtonDouble  = 0x0203
	wmCaptureChanged = 0x0215
	wmMouseLeave     = 0x02A3
	wmDpiChanged     = 0x02E0
	wmThemeChanged   = 0x031A

	dlgcWantArrows = 0x0001
	idOK           = 1
	idCancel       = 2

	vkTab    = 0x09
	vkLeft   = 0x25
	vkUp     = 0x26
	vkRight  = 0x27
	vkDown   = 0x28
	vkDelete = 0x2E

	swShow    = 5
	swRestore = 9

	swpNoSize      = 0x0001
	swpNoMove      = 0x0002
	swpNoZOrder    = 0x0004
	swpNoRedraw    = 0x0008
	swpNoActivate  = 0x0010
	swpNoCopyBits  = 0x0100
	rdwInvalidate  = 0x0001
	rdwNoErase     = 0x0020
	rdwAllChildren = 0x0080
	rdwUpdateNow   = 0x0100

	tmeLeave    = 0x0002
	srcCopy     = 0x00CC0020
	transparent = 1

	colorWindow        = 5
	colorWindowText    = 8
	colorHighlight     = 13
	colorHighlightText = 14

	spiGetWorkArea     = 0x0030
	spiGetHighContrast = 0x0042
	hcfOn              = 0x0001

	dwmDarkTitle    = 20
	dwmCaptionColor = 35
	dwmDefaultColor = 0xFFFFFFFF

	cfUnicodeText = 13
	gmemMoveable  = 0x0002

	idcArrow       = 32512
	fwNormal       = 400
	fwSemibold     = 600
	defaultCharSet = 1
	antialiased    = 4
)

type rect struct{ Left, Top, Right, Bottom int32 }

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

type minMaxInfo struct {
	ptReserved     point
	ptMaxSize      point
	ptMaxPosition  point
	ptMinTrackSize point
	ptMaxTrackSize point
}

type paintStruct struct {
	hdc         windows.Handle
	fErase      int32
	rcPaint     rect
	fRestore    int32
	fIncUpdate  int32
	rgbReserved [32]byte
}

type drawItem struct {
	CtlType    uint32
	CtlID      uint32
	itemID     uint32
	itemAction uint32
	itemState  uint32
	hwndItem   windows.Handle
	hDC        windows.Handle
	rcItem     rect
	itemData   uintptr
}

type trackMouse struct {
	cbSize      uint32
	dwFlags     uint32
	hwndTrack   windows.Handle
	dwHoverTime uint32
}

type highContrast struct {
	cbSize            uint32
	dwFlags           uint32
	lpszDefaultScheme *uint16
}

type bitmapInfoHeader struct {
	biSize          uint32
	biWidth         int32
	biHeight        int32
	biPlanes        uint16
	biBitCount      uint16
	biCompression   uint32
	biSizeImage     uint32
	biXPelsPerMeter int32
	biYPelsPerMeter int32
	biClrUsed       uint32
	biClrImportant  uint32
}

func loWord(v uintptr) int { return int(int16(v & 0xFFFF)) }
func hiWord(v uintptr) int { return int(int16(v >> 16 & 0xFFFF)) }

func utf16(s string) *uint16 { return windows.StringToUTF16Ptr(s) }
