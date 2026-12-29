package gui

import (
	"context"
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"github.com/marcelo-roman/jaywalk/internal/setup"
	"golang.org/x/sys/windows"
)

const (
	idAppIcon   = 1
	firstButton = 100

	defaultWidth, defaultHeight = 1000, 700
	leastWidth, leastHeight     = 720, 540

	watchEvery = 200 * time.Millisecond
	noteFor    = 4 * time.Second
	dragAfter  = 4
)

var (
	opening sync.Mutex
	shown   atomic.Pointer[window]
)

type button struct {
	hwnd uintptr
	id   int
	name string
	box  box
}

type window struct {
	hwnd   uintptr
	inst   uintptr
	path   string
	onSave func()

	view    *view
	letters *gdiLetters
	dc      uintptr
	bitmap  uintptr
	canvas  *canvas

	buttons map[string]*button
	order   []string
	lastID  int

	pressedAt point
	tracking  uintptr
	noteEnds  time.Time
	ticks     int

	drawing, again bool
}

func open(ctx context.Context, configPath string, onSave func()) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	w, err := prepare(configPath, onSave)
	if err != nil || w == nil {
		return err
	}
	defer w.release()

	class := utf16("jaywalkConfig")
	cursor, _, _ := procLoadCursor.Call(0, idcArrow)
	icon, _, _ := procLoadIcon.Call(w.inst, idAppIcon)
	wc := wndClassEx{
		lpfnWndProc:   windowProc,
		hInstance:     windows.Handle(w.inst),
		hIcon:         windows.Handle(icon),
		hCursor:       windows.Handle(cursor),
		lpszClassName: class,
	}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	const wherever = 0x80000000
	hwnd, _, err := procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(utf16("Jaywalk"))),
		wsOverlappedWindow|wsClipChildren, wherever, wherever, defaultWidth, defaultHeight, 0, 0, w.inst, 0)
	if hwnd == 0 {
		return fmt.Errorf("cannot open the window: %w", err)
	}
	stop := context.AfterFunc(ctx, func() { procPostMessage.Call(hwnd, wmClose, 0, 0) })
	defer stop()

	procShowWindow.Call(hwnd, swShow)
	procSetForeground.Call(hwnd)
	procUpdateWindow.Call(hwnd)
	w.listen()
	return nil
}

func prepare(path string, onSave func()) (*window, error) {
	opening.Lock()
	defer opening.Unlock()
	if w := shown.Load(); w != nil {
		if minimized, _, _ := procIsIconic.Call(w.hwnd); minimized != 0 {
			procShowWindow.Call(w.hwnd, swRestore)
		}
		procSetForeground.Call(w.hwnd)
		return nil, nil
	}
	st, err := setup.Load(path)
	if err != nil {
		return nil, err
	}
	inst, _, _ := procGetModuleHandle.Call(0)
	dc, _, _ := procCreateCompatibleDC.Call(0)
	w := &window{
		inst: inst, path: path, onSave: onSave,
		letters: newLetters(), dc: dc, buttons: map[string]*button{}, lastID: firstButton,
	}
	w.view = &view{
		words: i18n.Current(), theme: currentTheme(), letters: w.letters, scale: 1,
		state: *st, status: Now(), facts: readFacts(path),
	}
	w.followServer()
	shown.Store(w)
	return w, nil
}

func (w *window) release() {
	shown.Store(nil)
	w.letters.close()
	procDeleteDC.Call(w.dc)
	if w.bitmap != 0 {
		procDeleteObject.Call(w.bitmap)
	}
}

