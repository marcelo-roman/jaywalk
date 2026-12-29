package clipboard

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")

	procRegisterClassEx         = user32.NewProc("RegisterClassExW")
	procCreateWindowEx          = user32.NewProc("CreateWindowExW")
	procDestroyWindow           = user32.NewProc("DestroyWindow")
	procDefWindowProc           = user32.NewProc("DefWindowProcW")
	procGetMessage              = user32.NewProc("GetMessageW")
	procDispatchMessage         = user32.NewProc("DispatchMessageW")
	procPostMessage             = user32.NewProc("PostMessageW")
	procPostQuitMessage         = user32.NewProc("PostQuitMessage")
	procAddClipboardListener    = user32.NewProc("AddClipboardFormatListener")
	procRemoveClipboardListener = user32.NewProc("RemoveClipboardFormatListener")
	procOpenClipboard           = user32.NewProc("OpenClipboard")
	procCloseClipboard          = user32.NewProc("CloseClipboard")
	procEmptyClipboard          = user32.NewProc("EmptyClipboard")
	procGetClipboardData        = user32.NewProc("GetClipboardData")
	procSetClipboardData        = user32.NewProc("SetClipboardData")
	procGetClipboardOwner       = user32.NewProc("GetClipboardOwner")
	procIsFormatAvailable       = user32.NewProc("IsClipboardFormatAvailable")
	procRegisterFormat          = user32.NewProc("RegisterClipboardFormatW")
	procGetModuleHandle         = kernel32.NewProc("GetModuleHandleW")
	procGlobalAlloc             = kernel32.NewProc("GlobalAlloc")
	procGlobalFree              = kernel32.NewProc("GlobalFree")
	procGlobalLock              = kernel32.NewProc("GlobalLock")
	procGlobalUnlock            = kernel32.NewProc("GlobalUnlock")
	procGlobalSize              = kernel32.NewProc("GlobalSize")
	procMoveMemory              = kernel32.NewProc("RtlMoveMemory")
	procDragQueryFile           = shell32.NewProc("DragQueryFileW")
)

const (
	cfDIB         = 8
	cfUnicodeText = 13
	cfHDrop       = 15

	gmemMoveable = 0x0002

	wmClose           = 0x0010
	wmDestroy         = 0x0002
	wmClipboardUpdate = 0x031D

	dropFilesSize = 20
	dropCopy      = 1
)

var messageOnly = ^uintptr(2)

var passed = []string{"HTML Format", "Rich Text Format", "PNG"}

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

type msg struct {
	hwnd     windows.Handle
	message  uint32
	wParam   uintptr
	lParam   uintptr
	time     uint32
	x, y     int32
	lPrivate uint32
}

type winBoard struct {
	hwnd    atomic.Uintptr
	changed atomic.Pointer[func()]
	formats map[string]uintptr
}

var theBoard atomic.Pointer[winBoard]

func open() (Board, error) {
	if b := theBoard.Load(); b != nil {
		return b, nil
	}
	b := &winBoard{formats: map[string]uintptr{Text: cfUnicodeText, Image: cfDIB}}
	for _, name := range append([]string{exclude, ignore, history, cloud, effect}, passed...) {
		id, _, err := procRegisterFormat.Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(name))))
		if id == 0 {
			return nil, fmt.Errorf("clipboard: cannot register %q: %w", name, err)
		}
		b.formats[name] = id
	}
	ready := make(chan error)
	go b.serve(ready)
	if err := <-ready; err != nil {
		return nil, err
	}
	theBoard.Store(b)
	return b, nil
}

const (
	exclude = "ExcludeClipboardContentFromMonitorProcessing"
	ignore  = "Clipboard Viewer Ignore"
	history = "CanIncludeInClipboardHistory"
	cloud   = "CanUploadToCloudClipboard"
	effect  = "Preferred DropEffect"
)

var windowProc = windows.NewCallback(func(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmClipboardUpdate:
		if b := theBoard.Load(); b != nil {
			b.updated()
		}
		return 0
	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(hwnd, uintptr(message), wParam, lParam)
	return r
})

func (b *winBoard) serve(ready chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	inst, _, _ := procGetModuleHandle.Call(0)
	class := windows.StringToUTF16Ptr("jaywalkClipboard")
	wc := wndClassEx{lpfnWndProc: windowProc, hInstance: windows.Handle(inst), lpszClassName: class}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	hwnd, _, err := procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(class)), 0, 0, 0, 0, 0, 0, messageOnly, 0, inst, 0)
	if hwnd == 0 {
		ready <- fmt.Errorf("clipboard: cannot create the window: %w", err)
		return
	}
	b.hwnd.Store(hwnd)
	if r, _, err := procAddClipboardListener.Call(hwnd); r == 0 {
		ready <- fmt.Errorf("clipboard: cannot listen: %w", err)
		return
	}
	defer procRemoveClipboardListener.Call(hwnd)
	ready <- nil
	var m msg
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func (b *winBoard) updated() {
	if owner, _, _ := procGetClipboardOwner.Call(); owner == b.hwnd.Load() {
		return
	}
	if f := b.changed.Load(); f != nil {
		(*f)()
	}
}

func (b *winBoard) Watch(ctx context.Context, changed func()) {
	b.changed.Store(&changed)
	context.AfterFunc(ctx, func() { b.changed.CompareAndSwap(&changed, nil) })
}

