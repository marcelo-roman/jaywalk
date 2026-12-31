package gui

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"github.com/marcelo-roman/jaywalk/internal/pair"
	"github.com/marcelo-roman/jaywalk/internal/setup"
	"github.com/marcelo-roman/jaywalk/internal/share"
	"golang.org/x/sys/windows"
)

const (
	idAppIcon   = 1
	firstButton = 100

	defaultWidth, defaultHeight = 1000, 700
	leastWidth, leastHeight     = 720, 540

	watchEvery  = 50 * time.Millisecond
	reloadEvery = 20
	lookEvery   = 5 * time.Second
	noteFor     = 4 * time.Second
	errorFor    = 9 * time.Second
	thinkFor    = 600 * time.Millisecond
	loopEvery   = 33
	tourEvery   = 20

	firewallTakes = 2 * time.Second
	checkEvery    = 3 * time.Second
	dragAfter     = 4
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
	edit bool
}

type window struct {
	hwnd uintptr
	inst uintptr
	path string
	app  App

	dated   bool
	last    press
	view    *view
	letters *gdiLetters
	dc      uintptr
	bitmap  uintptr
	canvas  *canvas

	buttons   map[string]*button
	order     []string
	lastID    int
	fieldFont uintptr
	brush     uintptr
	brushOf   colour
	drops     *dropTarget

	recorded  hid.Modifier
	pressedAt point
	grabbedAt int
	tracking  uintptr
	noteEnds  time.Time
	ticks     int
	opened    time.Time
	lookedAt  time.Time
	askedAt   time.Time
	checkedAt time.Time
	told      map[int]bool
	wants     string

	dirty bool
	modal bool
}

func showing() bool { return shown.Load() != nil }

func open(ctx context.Context, configPath string, app App, at Place) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	w, err := prepare(configPath, app, at)
	if err != nil || w == nil {
		return err
	}
	defer w.release()
	procOleInitialize.Call(0)
	defer procOleUninitialize.Call()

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
		wsOverlappedWindow, wherever, wherever, defaultWidth, defaultHeight, 0, 0, w.inst, 0)
	if hwnd == 0 {
		return fmt.Errorf("cannot open the window: %w", err)
	}
	stop := context.AfterFunc(ctx, func() { procPostMessage.Call(hwnd, wmClose, 0, 0) })
	defer stop()
	w.takeDrops()
	app.Viewed(pageNames[w.view.page])

	procShowWindow.Call(hwnd, swShow)
	toFront(hwnd)
	procUpdateWindow.Call(hwnd)
	w.listen()
	return nil
}

func prepare(path string, app App, at Place) (*window, error) {
	opening.Lock()
	defer opening.Unlock()
	if w := shown.Load(); w != nil {
		if minimized, _, _ := procIsIconic.Call(w.hwnd); minimized != 0 {
			procShowWindow.Call(w.hwnd, swRestore)
		}
		toFront(w.hwnd)
		procPostMessage.Call(w.hwnd, wmGoTo, uintptr(at), 0)
		return nil, nil
	}
	st, err := setup.Load(path)
	if err != nil {
		return nil, err
	}
	inst, _, _ := procGetModuleHandle.Call(0)
	dc, _, _ := procCreateCompatibleDC.Call(0)
	w := &window{
		inst: inst, path: path, app: app, opened: time.Now(), told: map[int]bool{},
		letters: newLetters(), dc: dc, buttons: map[string]*button{}, lastID: firstButton,
	}
	w.view = &view{
		words: i18n.Current(), theme: currentTheme(), letters: w.letters, scale: 1,
		state: *st, status: app.Status(), facts: readFacts(),
	}
	w.view.motion.still = !animates()
	w.goTo(at)
	if w.view.welcomes() {
		w.goTo(AtTour)
	}
	for _, t := range w.view.status.Transfers {
		w.told[t.ID] = !t.Ended.IsZero()
	}
	shown.Store(w)
	return w, nil
}