func (w *window) listen() {
	var m msg
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		if m.message == wmKeyDown && (m.wParam == vkTab || m.wParam >= vkLeft && m.wParam <= vkDown) && !w.view.keyboard {
			w.view.keyboard = true
			w.render()
		}
		if r, _, _ := procIsDialogMessage.Call(w.hwnd, uintptr(unsafe.Pointer(&m))); r != 0 {
			continue
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

var windowProc, buttonProc uintptr

func init() {
	windowProc = windows.NewCallback(handleWindow)
	buttonProc = windows.NewCallback(handleButtons)
}

func handleWindow(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	if w := shown.Load(); w != nil {
		if w.hwnd == 0 {
			w.hwnd = hwnd
		}
		if hwnd == w.hwnd {
			if r, done := w.handle(message, wParam, lParam); done {
				return r
			}
		}
	}
	r, _, _ := procDefWindowProc.Call(hwnd, uintptr(message), wParam, lParam)
	return r
}

func (w *window) handle(message uint32, wParam, lParam uintptr) (uintptr, bool) {
	switch message {
	case wmCreate:
		w.start()
	case wmSize:
		w.resize(int(lParam&0xFFFF), int(lParam>>16&0xFFFF))
	case wmGetMinMaxInfo:
		least := &(*minMaxInfo)(fromSystem(lParam)).ptMinTrackSize
		least.X, least.Y = int32(w.view.px(leastWidth)), int32(w.view.px(leastHeight))
	case wmEraseBkgnd:
		return 1, true
	case wmPaint:
		w.paint()
	case wmDrawItem:
		w.paintButton((*drawItem)(fromSystem(lParam)))
		return 1, true
	case wmTimer:
		w.watch()
	case wmSettingChange, wmSysColorChange, wmThemeChanged:
		w.view.theme = currentTheme()
		w.colorTitle()
		w.render()
		return 0, false
	case wmDpiChanged:
		w.view.scale = float64(wParam&0xFFFF) / 96
		r := (*rect)(fromSystem(lParam))
		procSetWindowPos.Call(w.hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), swpNoZOrder|swpNoActivate)
		w.render()
	case wmCommand:
		w.command(int(wParam&0xFFFF), int(wParam>>16&0xFFFF))
	case wmMouseMove, wmLButtonDown, wmLButtonDouble, wmLButtonUp:
		w.mouse(w.hwnd, message, loWord(lParam), hiWord(lParam))
	case wmMouseLeave:
		w.leave(w.hwnd)
	case wmCaptureChanged:
		if w.view.pressed != "" {
			w.view.pressed, w.view.drag = "", nil
			w.render()
		}
	case wmClose:
		procDestroyWindow.Call(w.hwnd)
	case wmDestroy:
		procPostQuitMessage.Call(0)
	default:
		return 0, false
	}
	return 0, true
}

func fromSystem(p uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&p)) }

func (w *window) start() {
	if dpi, _, _ := procGetDpiForWindow.Call(w.hwnd); dpi > 0 {
		w.view.scale = float64(dpi) / 96
	}
	w.colorTitle()
	var area rect
	procSystemParametersInfo.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&area)), 0)
	room := box{int(area.Left), int(area.Top), int(area.Right - area.Left), int(area.Bottom - area.Top)}
	at := room.centered(min(w.view.px(defaultWidth), room.W), min(w.view.px(defaultHeight), room.H))
	procSetWindowPos.Call(w.hwnd, 0, uintptr(at.X), uintptr(at.Y), uintptr(at.W), uintptr(at.H), swpNoZOrder|swpNoActivate)
	procSetTimer.Call(w.hwnd, 1, uintptr(watchEvery.Milliseconds()), 0)
}

func (w *window) colorTitle() {
	set := func(attribute uintptr, value uint32) {
		procDwmSetWindowAttribute.Call(w.hwnd, attribute, uintptr(unsafe.Pointer(&value)), 4)
	}
	_, contrast := contrastTheme()
	if contrast {
		set(dwmCaptionColor, dwmDefaultColor)
		return
	}
	dark := uint32(0)
	if w.view.theme.Dark {
		dark = 1
	}
	_, r, g, b := w.view.theme.Window.channels()
	set(dwmDarkTitle, dark)
	set(dwmCaptionColor, b<<16|g<<8|r)
}

