package gui

import (
	"fmt"
	"math"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/marcelo-roman/jaywalk/internal/clipboard"
	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"golang.org/x/sys/windows"
)

const (
	wmEdge = 0x8001

	wsPopup          = 0x80000000
	wsExTopmost      = 0x00000008
	wsExToolWindow   = 0x00000080
	wsExLayered      = 0x00080000
	wsExNoActivate   = 0x08000000
	lwaAlpha         = 0x2
	swHide           = 0
	swpShowWindow    = 0x0040
	monitorNearest   = 2
	dwmCorners       = 33
	dwmRound         = 2
	queryGetData     = 5
	getData          = 3
	edgeThickness    = 3
	edgeSpan         = 220
	edgeWide         = 330
	edgeTall         = 78
	edgeFaint        = 1
	edgeSolid        = 246
	edgeChecks       = 150
	edgeIdle         = 450 * time.Millisecond
	standardDensity  = 96
	effectiveDensity = 0
)

type monitorInfo struct {
	size    uint32
	monitor rect
	work    rect
	flags   uint32
}

type edgeTarget struct{ table *dropTable }

type edgeWindow struct {
	hwnd    uintptr
	target  edgeTarget
	offered atomic.Pointer[Edge]
	last    atomic.Int64

	now     Edge
	scale   float64
	shown   bool
	over    bool
	files   bool
	letters *gdiLetters
	dc      uintptr
	bitmap  uintptr
	canvas  *canvas
}

var (
	edgeStarts sync.Once
	edge       atomic.Pointer[edgeWindow]
	edgeProc   = windows.NewCallback(handleEdge)

	edgeTable = dropTable{
		QueryInterface: theDropTable.QueryInterface,
		AddRef:         theDropTable.AddRef,
		Release:        theDropTable.Release,
		DragEnter: windows.NewCallback(func(this, data, keys, at uintptr, effect *uint32) uintptr {
			*effect = effectNone
			if e := edge.Load(); e != nil {
				f := hdrop()
				e.files = method(data, queryGetData, uintptr(unsafe.Pointer(&f))) == sOK
				*effect = e.enter()
			}
			return sOK
		}),
		DragOver: windows.NewCallback(func(this, keys, at uintptr, effect *uint32) uintptr {
			*effect = effectNone
			if e := edge.Load(); e != nil && e.over {
				*effect = effectCopy
			}
			return sOK
		}),
		DragLeave: windows.NewCallback(func(this uintptr) uintptr {
			if e := edge.Load(); e != nil {
				e.hide()
			}
			return sOK
		}),
		Drop: windows.NewCallback(func(this, data, keys, at uintptr, effect *uint32) uintptr {
			*effect = effectNone
			if e := edge.Load(); e != nil {
				*effect = e.drop(data)
			}
			return sOK
		}),
	}
)

func offerEdge(offer Edge) {
	edgeStarts.Do(func() { go runEdge() })
	e := edge.Load()
	if e == nil {
		return
	}
	e.offered.Store(&offer)
	e.last.Store(time.Now().UnixNano())
	procPostMessage.Call(e.hwnd, wmEdge, 0, 0)
}