func toFront(hwnd uintptr) {
	procSetForeground.Call(hwnd)
	for _, order := range []uintptr{topmost, notTopmost} {
		procSetWindowPos.Call(hwnd, order, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
	}
}

func (w *window) goTo(at Place) {
	v := w.view
	if at == AtScreens || v.busy() {
		return
	}
	v.open(screensPage)
	w.dirty = true
	switch at {
	case AtSettings:
		v.open(settingsPage)
		return
	case AtDiagnosis:
		v.open(diagnosisPage)
		return
	case AtFiles:
		v.open(filesPage)
		return
	}
	v.startTour()
	w.wants = idTourNext
}

func (w *window) release() {
	shown.Store(nil)
	w.letters.close()
	procDeleteDC.Call(w.dc)
	for _, object := range []uintptr{w.bitmap, w.brush, w.fieldFont} {
		if object != 0 {
			procDeleteObject.Call(object)
		}
	}
}

func (w *window) listen() {
	var m msg
	for {
		for {
			r, _, _ := procPeekMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, pmRemove)
			if r == 0 {
				break
			}
			if m.message == wmQuit {
				return
			}
			w.dispatch(&m)
		}
		motion := &w.view.motion
		hidden, _, _ := procIsIconic.Call(w.hwnd)
		front, _, _ := procGetForegroundWindow.Call()
		loops := motion.loops && front == w.hwnd
		animated := hidden == 0 && (motion.moving || loops)
		if w.dirty || animated {
			w.render()
		}
		switch {
		case hidden == 0 && motion.moving:
			procDwmFlush.Call()
		case hidden == 0 && loops:
			every := uintptr(loopEvery)
			if w.view.touring() {
				every = tourEvery
			}
			procMsgWait.Call(0, 0, 0, every, qsAllInput)
		case !w.dirty:
			procWaitMessage.Call()
		}
	}
}

func (w *window) dispatch(m *msg) {
	key := m.message == wmKeyDown || m.message == wmSysKeyDown || m.message == wmKeyUp || m.message == wmSysKeyUp
	if key && w.view.recording != "" {
		w.record(m.lParam, m.message == wmKeyDown || m.message == wmSysKeyDown)
		return
	}
	if m.message == wmKeyDown && (m.wParam == vkTab || m.wParam >= vkLeft && m.wParam <= vkDown) && !w.view.keyboard {
		w.view.keyboard, w.dirty = true, true
	}
	if m.message == wmKeyDown && (m.wParam == vkPrior || m.wParam == vkNext) {
		way := w.view.body.H * 8 / 10
		if m.wParam == vkPrior {
			way = -way
		}
		w.dirty = w.view.scrollBy(way) || w.dirty
	}
	if r, _, _ := procIsDialogMessage.Call(w.hwnd, uintptr(unsafe.Pointer(m))); r != 0 {
		return
	}
	procTranslateMessage.Call(uintptr(unsafe.Pointer(m)))
	procDispatchMessage.Call(uintptr(unsafe.Pointer(m)))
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
	case wmGoTo:
		w.goTo(Place(wParam))
	case wmTimer:
		w.watch()
	case wmActivate:
		w.dirty = true
		return 0, false
	case wmEnterSizeMove:
		w.modal = true
	case wmExitSizeMove:
		w.modal = false
	case wmSysCommand:
		return 0, wParam&0xFFF0 == keyMenu && lParam == 0
	case wmMouseWheel:
		if w.view.scrollBy(-hiWord(wParam) * w.view.px(64) / 120) {
			w.dirty = true
		}
	case wmCtlColorEdit:
		return w.colorField(wParam), true
	case wmContextMenu:
		w.context(wParam, int32(loWord(lParam)), int32(hiWord(lParam)))
	case wmSettingChange, wmSysColorChange, wmThemeChanged:
		w.view.theme = currentTheme()
		w.view.motion.still = !animates()
		w.colorTitle()
		w.dirty = true
		return 0, false
	case wmDpiChanged:
		w.view.scale = float64(wParam&0xFFFF) / 96
		r := (*rect)(fromSystem(lParam))
		procSetWindowPos.Call(w.hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), swpNoZOrder|swpNoActivate)
		w.renewFields()
		w.dirty = true
	case wmCommand:
		w.command(int(wParam&0xFFFF), int(wParam>>16&0xFFFF))
	case wmMouseMove, wmLButtonDown, wmLButtonDouble, wmLButtonUp:
		w.mouse(w.hwnd, message, loWord(lParam), hiWord(lParam))
	case wmMouseLeave:
		w.leave(w.hwnd)
	case wmCaptureChanged:
		if w.view.pressed != "" {
			w.view.pressed, w.view.drag = "", nil
			w.dirty = true
		}
	case wmClose:
		procDestroyWindow.Call(w.hwnd)
	case wmDestroy:
		procRevokeDragDrop.Call(w.hwnd)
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
	w.bitmap, w.canvas = bitmap, canvasOver(width, height, pix)
	w.render()
}

