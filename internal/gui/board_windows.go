//go:build windows

package gui

import (
	"strings"
	"unsafe"

	"github.com/marcelo-roman/pointerdeck/internal/setup"
	"golang.org/x/sys/windows"
)

var (
	lineColor     = rgb(205, 205, 200)
	boxColor      = rgb(255, 255, 255)
	edgeColor     = rgb(150, 150, 145)
	selfColor     = rgb(228, 242, 233)
	selfEdgeColor = rgb(47, 111, 78)
	textColor     = rgb(30, 30, 28)
	targetColor   = rgb(238, 246, 241)
)

func (j *window) cell(x, y int) rect {
	w := (j.grade.Right - j.grade.Left) / setup.Cols
	h := (j.grade.Bottom - j.grade.Top) / setup.Rows
	gap := j.px(5)
	l := j.grade.Left + int32(x)*w
	t := j.grade.Top + int32(y)*h
	return rect{l + gap, t + gap, l + w - gap, t + h - gap}
}

func (j *window) whereIs(p point) (int, int, bool) {
	if p.X < j.grade.Left || p.X >= j.grade.Right || p.Y < j.grade.Top || p.Y >= j.grade.Bottom {
		return 0, 0, false
	}
	w := (j.grade.Right - j.grade.Left) / setup.Cols
	h := (j.grade.Bottom - j.grade.Top) / setup.Rows
	return int((p.X - j.grade.Left) / w), int((p.Y - j.grade.Top) / h), true
}

func (j *window) paint() {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(uintptr(j.hwnd), uintptr(unsafe.Pointer(&ps)))
	defer procEndPaint.Call(uintptr(j.hwnd), uintptr(unsafe.Pointer(&ps)))
	dc := windows.Handle(hdc)
	procSetBkMode.Call(hdc, transparent)

	if !j.st.Server() {
		if len(j.clientScreens) == 0 {
			j.text(dc, rect{j.grade.Left, j.grade.Top, j.grade.Right, j.grade.Top + j.px(40)},
				"The arrangement shows up here as soon as a server is found.")
			return
		}
		for _, s := range j.clientScreens {
			c := j.cell(s.X, s.Y)
			edge, background := edgeColor, boxColor
			if s.Name == j.st.Name {
				edge, background = selfEdgeColor, selfColor
			}
			j.box(dc, c, edge, background, 2)
			j.text(dc, c, s.Name)
		}
		return
	}

	targetX, targetY, over := -1, -1, false
	if j.dragging != "" {
		if x, y, ok := j.whereIs(j.cursor); ok {
			targetX, targetY, over = x, y, true
		}
	}

	for y := 0; y < setup.Rows; y++ {
		for x := 0; x < setup.Cols; x++ {
			c := j.cell(x, y)
			fills := boxColor
			if over && x == targetX && y == targetY {
				fills = targetColor
			}
			j.box(dc, c, lineColor, fills, 1)
		}
	}

	present := map[string]bool{}
	for _, n := range Connected() {
		present[n] = true
	}
	for _, s := range j.st.Screens {
		if s.Name == j.dragging {
			continue
		}
		c := j.cell(s.X, s.Y)
		edge, background, width := edgeColor, boxColor, int32(2)
		label := s.Name
		if s.Name == j.st.Name {
			edge, background = selfEdgeColor, selfColor
		}
		if len(present) > 0 && !present[s.Name] {

			edge, background, width = lineColor, boxColor, 1
			label = s.Name + "\n(offline)"
		}
		j.box(dc, c, edge, background, width)
		j.text(dc, c, label)
	}

	if j.dragging != "" {
		w := (j.grade.Right-j.grade.Left)/setup.Cols - j.px(10)
		h := (j.grade.Bottom-j.grade.Top)/setup.Rows - j.px(10)
		c := rect{j.cursor.X - w/2, j.cursor.Y - h/2, j.cursor.X + w/2, j.cursor.Y + h/2}
		j.box(dc, c, selfEdgeColor, selfColor, 2)
		j.text(dc, c, j.dragging)
	}
}

func (j *window) box(dc windows.Handle, r rect, edge, background uintptr, width int32) {
	pen, _, _ := procCreatePen.Call(psSolid, uintptr(j.px(int(width))), edge)
	brush, _, _ := procCreateSolidBrush.Call(background)
	oldPen, _, _ := procSelectObject.Call(uintptr(dc), pen)
	oldBrush, _, _ := procSelectObject.Call(uintptr(dc), brush)
	radius := uintptr(j.px(10))
	procRoundRect.Call(uintptr(dc), uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom), radius, radius)
	procSelectObject.Call(uintptr(dc), oldPen)
	procSelectObject.Call(uintptr(dc), oldBrush)
	procDeleteObject.Call(pen)
	procDeleteObject.Call(brush)
}

func (j *window) text(dc windows.Handle, r rect, s string) {
	old, _, _ := procSelectObject.Call(uintptr(dc), uintptr(j.font))
	procSetTextColor.Call(uintptr(dc), textColor)
	box := r
	format := uintptr(dtCenter | dtVCenter | dtSingleLine)
	if strings.Contains(s, "\n") {
		format = dtCenter | dtWordBreak
	}
	procDrawText.Call(uintptr(dc),
		uintptr(unsafe.Pointer(utf16(s))), ^uintptr(0),
		uintptr(unsafe.Pointer(&box)), format)
	procSelectObject.Call(uintptr(dc), old)
}

func (j *window) take(p point) {
	if !j.st.Server() {
		return
	}
	x, y, ok := j.whereIs(p)
	if !ok {
		return
	}
	screen := j.st.At(x, y)
	if screen == nil {
		return
	}
	j.dragging = screen.Name
	j.cursor = p
	procSetCapture.Call(uintptr(j.hwnd))
	procInvalidateRect.Call(uintptr(j.hwnd), 0, 0)
}

func (j *window) release(p point) {
	if j.dragging == "" {
		return
	}
	procReleaseCapture.Call()
	changed := false
	if x, y, ok := j.whereIs(p); ok {
		j.st.Move(j.dragging, x, y)
		changed = true
	}
	j.dragging = ""
	procInvalidateRect.Call(uintptr(j.hwnd), 0, 1)
	if changed {
		j.persist()
	}
}
