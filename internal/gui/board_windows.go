//go:build windows

package gui

import (
	"strings"
	"unsafe"

	"flit/internal/setup"
	"golang.org/x/sys/windows"
)

var (
	corLinha   = rgb(205, 205, 200)
	corCaixa   = rgb(255, 255, 255)
	corBorda   = rgb(150, 150, 145)
	corEu      = rgb(228, 242, 233)
	corEuBorda = rgb(47, 111, 78)
	corTexto   = rgb(30, 30, 28)
	corAlvo    = rgb(238, 246, 241)
)

// celula is the square at a place on the board, in window pixels.
func (j *janela) celula(x, y int) rect {
	w := (j.grade.Right - j.grade.Left) / setup.Cols
	h := (j.grade.Bottom - j.grade.Top) / setup.Rows
	gap := j.px(5)
	l := j.grade.Left + int32(x)*w
	t := j.grade.Top + int32(y)*h
	return rect{l + gap, t + gap, l + w - gap, t + h - gap}
}

// ondeEsta reports which square a point falls on.
func (j *janela) ondeEsta(p point) (int, int, bool) {
	if p.X < j.grade.Left || p.X >= j.grade.Right || p.Y < j.grade.Top || p.Y >= j.grade.Bottom {
		return 0, 0, false
	}
	w := (j.grade.Right - j.grade.Left) / setup.Cols
	h := (j.grade.Bottom - j.grade.Top) / setup.Rows
	return int((p.X - j.grade.Left) / w), int((p.Y - j.grade.Top) / h), true
}

func (j *janela) pintar() {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(uintptr(j.hwnd), uintptr(unsafe.Pointer(&ps)))
	defer procEndPaint.Call(uintptr(j.hwnd), uintptr(unsafe.Pointer(&ps)))
	dc := windows.Handle(hdc)
	procSetBkMode.Call(hdc, transparent)

	// O cliente ve o mesmo desenho, mas so de leitura: quem arranja e o
	// servidor, e e ele quem conta como as telas estao.
	if !j.st.Server() {
		if len(j.telasCliente) == 0 {
			j.texto(dc, rect{j.grade.Left, j.grade.Top, j.grade.Right, j.grade.Top + j.px(40)},
				"O arranjo aparece aqui assim que um servidor for encontrado.")
			return
		}
		for _, s := range j.telasCliente {
			c := j.celula(s.X, s.Y)
			borda, fundo := corBorda, corCaixa
			if s.Name == j.st.Name {
				borda, fundo = corEuBorda, corEu
			}
			j.caixa(dc, c, borda, fundo, 2)
			j.texto(dc, c, s.Name)
		}
		return
	}

	alvoX, alvoY, sobre := -1, -1, false
	if j.arrastando != "" {
		if x, y, ok := j.ondeEsta(j.cursor); ok {
			alvoX, alvoY, sobre = x, y, true
		}
	}

	for y := 0; y < setup.Rows; y++ {
		for x := 0; x < setup.Cols; x++ {
			c := j.celula(x, y)
			preenche := corCaixa
			if sobre && x == alvoX && y == alvoY {
				preenche = corAlvo
			}
			j.caixa(dc, c, corLinha, preenche, 1)
		}
	}

	presentes := map[string]bool{}
	for _, n := range Conectadas() {
		presentes[n] = true
	}
	for _, s := range j.st.Screens {
		if s.Name == j.arrastando {
			continue
		}
		c := j.celula(s.X, s.Y)
		borda, fundo, largura := corBorda, corCaixa, int32(2)
		rotulo := s.Name
		if s.Name == j.st.Name {
			borda, fundo = corEuBorda, corEu
		}
		if len(presentes) > 0 && !presentes[s.Name] {
			// Lembrada do arranjo, mas sem ninguem do outro lado agora.
			borda, fundo, largura = corLinha, corCaixa, 1
			rotulo = s.Name + "\n(desligada)"
		}
		j.caixa(dc, c, borda, fundo, largura)
		j.texto(dc, c, rotulo)
	}

	if j.arrastando != "" {
		w := (j.grade.Right-j.grade.Left)/setup.Cols - j.px(10)
		h := (j.grade.Bottom-j.grade.Top)/setup.Rows - j.px(10)
		c := rect{j.cursor.X - w/2, j.cursor.Y - h/2, j.cursor.X + w/2, j.cursor.Y + h/2}
		j.caixa(dc, c, corEuBorda, corEu, 2)
		j.texto(dc, c, j.arrastando)
	}
}

func (j *janela) caixa(dc windows.Handle, r rect, borda, fundo uintptr, largura int32) {
	pen, _, _ := procCreatePen.Call(psSolid, uintptr(j.px(int(largura))), borda)
	brush, _, _ := procCreateSolidBrush.Call(fundo)
	oldPen, _, _ := procSelectObject.Call(uintptr(dc), pen)
	oldBrush, _, _ := procSelectObject.Call(uintptr(dc), brush)
	raio := uintptr(j.px(10))
	procRoundRect.Call(uintptr(dc), uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom), raio, raio)
	procSelectObject.Call(uintptr(dc), oldPen)
	procSelectObject.Call(uintptr(dc), oldBrush)
	procDeleteObject.Call(pen)
	procDeleteObject.Call(brush)
}

func (j *janela) texto(dc windows.Handle, r rect, s string) {
	old, _, _ := procSelectObject.Call(uintptr(dc), uintptr(j.fonte))
	procSetTextColor.Call(uintptr(dc), corTexto)
	caixa := r
	formato := uintptr(dtCenter | dtVCenter | dtSingleLine)
	if strings.Contains(s, "\n") {
		formato = dtCenter | dtWordBreak
	}
	procDrawText.Call(uintptr(dc),
		uintptr(unsafe.Pointer(utf16(s))), ^uintptr(0),
		uintptr(unsafe.Pointer(&caixa)), formato)
	procSelectObject.Call(uintptr(dc), old)
}

func (j *janela) pegar(p point) {
	if !j.st.Server() {
		return
	}
	x, y, ok := j.ondeEsta(p)
	if !ok {
		return
	}
	tela := j.st.At(x, y)
	if tela == nil {
		return
	}
	j.arrastando = tela.Name
	j.cursor = p
	procSetCapture.Call(uintptr(j.hwnd))
	procInvalidateRect.Call(uintptr(j.hwnd), 0, 0)
}

// soltar grava assim que a tela e largada: o arranjo vale na hora, sem
// ninguem ter que confirmar.
func (j *janela) soltar(p point) {
	if j.arrastando == "" {
		return
	}
	procReleaseCapture.Call()
	mudou := false
	if x, y, ok := j.ondeEsta(p); ok {
		j.st.Move(j.arrastando, x, y)
		mudou = true
	}
	j.arrastando = ""
	procInvalidateRect.Call(uintptr(j.hwnd), 0, 1)
	if mudou {
		j.gravar()
	}
}
