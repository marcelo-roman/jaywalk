package menu

import (
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32 = windows.NewLazySystemDLL("user32.dll")

	procCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	procAppendMenu          = user32.NewProc("AppendMenuW")
	procSetMenuDefaultItem  = user32.NewProc("SetMenuDefaultItem")
	procTrackPopupMenuEx    = user32.NewProc("TrackPopupMenuEx")
	procDestroyMenu         = user32.NewProc("DestroyMenu")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procPostMessage         = user32.NewProc("PostMessageW")
)

const (
	mfGrayed    = 0x0001
	mfChecked   = 0x0008
	mfPopup     = 0x0010
	mfSeparator = 0x0800

	tpmRightButton = 0x0002
	tpmNoNotify    = 0x0080
	tpmReturnCmd   = 0x0100

	firstWithDark  = 17763
	setAppMode     = 135
	flushMenuTheme = 136
	allowDark      = 1
)

var followTheme = sync.OnceFunc(func() {
	if windows.RtlGetVersion().BuildNumber < firstWithDark {
		return
	}
	theme := windows.NewLazySystemDLL("uxtheme.dll")
	if theme.Load() != nil {
		return
	}
	for _, call := range []struct{ ordinal, value uintptr }{{setAppMode, allowDark}, {flushMenuTheme, 0}} {
		if proc, err := windows.GetProcAddressByOrdinal(windows.Handle(theme.Handle()), call.ordinal); err == nil {
			callOne(proc, call.value)
		}
	}
})

type builder struct{ all []Item }

func (b *builder) build(items []Item) uintptr {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return 0
	}
	for _, item := range Tidy(items) {
		if item.line() {
			procAppendMenu.Call(menu, mfSeparator, 0, 0)
			continue
		}
		b.all = append(b.all, item)
		id, flags := uintptr(len(b.all)), uintptr(0)
		if item.Checked {
			flags |= mfChecked
		}
		if item.Off || item.Do == nil && len(item.Items) == 0 {
			flags |= mfGrayed
		}
		target := id
		if len(item.Items) > 0 {
			target = b.build(item.Items)
			flags |= mfPopup
		}
		procAppendMenu.Call(menu, flags, target, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(item.Label))))
		if item.Main {
			procSetMenuDefaultItem.Call(menu, id, 0)
		}
	}
	return menu
}

func Show(owner uintptr, x, y int32, items []Item) func() {
	followTheme()
	var b builder
	menu := b.build(items)
	if menu == 0 {
		return nil
	}
	defer procDestroyMenu.Call(menu)
	procSetForegroundWindow.Call(owner)
	id, _, _ := procTrackPopupMenuEx.Call(menu, tpmRightButton|tpmNoNotify|tpmReturnCmd, uintptr(x), uintptr(y), owner, 0)
	procPostMessage.Call(owner, 0, 0, 0)
	if id == 0 || int(id) > len(b.all) {
		return nil
	}
	return b.all[id-1].Do
}
