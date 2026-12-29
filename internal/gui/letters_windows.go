package gui

import (
	"math"
	"unsafe"

	"golang.org/x/sys/windows"
)

const over = 4

type writing struct {
	text string
	face face
}

type gdiLetters struct {
	dc, bitmap uintptr
	pix        []uint32
	w, h       int

	fonts map[face]uintptr
	masks map[writing]*mask
}

func newLetters() *gdiLetters {
	dc, _, _ := procCreateCompatibleDC.Call(0)
	procSetBkMode.Call(dc, transparent)
	procSetTextColor.Call(dc, 0xFFFFFF)
	return &gdiLetters{dc: dc, fonts: map[face]uintptr{}, masks: map[writing]*mask{}}
}

func (l *gdiLetters) close() {
	procDeleteDC.Call(l.dc)
	if l.bitmap != 0 {
		procDeleteObject.Call(l.bitmap)
	}
	for _, f := range l.fonts {
		procDeleteObject.Call(f)
	}
}

var fontNames = map[family][]string{
	textFamily:    {"Segoe UI Variable Text", "Segoe UI"},
	displayFamily: {"Segoe UI Variable Display", "Segoe UI"},
	iconFamily:    {"Segoe Fluent Icons", "Segoe MDL2 Assets"},
}

func (l *gdiLetters) font(f face) uintptr {
	if h, ok := l.fonts[f]; ok {
		return h
	}
	weight := uintptr(fwNormal)
	if f.Bold {
		weight = fwSemibold
	}
	var font uintptr
	for _, name := range fontNames[f.Family] {
		if font != 0 {
			procDeleteObject.Call(font)
		}
		font, _, _ = procCreateFont.Call(uintptr(-int32(math.Round(f.Size*over))), 0, 0, 0, weight, 0, 0, 0,
			defaultCharSet, 0, 0, antialiased, 0, uintptr(unsafe.Pointer(utf16(name))))
		procSelectObject.Call(l.dc, font)
		got := make([]uint16, 64)
		procGetTextFace.Call(l.dc, uintptr(len(got)), uintptr(unsafe.Pointer(&got[0])))
		if windows.UTF16ToString(got) == name {
			break
		}
	}
	l.fonts[f] = font
	return font
}

func (l *gdiLetters) measure(s string, f face) (w, h int, text []uint16) {
	text = windows.StringToUTF16(s)
	text = text[:len(text)-1]
	if len(text) == 0 {
		return 0, 0, nil
	}
	procSelectObject.Call(l.dc, l.font(f))
	var size point
	procGetTextExtent.Call(l.dc, uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)), uintptr(unsafe.Pointer(&size)))
	return int(size.X), int(size.Y), text
}

func (l *gdiLetters) size(s string, f face) (int, int) {
	w, h, _ := l.measure(s, f)
	return (w + over - 1) / over, (h + over - 1) / over
}

func (l *gdiLetters) mask(s string, f face) *mask {
	key := writing{s, f}
	if m, ok := l.masks[key]; ok {
		return m
	}
	if len(l.masks) > 800 {
		clear(l.masks)
	}
	w, h, text := l.measure(s, f)
	m := &mask{W: (w + over - 1) / over, H: (h + over - 1) / over}
	l.masks[key] = m
	if len(text) == 0 {
		return m
	}
	l.grow(m.W*over, m.H*over)
	for y := range m.H * over {
		clear(l.pix[y*l.w : y*l.w+m.W*over])
	}
	procSelectObject.Call(l.dc, l.font(f))
	procTextOut.Call(l.dc, 0, 0, uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)))
	procGdiFlush.Call()

	m.Pix = make([]uint8, m.W*m.H)
	for y := range m.H {
		for x := range m.W {
			sum := uint32(0)
			for i := range over {
				row := l.pix[(y*over+i)*l.w+x*over:]
				for j := range over {
					sum += row[j] >> 8 & 0xFF
				}
			}
			m.Pix[y*m.W+x] = uint8(sum / (over * over))
		}
	}
	return m
}

func (l *gdiLetters) grow(w, h int) {
	if w <= l.w && h <= l.h {
		return
	}
	w, h = max(w, l.w), max(h, l.h)
	bitmap, pix := newBitmap(l.dc, w, h)
	if bitmap == 0 {
		return
	}
	procSelectObject.Call(l.dc, bitmap)
	if l.bitmap != 0 {
		procDeleteObject.Call(l.bitmap)
	}
	l.bitmap, l.pix, l.w, l.h = bitmap, pix, w, h
}

func newBitmap(dc uintptr, w, h int) (uintptr, []uint32) {
	info := bitmapInfoHeader{biWidth: int32(w), biHeight: -int32(h), biPlanes: 1, biBitCount: 32}
	info.biSize = uint32(unsafe.Sizeof(info))
	var bits unsafe.Pointer
	bitmap, _, _ := procCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bitmap == 0 {
		return 0, nil
	}
	return bitmap, unsafe.Slice((*uint32)(bits), w*h)
}