func (w *window) resize(width, height int) {
	if width == 0 || height == 0 || w.canvas != nil && w.canvas.W == width && w.canvas.H == height {
		return
	}
	bitmap, pix := newBitmap(w.dc, width, height)
	if bitmap == 0 {
		return
	}
	procSelectObject.Call(w.dc, bitmap)
	if w.bitmap != 0 {
		procDeleteObject.Call(w.bitmap)
	}
	w.bitmap, w.canvas = bitmap, &canvas{W: width, H: height, Pix: pix}
	w.render()
}

func (w *window) render() {
	if w.canvas == nil {
		return
	}
	if w.drawing {
		w.again = true
		return
	}
	w.drawing = true
	defer func() { w.drawing = false }()
	for w.again = true; w.again; {
		w.again = false
		procGdiFlush.Call()
		w.view.draw(w.canvas)
		w.placeButtons()
	}
	procRedrawWindow.Call(w.hwnd, 0, 0, rdwInvalidate|rdwNoErase|rdwAllChildren|rdwUpdateNow)
}

func (w *window) placeButtons() {
	order := make([]string, 0, len(w.view.hots))
	for _, h := range w.view.hots {
		order = append(order, h.ID)
		b := w.buttons[h.ID]
		if b == nil {
			b = w.newButton(h)
			w.buttons[h.ID] = b
		}
		if b.name != h.Name {
			b.name = h.Name
			procSetWindowText.Call(b.hwnd, uintptr(unsafe.Pointer(utf16(h.Name))))
		}
		if b.box != h.Box {
			b.box = h.Box
			procSetWindowPos.Call(b.hwnd, 0, uintptr(h.Box.X), uintptr(h.Box.Y), uintptr(h.Box.W), uintptr(h.Box.H),
				swpNoZOrder|swpNoActivate|swpNoRedraw|swpNoCopyBits)
		}
	}
	for id, b := range w.buttons {
		if slices.Contains(order, id) {
			continue
		}
		delete(w.buttons, id)
		if w.view.focus == id {
			w.view.focus = ""
			procSetFocus.Call(w.hwnd)
		}
		procDestroyWindow.Call(b.hwnd)
	}
	if !slices.Equal(order, w.order) {
		w.order = order
		after := uintptr(0)
		for _, id := range order {
			hwnd := w.buttons[id].hwnd
			procSetWindowPos.Call(hwnd, after, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate|swpNoRedraw)
			after = hwnd
		}
	}
}

func (w *window) newButton(h hot) *button {
	w.lastID++
	b := &button{id: w.lastID, name: h.Name, box: h.Box}
	b.hwnd, _, _ = procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(utf16("BUTTON"))), uintptr(unsafe.Pointer(utf16(h.Name))),
		wsChild|wsVisible|wsTabStop|wsClipSiblings|bsOwnerDraw,
		uintptr(h.Box.X), uintptr(h.Box.Y), uintptr(h.Box.W), uintptr(h.Box.H), w.hwnd, uintptr(b.id), w.inst, 0)
	old, _, _ := procSetWindowLongPtr.Call(b.hwnd, ^uintptr(3), buttonProc)
	plainButton.Store(old)
	return b
}

func (w *window) paint() {
	var ps paintStruct
	dc, _, _ := procBeginPaint.Call(w.hwnd, uintptr(unsafe.Pointer(&ps)))
	r := ps.rcPaint
	procBitBlt.Call(dc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), w.dc, uintptr(r.Left), uintptr(r.Top), srcCopy)
	procEndPaint.Call(w.hwnd, uintptr(unsafe.Pointer(&ps)))
}

func (w *window) paintButton(d *drawItem) {
	if b, _ := w.buttonOf(uintptr(d.hwndItem)); b != nil {
		procBitBlt.Call(uintptr(d.hDC), 0, 0, uintptr(b.box.W), uintptr(b.box.H), w.dc, uintptr(b.box.X), uintptr(b.box.Y), srcCopy)
	}
}