func (b *winBoard) with(do func() error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var err error
	for range 15 {
		var r uintptr
		if r, _, err = procOpenClipboard.Call(b.hwnd.Load()); r != 0 {
			defer procCloseClipboard.Call()
			return do()
		}
		time.Sleep(20 * time.Millisecond)
	}
	return fmt.Errorf("clipboard: another program holds it: %w", err)
}

func (b *winBoard) has(name string) bool {
	r, _, _ := procIsFormatAvailable.Call(b.formats[name])
	return r != 0
}

func (b *winBoard) forbidden(name string) bool {
	data, err := get(b.formats[name])
	return err == nil && len(data) >= 4 && binary.LittleEndian.Uint32(data) == 0
}

func (b *winBoard) private() bool {
	return b.has(exclude) || b.has(ignore) || b.has(history) && b.forbidden(history) || b.has(cloud) && b.forbidden(cloud)
}

func (b *winBoard) Read() (Content, error) {
	var c Content
	err := b.with(func() error {
		if b.private() {
			return nil
		}
		if r, _, _ := procIsFormatAvailable.Call(cfHDrop); r != 0 {
			c.Files = dropped()
			return nil
		}
		names := append([]string{Text}, passed[:2]...)
		if !b.has(Text) {
			names = []string{passed[2], Image}
		}
		total := 0
		for _, name := range names {
			if !b.has(name) {
				continue
			}
			data, err := get(b.formats[name])
			if err != nil || len(data) == 0 || total+len(data) > Largest {
				continue
			}
			if name == Text {
				data = fromUTF16(data)
			}
			total += len(data)
			c.Formats = append(c.Formats, Format{name, data})
		}
		return nil
	})
	return c, err
}

func (b *winBoard) Write(c Content) error {
	return b.with(func() error {
		if r, _, err := procEmptyClipboard.Call(); r == 0 {
			return fmt.Errorf("clipboard: cannot empty it: %w", err)
		}
		if len(c.Files) > 0 {
			return errors.Join(put(cfHDrop, dropFiles(c.Files)), put(b.formats[effect], binary.LittleEndian.AppendUint32(nil, dropCopy)))
		}
		var all error
		for _, f := range c.Formats {
			id, known := b.formats[f.Name]
			if !known || f.Name != Text && f.Name != Image && !slices.Contains(passed, f.Name) {
				continue
			}
			data := f.Data
			if f.Name == Text {
				data = toUTF16(string(data))
			}
			all = errors.Join(all, put(id, data))
		}
		return all
	})
}

func get(format uintptr) ([]byte, error) {
	memory, _, err := procGetClipboardData.Call(format)
	if memory == 0 {
		return nil, err
	}
	size, _, _ := procGlobalSize.Call(memory)
	if size == 0 || size > Largest {
		return nil, fmt.Errorf("clipboard: %d bytes", size)
	}
	at, _, err := procGlobalLock.Call(memory)
	if at == 0 {
		return nil, err
	}
	defer procGlobalUnlock.Call(memory)
	out := make([]byte, size)
	procMoveMemory.Call(uintptr(unsafe.Pointer(&out[0])), at, size)
	return out, nil
}

func put(format uintptr, data []byte) error {
	if len(data) == 0 {
		return nil
	}
	memory, _, err := procGlobalAlloc.Call(gmemMoveable, uintptr(len(data)))
	if memory == 0 {
		return err
	}
	at, _, err := procGlobalLock.Call(memory)
	if at == 0 {
		procGlobalFree.Call(memory)
		return err
	}
	procMoveMemory.Call(at, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
	procGlobalUnlock.Call(memory)
	if r, _, err := procSetClipboardData.Call(format, memory); r == 0 {
		procGlobalFree.Call(memory)
		return fmt.Errorf("clipboard: format %d was refused: %w", format, err)
	}
	return nil
}

func dropped() []string {
	drop, _, _ := procGetClipboardData.Call(cfHDrop)
	if drop == 0 {
		return nil
	}
	return Paths(drop)
}

func Paths(drop uintptr) []string {
	count, _, _ := procDragQueryFile.Call(drop, 0xFFFFFFFF, 0, 0)
	out := make([]string, 0, count)
	for i := range count {
		size, _, _ := procDragQueryFile.Call(drop, i, 0, 0)
		buf := make([]uint16, size+1)
		procDragQueryFile.Call(drop, i, uintptr(unsafe.Pointer(&buf[0])), size+1)
		out = append(out, syscall.UTF16ToString(buf))
	}
	return out
}

func dropFiles(paths []string) []byte {
	out := make([]byte, dropFilesSize)
	binary.LittleEndian.PutUint32(out, dropFilesSize)
	out[16] = 1
	for _, p := range paths {
		out = append(out, toUTF16(p)...)
	}
	return append(out, 0, 0)
}

func toUTF16(s string) []byte {
	units := utf16.Encode([]rune(s))
	out := make([]byte, 0, len(units)*2+2)
	for _, u := range units {
		out = binary.LittleEndian.AppendUint16(out, u)
	}
	return append(out, 0, 0)
}

func fromUTF16(data []byte) []byte {
	units := make([]uint16, 0, len(data)/2)
	for i := 0; i+1 < len(data); i += 2 {
		u := binary.LittleEndian.Uint16(data[i:])
		if u == 0 {
			break
		}
		units = append(units, u)
	}
	return []byte(string(utf16.Decode(units)))
}