func (w *window) render() {
	if w.canvas == nil {
		return
	}
	w.dirty = false
	procGdiFlush.Call()
	w.view.draw(w.canvas, time.Since(w.opened).Seconds())
	w.placeButtons()
	dc, _, _ := procGetDC.Call(w.hwnd)
	w.blit(dc, box{0, 0, w.canvas.W, w.canvas.H})
	procReleaseDC.Call(w.hwnd, dc)
}

func (w *window) blit(dc uintptr, b box) {
	for _, field := range w.buttons {
		if field.edit && !field.box.empty() {
			procExcludeClipRect.Call(dc, uintptr(field.box.X), uintptr(field.box.Y), uintptr(field.box.right()), uintptr(field.box.bottom()))
		}
	}
	procBitBlt.Call(dc, uintptr(b.X), uintptr(b.Y), uintptr(b.W), uintptr(b.H), w.dc, uintptr(b.X), uintptr(b.Y), srcCopy)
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
		if b.name != h.Name && !b.edit {
			b.name = h.Name
			procSetWindowText.Call(b.hwnd, uintptr(unsafe.Pointer(utf16(h.Name))))
		}
		if b.box != h.Shown {
			b.box = h.Shown
			flags := uintptr(swpNoZOrder | swpNoActivate | swpNoCopyBits)
			if !b.edit {
				flags |= swpNoRedraw
			}
			procSetWindowPos.Call(b.hwnd, 0, uintptr(b.box.X), uintptr(b.box.Y), uintptr(b.box.W), uintptr(b.box.H), flags)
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
	if b := w.buttons[w.wants]; b != nil {
		w.wants = ""
		procSetFocus.Call(b.hwnd)
		procSendMessage.Call(b.hwnd, emSetSel, 0, ^uintptr(0))
	}
}

func (w *window) newButton(h hot) *button {
	w.lastID++
	b := &button{id: w.lastID, name: h.Name, box: h.Shown, edit: h.Kind == textField}
	if b.edit {
		w.newField(b, h)
		return b
	}
	b.hwnd, _, _ = procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(utf16("BUTTON"))), uintptr(unsafe.Pointer(utf16(h.Name))),
		wsChild|wsVisible|wsTabStop|wsClipSiblings|bsOwnerDraw,
		uintptr(b.box.X), uintptr(b.box.Y), uintptr(b.box.W), uintptr(b.box.H), w.hwnd, uintptr(b.id), w.inst, 0)
	old, _, _ := procSetWindowLongPtr.Call(b.hwnd, ^uintptr(3), buttonProc)
	plainButton.Store(old)
	return b
}