func (w *window) buttonOf(hwnd uintptr) (*button, string) {
	for id, b := range w.buttons {
		if b.hwnd == hwnd {
			return b, id
		}
	}
	return nil, ""
}

var plainButton atomic.Uintptr

func handleButtons(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	if w := shown.Load(); w != nil {
		if r, done := w.handleButton(hwnd, message, wParam, lParam); done {
			return r
		}
	}
	r, _, _ := procCallWindowProc.Call(plainButton.Load(), hwnd, uintptr(message), wParam, lParam)
	return r
}

func (w *window) handleButton(hwnd uintptr, message uint32, wParam, lParam uintptr) (uintptr, bool) {
	b, id := w.buttonOf(hwnd)
	if b == nil {
		return 0, false
	}
	screen, isScreen := strings.CutPrefix(id, idScreen)
	switch message {
	case wmMouseMove, wmLButtonDown, wmLButtonDouble, wmLButtonUp:
		w.mouse(hwnd, message, b.box.X+loWord(lParam), b.box.Y+hiWord(lParam))
		return 0, true
	case wmMouseLeave:
		w.leave(hwnd)
		return 0, true
	case wmEraseBkgnd:
		return 1, true
	case wmSetFocus:
		w.view.focus = id
		w.render()
	case wmKillFocus:
		if w.view.focus == id {
			w.view.focus = ""
			w.render()
		}
	case wmGetDlgCode:
		if isScreen && w.view.state.Server() {
			r, _, _ := procCallWindowProc.Call(plainButton.Load(), hwnd, uintptr(message), wParam, lParam)
			return r | dlgcWantArrows, true
		}
	case wmKeyDown:
		if isScreen && w.key(screen, wParam) {
			return 0, true
		}
	}
	return 0, false
}

func (w *window) key(screen string, code uintptr) bool {
	if !w.view.state.Server() {
		return false
	}
	step := map[uintptr]point{vkLeft: {-1, 0}, vkRight: {1, 0}, vkUp: {0, -1}, vkDown: {0, 1}}
	if d, ok := step[code]; ok {
		if w.view.step(screen, int(d.X), int(d.Y)) {
			w.save()
		}
		w.render()
		return true
	}
	if code == vkDelete && w.buttons[idRemove+screen] != nil {
		w.activate(idRemove + screen)
		return true
	}
	return false
}

func (w *window) mouse(from uintptr, message uint32, x, y int) {
	v := w.view
	switch message {
	case wmMouseMove:
		w.track(from)
		w.point(x, y)
	case wmLButtonDown, wmLButtonDouble:
		h := v.hotAt(x, y)
		v.keyboard = false
		if h == nil {
			w.render()
			return
		}
		v.pressed, v.hover = h.ID, h.ID
		w.pressedAt = point{int32(x), int32(y)}
		procSetFocus.Call(w.buttons[h.ID].hwnd)
		procSetCapture.Call(w.hwnd)
		w.render()
	case wmLButtonUp:
		id, dragged := v.pressed, v.drag != nil
		v.pressed = ""
		if dragged && v.drop() {
			w.save()
		}
		procReleaseCapture.Call()
		w.render()
		if h := v.hotAt(x, y); !dragged && id != "" && h != nil && h.ID == id {
			w.activate(id)
		}
	}
	if v.note != "" && w.noteEnds.IsZero() {
		w.noteEnds = time.Now().Add(noteFor)
	}
}

func (w *window) point(x, y int) {
	v := w.view
	if v.drag != nil {
		v.pull(x, y)
		w.render()
		return
	}
	if name, ok := strings.CutPrefix(v.pressed, idScreen); ok {
		far := int32(v.px(dragAfter))
		if dx, dy := int32(x)-w.pressedAt.X, int32(y)-w.pressedAt.Y; max(dx, -dx, dy, -dy) > far {
			v.take(name, int(w.pressedAt.X), int(w.pressedAt.Y))
			v.pull(x, y)
			w.render()
			return
		}
	}
	hover := ""
	if h := v.hotAt(x, y); h != nil && (v.pressed == "" || v.pressed == h.ID) {
		hover = h.ID
	}
	if hover != v.hover {
		v.hover = hover
		w.render()
	}
}