func runEdge() {
	runtime.LockOSThread()
	procOleInitialize.Call(0)
	inst, _, _ := procGetModuleHandle.Call(0)
	class := utf16("jaywalkEdge")
	wc := wndClassEx{lpfnWndProc: edgeProc, hInstance: windows.Handle(inst), lpszClassName: class}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	e := &edgeWindow{target: edgeTarget{&edgeTable}, letters: newLetters(), scale: 1}
	e.dc, _, _ = procCreateCompatibleDC.Call(0)
	e.hwnd, _, _ = procCreateWindowEx.Call(wsExLayered|wsExTopmost|wsExToolWindow|wsExNoActivate, uintptr(unsafe.Pointer(class)), 0,
		wsPopup, 0, 0, 0, 0, 0, 0, inst, 0)
	if e.hwnd == 0 {
		return
	}
	corners := uint32(dwmRound)
	procDwmSetWindowAttribute.Call(e.hwnd, dwmCorners, uintptr(unsafe.Pointer(&corners)), 4)
	procRegisterDragDrop.Call(e.hwnd, uintptr(unsafe.Pointer(&e.target)))
	procSetTimer.Call(e.hwnd, 1, edgeChecks, 0)
	edge.Store(e)

	var m msg
	for {
		if r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0); int32(r) <= 0 {
			return
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func handleEdge(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	if e := edge.Load(); e != nil && e.hwnd == hwnd {
		switch message {
		case wmEdge:
			e.wait()
			return 0
		case wmTimer:
			if e.shown && !e.over && time.Since(time.Unix(0, e.last.Load())) > edgeIdle {
				e.hide()
			}
			return 0
		case wmEraseBkgnd:
			return 1
		case wmPaint:
			e.paint()
			return 0
		}
	}
	r, _, _ := procDefWindowProc.Call(hwnd, uintptr(message), wParam, lParam)
	return r
}

func (e *edgeWindow) wait() {
	offer := e.offered.Load()
	if offer == nil || e.over {
		return
	}
	e.now = *offer
	e.show(e.place(edgeThickness, edgeSpan*2), edgeFaint)
}

func (e *edgeWindow) enter() uint32 {
	if !e.files || !e.shown {
		return effectNone
	}
	e.over = true
	e.show(e.place(edgeWide, edgeTall), edgeSolid)
	return effectCopy
}

func (e *edgeWindow) drop(data uintptr) uint32 {
	offer, ready := e.now, e.over && e.files
	e.hide()
	f, m := hdrop(), medium{}
	if !ready || method(data, getData, uintptr(unsafe.Pointer(&f)), uintptr(unsafe.Pointer(&m))) != sOK {
		return effectNone
	}
	paths := clipboard.Paths(m.handle)
	procReleaseMedium.Call(uintptr(unsafe.Pointer(&m)))
	if len(paths) == 0 || offer.Send == nil {
		return effectNone
	}
	go offer.Send(offer.Machine, paths)
	return effectCopy
}

func (e *edgeWindow) hide() {
	e.shown, e.over = false, false
	procShowWindow.Call(e.hwnd, swHide)
}

func (e *edgeWindow) show(at box, alpha uintptr) {
	e.shown = true
	procSetLayeredAttributes.Call(e.hwnd, 0, alpha, lwaAlpha)
	procSetWindowPos.Call(e.hwnd, topmost, uintptr(at.X), uintptr(at.Y), uintptr(at.W), uintptr(at.H), swpNoActivate|swpShowWindow)
	procInvalidateRect.Call(e.hwnd, 0, 0)
}

func (e *edgeWindow) place(across, along float64) box {
	at := e.now.At
	monitor, _, _ := procMonitorFromPoint.Call(uintptr(uint32(at.X))|uintptr(uint32(at.Y))<<32, monitorNearest)
	info := monitorInfo{}
	info.size = uint32(unsafe.Sizeof(info))
	procGetMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info)))
	var dx, dy uint32
	if r, _, _ := procGetDpiForMonitor.Call(monitor, effectiveDensity, uintptr(unsafe.Pointer(&dx)), uintptr(unsafe.Pointer(&dy))); r == sOK && dx > 0 {
		e.scale = float64(dx) / standardDensity
	}
	m := info.monitor
	thick, long := int(math.Round(across*e.scale)), int(math.Round(along*e.scale))
	slide := func(middle, from, to int32) int {
		return max(min(int(middle)-long/2, int(to)-long), int(from))
	}
	switch e.now.Side {
	case geom.Left:
		return box{int(m.Left), slide(at.Y, m.Top, m.Bottom), thick, long}
	case geom.Right:
		return box{int(m.Right) - thick, slide(at.Y, m.Top, m.Bottom), thick, long}
	case geom.Up:
		return box{slide(at.X, m.Left, m.Right), int(m.Top), long, thick}
	}
	return box{slide(at.X, m.Left, m.Right), int(m.Bottom) - thick, long, thick}
}

func (e *edgeWindow) paint() {
	var ps paintStruct
	dc, _, _ := procBeginPaint.Call(e.hwnd, uintptr(unsafe.Pointer(&ps)))
	defer procEndPaint.Call(e.hwnd, uintptr(unsafe.Pointer(&ps)))
	var size rect
	procGetClientRect.Call(e.hwnd, uintptr(unsafe.Pointer(&size)))
	w, h := int(size.Right), int(size.Bottom)
	if w <= 0 || h <= 0 || !e.fit(w, h) {
		return
	}
	e.draw()
	procGdiFlush.Call()
	procBitBlt.Call(dc, 0, 0, uintptr(w), uintptr(h), e.dc, 0, 0, srcCopy)
}

func (e *edgeWindow) fit(w, h int) bool {
	if e.canvas != nil && e.canvas.W == w && e.canvas.H == h {
		return true
	}
	bitmap, pix := newBitmap(e.dc, w, h)
	if bitmap == 0 {
		return false
	}
	procSelectObject.Call(e.dc, bitmap)
	if e.bitmap != 0 {
		procDeleteObject.Call(e.bitmap)
	}
	e.bitmap, e.canvas = bitmap, canvasOver(w, h, pix)
	return true
}

func (e *edgeWindow) draw() {
	c := e.canvas
	v := &view{words: i18n.Current(), theme: currentTheme(), letters: e.letters, scale: e.scale}
	c.clear(v.theme.Float)
	c.fill(box{0, 0, c.W, c.H}, 0, v.theme.Accent.faded(0.1))
	if !e.over {
		return
	}
	icon, side := v.px(42), v.px(18)
	v.drawBadge(c, box{side, (c.H - icon) / 2, icon, icon}, glyphSend, v.theme.Accent)
	f, line := v.face(15, true), v.px(22)
	text := box{side + icon + v.px(14), 0, c.W - 2*side - icon - v.px(14), line}
	parts := lines(v.letters, fmt.Sprintf(v.words.DropHere, e.now.Label), f, text.W)
	parts = parts[:min(len(parts), 2)]
	text.Y = (c.H - len(parts)*line) / 2
	for _, s := range parts {
		c.write(v.letters, s, f, text, v.theme.Text, left)
		text.Y += line
	}
}