func (w *window) paint() {
	var ps paintStruct
	dc, _, _ := procBeginPaint.Call(w.hwnd, uintptr(unsafe.Pointer(&ps)))
	r := ps.rcPaint
	w.blit(dc, box{int(r.Left), int(r.Top), int(r.Right - r.Left), int(r.Bottom - r.Top)})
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
		w.view.focus, w.dirty = id, true
		if w.view.keyboard {
			w.view.reveal(id)
		}
	case wmKillFocus:
		if w.view.focus == id {
			w.view.focus, w.dirty = "", true
		}
		if w.view.recording != "" {
			w.view.recording, w.dirty = "", true
		}
	case wmGetDlgCode:
		if isScreen && w.view.state.Server {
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
	if !w.view.state.Server {
		return false
	}
	step := map[uintptr]point{vkLeft: {-1, 0}, vkRight: {1, 0}, vkUp: {0, -1}, vkDown: {0, 1}}
	if d, ok := step[code]; ok {
		w.view.chosen, w.dirty = screen, true
		if w.view.step(screen, d.X, d.Y) {
			w.saveDesk()
		}
		return true
	}
	if t := w.view.tile(screen); code == vkDelete && t != nil && !w.view.mine(*t) {
		w.view.chosen = screen
		w.activate(idRemove)
		return true
	}
	if code == vkF2 {
		w.properties(screen, true)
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
		v.keyboard, w.dirty = false, true
		w.pressedAt = point{int32(x), int32(y)}
		if v.overThumb(x, y) {
			v.pressed, w.grabbedAt = idThumb, v.scroll[v.page]
			procSetCapture.Call(w.hwnd)
			return
		}
		h := v.hotAt(x, y)
		if h == nil {
			if !v.busy() {
				v.chosen = ""
			}
			procSetFocus.Call(w.hwnd)
			return
		}
		now := press{h.ID, x, y, time.Now()}
		if now.strays(w.last, v.px(strayWithin)) {
			return
		}
		w.last = now
		if screen, ok := strings.CutPrefix(h.ID, idScreen); ok && message == wmLButtonDouble && v.state.Server {
			w.properties(screen, false)
			return
		}
		v.pressed, v.hover = h.ID, h.ID
		procSetFocus.Call(w.buttons[h.ID].hwnd)
		procSetCapture.Call(w.hwnd)
	case wmLButtonUp:
		id, dragged := v.pressed, v.drag != nil
		v.pressed, w.dirty = "", true
		if dragged && v.drop() {
			w.saveDesk()
		}
		procReleaseCapture.Call()
		if h := v.hotAt(x, y); !dragged && id != "" && h != nil && h.ID == id {
			w.activate(id)
		}
	}
}

func (w *window) point(x, y int) {
	v := w.view
	if v.drag != nil {
		v.pull(x, y)
		w.dirty = true
		return
	}
	if v.pressed == idThumb {
		track, thumb := v.thumb()
		if room := track.H - thumb.H; room > 0 {
			v.scroll[v.page] = w.grabbedAt
			v.scrollBy((y - int(w.pressedAt.Y)) * (v.reach[v.page] - v.body.H) / room)
			w.dirty = true
		}
		return
	}
	if name, ok := strings.CutPrefix(v.pressed, idScreen); ok {
		far := int32(v.px(dragAfter))
		if dx, dy := int32(x)-w.pressedAt.X, int32(y)-w.pressedAt.Y; max(dx, -dx, dy, -dy) > far {
			if v.take(name, int(w.pressedAt.X), int(w.pressedAt.Y)); v.drag != nil {
				v.pull(x, y)
				w.dirty = true
				return
			}
		}
	}
	hover := ""
	if v.pressed == "" && v.overThumb(x, y) {
		hover = idThumb
	} else if h := v.hotAt(x, y); h != nil && (v.pressed == "" || v.pressed == h.ID) {
		hover = h.ID
	}
	if hover != v.hover {
		v.hover, w.dirty = hover, true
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
		w.view.hover, w.dirty = "", true
	}
}

func (w *window) command(id, code int) {
	switch {
	case id == idOK:
		switch w.view.focus {
		case "":
		case idAddressField:
			w.activate(idConnect)
		case idSecretField:
			w.activate(idSaveSecret)
		case idNameField, idReachField, idRemapField:
			w.activate(idSaveProps)
		default:
			w.activate(w.view.focus)
		}
		return
	case id == idCancel && w.view.busy():
		switch {
		case w.view.status.Pairing.Phase != pair.Idle:
			w.app.Dismiss()
		case w.view.leads():
			w.answerLead(false)
		case w.view.touring():
			w.endTour()
		case w.view.offering:
			w.view.offering = false
		default:
			w.view.adding, w.view.removing, w.view.editing = false, "", nil
		}
		w.dirty = true
		return
	case id == idCancel:
		w.view.note, w.dirty = "", true
		if w.view.page != screensPage {
			w.view.open(screensPage)
			return
		}
		w.view.chosen = ""
		return
	}
	for name, b := range w.buttons {
		if b.id != id {
			continue
		}
		switch {
		case !b.edit && code == 0:
			w.activate(name)
		case b.edit && code == enSetFocus:
			w.view.focus, w.dirty = name, true
			if w.view.keyboard {
				w.view.reveal(name)
			}
		case b.edit && code == enKillFocus && w.view.focus == name:
			w.view.focus, w.dirty = "", true
		}
		return
	}
}

func (w *window) tell(text string, bad bool) {
	w.view.note, w.view.noteBad = text, bad
	stays := noteFor
	if bad {
		stays = errorFor
	}
	w.noteEnds, w.dirty = time.Now().Add(stays), true
}

func (w *window) copied(err error) {
	if err != nil {
		w.tell(fmt.Sprintf(w.view.words.CannotCopy, err), true)
		return
	}
	w.tell(w.view.words.Copied, false)
}

func (w *window) watch() {
	v := w.view
	w.ticks++
	if now := w.app.Status(); !reflect.DeepEqual(now, v.status) {
		before, led := v.status.Pairing.Phase, v.status.Leading.Phase
		v.status = now
		w.dirty = true
		w.tellTransfers()
		w.tellPairing(before)
		w.tellLeading(led)
	}
	if v.note != "" && time.Now().After(w.noteEnds) {
		v.note, w.dirty = "", true
	}
	if w.ticks%reloadEvery == 0 && v.drag == nil {
		w.reload()
	}
	open := v.page == connectionPage || v.page == screensPage && v.status.Link == Searching
	if _, on := v.statusText(); on && v.state.InviteOn == "" && !w.dated {
		w.dated = true
		w.save(func(c *config.Config) { setup.StartInvitation(c, time.Now()) })
	}
	if scan := v.status.Scan; v.page == diagnosisPage && !scan.Running && time.Since(scan.At) > scanAgain {
		w.app.Scan()
	}
	if v.page == filesPage && time.Since(w.checkedAt) > checkEvery {
		w.checkedAt = time.Now()
		w.app.CheckFiles()
	}
	searching := open && !v.state.Server && v.state.Discovers()
	if (searching || v.adding) && time.Since(w.lookedAt) > lookEvery {
		w.lookedAt = time.Now()
		w.app.Look()
	}
	if w.dirty || w.modal && v.motion.moving {
		w.render()
	}
}

func (w *window) reload() {
	fresh, err := setup.Load(w.path)
	if err == nil && !reflect.DeepEqual(*fresh, w.view.state) {
		w.view.state, w.dirty = *fresh, true
	}
}

func (w *window) tellPairing(before pair.Phase) {
	v, now := w.view, w.view.status.Pairing
	if now.Phase == before {
		return
	}
	switch now.Phase {
	case pair.Asked, pair.Agreed, pair.Trusting:
		w.askedAt = time.Now()
	case pair.Added, pair.Joined:
		text := v.words.WasAdded
		if now.Phase == pair.Joined {
			text = v.words.JoinedIt
		}
		v.adding = false
		w.endTour()
		w.app.Dismiss()
		w.tell(fmt.Sprintf(text, now.With.Name), false)
		w.reload()
		v.offering = v.offersAdministrator(now.Phase)
	}
}

func (w *window) tellTransfers() {
	v := w.view
	for _, t := range v.status.Transfers {
		if t.Ended.IsZero() || w.told[t.ID] {
			continue
		}
		w.told[t.ID] = true
		switch {
		case errors.Is(t.Err, share.ErrTooBig):
			w.tell(v.words.TooBigToPaste, true)
		case errors.Is(t.Err, share.ErrCancelled):
		case t.Err != nil && !t.Paste:
			w.tell(fmt.Sprintf(v.words.TransferFailed, t.Err), true)
		case t.Err == nil && !t.Paste && t.Incoming:
			w.tell(fmt.Sprintf(v.words.Received, t.From, v.namesOf(t)), false)
		case t.Err == nil && !t.Paste:
			w.tell(fmt.Sprintf(v.words.Sent, t.To, v.namesOf(t)), false)
		}
	}
}