func (w *window) track(hwnd uintptr) {
	if w.tracking == hwnd {
		return
	}
	w.tracking = hwnd
	t := trackMouse{dwFlags: tmeLeave, hwndTrack: windows.Handle(hwnd)}
	t.cbSize = uint32(unsafe.Sizeof(t))
	procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&t)))
}

func (w *window) leave(hwnd uintptr) {
	if w.tracking != hwnd {
		return
	}
	w.tracking = 0
	if w.view.hover != "" && w.view.pressed == "" {
		w.view.hover = ""
		w.render()
	}
}

func (w *window) command(id, code int) {
	switch {
	case id == idOK:
		if w.view.focus != "" {
			w.activate(w.view.focus)
		}
	case id == idCancel:
		w.view.note = ""
		w.render()
	case code == 0:
		for name, b := range w.buttons {
			if b.id == id {
				w.activate(name)
				return
			}
		}
	}
}

func (w *window) activate(id string) {
	v := w.view
	if n, ok := strings.CutPrefix(id, idPages); ok {
		v.page = page(n[0] - '0')
		v.facts = readFacts(w.path)
		w.render()
		return
	}
	if name, ok := strings.CutPrefix(id, idRemove); ok {
		v.remove(name)
		w.save()
		w.render()
		return
	}
	switch id {
	case idCopyAddress:
		w.copied(copyText(windows.Handle(w.hwnd), v.facts.Address, false))
	case idCopySecret:
		secret, err := secretOf(w.path)
		if err == nil {
			err = copyText(windows.Handle(w.hwnd), secret, true)
		}
		w.copied(err)
	case idAutostart:
		if err := startWithWindows(!v.facts.Autostart); err != nil {
			w.tell(fmt.Sprintf(v.words.CannotChange, err), true)
		}
		v.facts = readFacts(w.path)
		w.render()
	case idFolder:
		openFolder(w.path)
	case idSite:
		openSite()
	}
}

func (w *window) copied(err error) {
	if err != nil {
		w.tell(fmt.Sprintf(w.view.words.CannotCopy, err), true)
		return
	}
	w.tell(w.view.words.Copied, false)
}

func (w *window) tell(text string, bad bool) {
	w.view.say(text, bad)
	w.noteEnds = time.Now().Add(noteFor)
	w.render()
}

func (w *window) save() {
	if err := setup.Save(w.path, w.view.state); err != nil {
		w.tell(fmt.Sprintf(w.view.words.CannotSave, err), true)
		return
	}
	if w.onSave != nil {
		w.onSave()
	}
}

func (w *window) watch() {
	v := w.view
	w.ticks++
	changed := false
	if now := Now(); !reflect.DeepEqual(now, v.status) {
		v.status = now
		changed = true
		w.followServer()
	}
	if v.note != "" {
		if w.noteEnds.IsZero() {
			w.noteEnds = time.Now().Add(noteFor)
		} else if time.Now().After(w.noteEnds) {
			v.note, w.noteEnds, changed = "", time.Time{}, true
		}
	}
	if v.state.Server() && v.drag == nil && w.ticks%5 == 0 {
		if fresh, err := setup.Load(w.path); err == nil && !setup.SameArrangement(fresh.Screens, v.state.Screens) {
			v.state.Screens = fresh.Screens
			changed = true
		}
	}
	if changed {
		w.render()
	}
}

func (w *window) followServer() {
	if v := w.view; !v.state.Server() {
		v.state.Screens = setup.OfText(v.status.Arrangement, v.state.Name)
	}
}
