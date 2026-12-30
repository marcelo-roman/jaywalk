package gui

import (
	"math"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

func (w *window) newField(b *button, h hot) {
	style := uintptr(wsChild | wsVisible | wsTabStop | wsClipSiblings | esAutoHScroll)
	if h.Secret {
		style |= esPassword
	}
	b.hwnd, _, _ = procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(utf16("EDIT"))), 0, style,
		uintptr(b.box.X), uintptr(b.box.Y), uintptr(b.box.W), uintptr(b.box.H), w.hwnd, uintptr(b.id), w.inst, 0)
	if w.fieldFont == 0 {
		w.fieldFont, _, _ = procCreateFont.Call(uintptr(-int32(math.Round(14*w.view.scale))), 0, 0, 0, fwNormal, 0, 0, 0,
			defaultCharSet, 0, 0, 5, 0, uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	}
	procSendMessage.Call(b.hwnd, wmSetFont, w.fieldFont, 1)
	procSendMessage.Call(b.hwnd, emSetCueBanner, 1, uintptr(unsafe.Pointer(utf16(h.Name))))
	if h.ID == idAddressField && !w.view.state.Discovers() {
		w.setText(b, w.view.state.Connect)
	}
	if h.Text != "" {
		w.setText(b, h.Text)
	}
}

func (w *window) renewFields() {
	if w.fieldFont != 0 {
		procDeleteObject.Call(w.fieldFont)
		w.fieldFont = 0
	}
	for id, b := range w.buttons {
		if b.edit {
			delete(w.buttons, id)
			procDestroyWindow.Call(b.hwnd)
		}
	}
	w.order = nil
}

func (w *window) textOf(id string) string {
	b := w.buttons[id]
	if b == nil {
		return ""
	}
	var buf [512]uint16
	procGetWindowText.Call(b.hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return strings.TrimSpace(windows.UTF16ToString(buf[:]))
}

func (w *window) setText(b *button, text string) {
	if b != nil {
		procSetWindowText.Call(b.hwnd, uintptr(unsafe.Pointer(utf16(text))))
	}
}

func bgr(c colour) uintptr {
	_, r, g, b := c.channels()
	return uintptr(b<<16 | g<<8 | r)
}

func (w *window) colorField(dc uintptr) uintptr {
	t := w.view.theme
	if w.brush == 0 || w.brushOf != t.Field {
		if w.brush != 0 {
			procDeleteObject.Call(w.brush)
		}
		w.brush, _, _ = procCreateSolidBrush.Call(bgr(t.Field))
		w.brushOf = t.Field
	}
	alpha, _, _, _ := t.Text.channels()
	procSetTextColor.Call(dc, bgr(mix(t.Field, t.Text|0xFF000000, float64(alpha)/255)))
	procSetBkColor.Call(dc, bgr(t.Field))
	return w.brush
}
