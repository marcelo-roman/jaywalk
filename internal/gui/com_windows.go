package gui

import (
	"runtime"
	"syscall"
	"unsafe"

	"github.com/marcelo-roman/jaywalk/internal/clipboard"
	"golang.org/x/sys/windows"
)

type dropTable struct {
	QueryInterface, AddRef, Release      uintptr
	DragEnter, DragOver, DragLeave, Drop uintptr
}

type dropTarget struct {
	table *dropTable
	files bool
}

type format struct {
	clip   uint16
	device uintptr
	aspect uint32
	index  int32
	medium uint32
}

type medium struct {
	kind   uint32
	handle uintptr
	owner  uintptr
}

const (
	sOK          = 0
	eNoInterface = 0x80004002
	effectNone   = 0
	effectCopy   = 1
	cfHDrop      = 15
	aspectWhole  = 1
	inGlobal     = 1
)

var (
	iidUnknown    = windows.GUID{Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidDropTarget = windows.GUID{Data1: 0x122, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}

	theDropTable = dropTable{
		QueryInterface: windows.NewCallback(func(this uintptr, id *windows.GUID, out *uintptr) uintptr {
			if *id != iidUnknown && *id != iidDropTarget {
				*out = 0
				return eNoInterface
			}
			*out = this
			return sOK
		}),
		AddRef:  windows.NewCallback(func(uintptr) uintptr { return 2 }),
		Release: windows.NewCallback(func(uintptr) uintptr { return 1 }),
		DragEnter: windows.NewCallback(func(this, data, keys, at uintptr, effect *uint32) uintptr {
			f := hdrop()
			dragging(func(w *window) {
				w.drops.files = method(data, 5, uintptr(unsafe.Pointer(&f))) == sOK
				*effect = w.hold(at)
			})
			return sOK
		}),
		DragOver: windows.NewCallback(func(this, keys, at uintptr, effect *uint32) uintptr {
			dragging(func(w *window) { *effect = w.hold(at) })
			return sOK
		}),
		DragLeave: windows.NewCallback(func(this uintptr) uintptr {
			dragging(func(w *window) { w.letGo() })
			return sOK
		}),
		Drop: windows.NewCallback(func(this, data, keys, at uintptr, effect *uint32) uintptr {
			dragging(func(w *window) {
				*effect = w.hold(at)
				tile := w.view.tile(w.view.over)
				w.letGo()
				if *effect == effectNone || tile == nil {
					return
				}
				f, m := hdrop(), medium{}
				if method(data, 3, uintptr(unsafe.Pointer(&f)), uintptr(unsafe.Pointer(&m))) != sOK {
					return
				}
				paths := clipboard.Paths(m.handle)
				procReleaseMedium.Call(uintptr(unsafe.Pointer(&m)))
				w.view.chosen = tile.Name
				w.app.SendFiles(w.view.machineOf(tile.Name), paths)
			})
			return sOK
		}),
	}
)

func hdrop() format { return format{clip: cfHDrop, aspect: aspectWhole, index: -1, medium: inGlobal} }

//go:uintptrescapes
func method(object uintptr, index uintptr, args ...uintptr) uint32 {
	table := *(*uintptr)(fromSystem(object))
	call := *(*uintptr)(fromSystem(table + index*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(call, append([]uintptr{object}, args...)...)
	return uint32(r)
}

func dragging(do func(*window)) {
	if w := shown.Load(); w != nil && w.drops != nil {
		do(w)
	}
}

func (w *window) takeDrops() {
	w.drops = &dropTarget{table: &theDropTable}
	procRegisterDragDrop.Call(w.hwnd, uintptr(unsafe.Pointer(w.drops)))
}

func (w *window) hold(at uintptr) uint32 {
	if !w.drops.files {
		return effectNone
	}
	v := w.view
	if v.page != screensPage {
		v.open(screensPage)
	}
	p := point{int32(uint32(at)), int32(uint32(uint64(at) >> 32))}
	procScreenToClient.Call(w.hwnd, uintptr(unsafe.Pointer(&p)))
	over := v.tileAt(int(p.X), int(p.Y))
	t := v.tile(over)
	if t == nil || !v.takesFiles(*t) {
		over = ""
	}
	if !v.held || v.over != over {
		v.held, v.over, w.dirty = true, over, true
	}
	w.render()
	if over == "" {
		return effectNone
	}
	return effectCopy
}

func (w *window) letGo() {
	w.view.held, w.view.over, w.dirty = false, "", true
}

var (
	clsidOpenDialog = windows.GUID{Data1: 0xDC1C5A9C, Data2: 0xE88A, Data3: 0x4DDE, Data4: [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7}}
	iidOpenDialog   = windows.GUID{Data1: 0xD57C7288, Data2: 0xD4AD, Data3: 0x4768, Data4: [8]byte{0xBE, 0x02, 0x9D, 0x96, 0x95, 0x32, 0xD9, 0x60}}
)

const (
	inProcess       = 1
	pickFolders     = 0x20
	onlyFiles       = 0x40
	severalFiles    = 0x200
	pathName        = 0x80058000
	methodRelease   = 2
	dialogShow      = 3
	dialogOptions   = 9
	dialogResults   = 27
	arrayCount      = 7
	arrayItem       = 8
	itemDisplayName = 5
)

func (w *window) pick(folder bool) []string {
	w.modal = true
	defer func() { w.modal = false }()
	return pick(w.hwnd, folder)
}

func pickFiles() []string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	procOleInitialize.Call(0)
	defer procOleUninitialize.Call()
	return pick(0, false)
}

func pick(owner uintptr, folder bool) []string {
	var dialog uintptr
	if r, _, _ := procCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidOpenDialog)), 0, inProcess,
		uintptr(unsafe.Pointer(&iidOpenDialog)), uintptr(unsafe.Pointer(&dialog))); r != sOK || dialog == 0 {
		return nil
	}
	defer method(dialog, methodRelease)
	options := uintptr(onlyFiles | severalFiles)
	if folder {
		options = onlyFiles | pickFolders
	}
	method(dialog, dialogOptions, options)
	r := method(dialog, dialogShow, owner)
	var items uintptr
	if r != sOK || method(dialog, dialogResults, uintptr(unsafe.Pointer(&items))) != sOK {
		return nil
	}
	defer method(items, methodRelease)
	var count uint32
	method(items, arrayCount, uintptr(unsafe.Pointer(&count)))
	var out []string
	for i := range count {
		var item, name uintptr
		if method(items, arrayItem, uintptr(i), uintptr(unsafe.Pointer(&item))) != sOK {
			continue
		}
		if method(item, itemDisplayName, pathName, uintptr(unsafe.Pointer(&name))) == sOK {
			out = append(out, windows.UTF16PtrToString((*uint16)(fromSystem(name))))
			procCoTaskMemFree.Call(name)
		}
		method(item, methodRelease)
	}
	return out
}
