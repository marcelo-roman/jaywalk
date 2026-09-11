//go:build windows

package gui

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"flit/internal/setup"
	"golang.org/x/sys/windows"
)

const (
	wsJanela = 0x00CF0000 // redimensiona e maximiza como qualquer outra

	idEstado = 101 + iota
	idAviso
	idDica
)

const wmAtualizado = wmApp + 1

var (
	abertaMu sync.Mutex
	aberta   *janela
)

// janela mostra o que esta acontecendo e, no servidor, deixa arrastar as telas.
// Nao tem botao: o papel vem do arquivo que estava ao lado do programa, o nome
// vem da maquina, e arrastar ja grava.
type janela struct {
	hwnd   windows.Handle
	path   string
	st     *setup.State
	onSave func()

	estado, aviso, dica windows.Handle
	fonte, fonteTitulo  windows.Handle
	escala              float64
	grade               rect

	arrastando   string
	cursor       point
	telasCliente []setup.Screen
}

func open(ctx context.Context, configPath string, onSave func()) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	abertaMu.Lock()
	if aberta != nil {
		hwnd := aberta.hwnd
		abertaMu.Unlock()
		procSetForeground.Call(uintptr(hwnd))
		return nil
	}
	st, err := setup.Load(configPath)
	if err != nil {
		abertaMu.Unlock()
		return err
	}
	j := &janela{path: configPath, st: st, escala: 1, onSave: onSave}
	aberta = j
	abertaMu.Unlock()
	defer func() {
		abertaMu.Lock()
		aberta = nil
		abertaMu.Unlock()
	}()

	inst, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	cursor, _, _ := procLoadCursor.Call(0, idcArrow)
	fundo, _, _ := procGetSysColorBrush.Call(colorBtnFace)
	classe := utf16("flitConfig")
	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   wndProc,
		hInstance:     windows.Handle(inst),
		hCursor:       windows.Handle(cursor),
		hbrBackground: windows.Handle(fundo),
		lpszClassName: classe,
	}
	procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, err2 := procCreateWindowEx.Call(0,
		uintptr(unsafe.Pointer(classe)),
		uintptr(unsafe.Pointer(utf16(titulo(st)))),
		wsJanela|wsVisible,
		0x80000000, 0x80000000, 760, 600,
		0, 0, inst, 0)
	if hwnd == 0 {
		return fmt.Errorf("não consegui abrir a janela: %w", err2)
	}
	j.hwnd = windows.Handle(hwnd)

	stop := make(chan struct{})
	defer close(stop)
	go func() {
		select {
		case <-ctx.Done():
			procPostMessage.Call(hwnd, wmClose, 0, 0)
		case <-stop:
		}
	}()

	procShowWindow.Call(hwnd, swShow)
	procUpdateWindow.Call(hwnd)

	var m msg
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return nil
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func titulo(st *setup.State) string {
	papel := "cliente"
	if st.Server() {
		papel = "servidor"
	}
	return fmt.Sprintf("flit %s — %s %s", Versao, papel, st.Name)
}

var wndProc = windows.NewCallback(func(hwnd windows.Handle, message uint32, wParam, lParam uintptr) uintptr {
	j := aberta
	if j == nil {
		r, _, _ := procDefWindowProc.Call(uintptr(hwnd), uintptr(message), wParam, lParam)
		return r
	}
	switch message {
	case wmCreate:
		j.hwnd = hwnd
		j.montar()
		return 0
	case wmTimer:
		j.atualizar()
		return 0
	case wmSize:
		j.posicionar()
		procInvalidateRect.Call(uintptr(hwnd), 0, 1)
		return 0
	case wmGetMinMaxInfo:
		mm := (*minMaxInfo)(unsafe.Pointer(lParam))
		mm.ptMinTrackSize = point{int32(620 * j.escala), int32(440 * j.escala)}
		return 0
	case wmPaint:
		j.pintar()
		return 0
	case wmLButtonDown:
		j.pegar(point{loWord(lParam), hiWord(lParam)})
		return 0
	case wmMouseMove:
		if j.arrastando != "" {
			j.cursor = point{loWord(lParam), hiWord(lParam)}
			procInvalidateRect.Call(uintptr(hwnd), 0, 0)
		}
		return 0
	case wmLButtonUp:
		j.soltar(point{loWord(lParam), hiWord(lParam)})
		return 0
	case wmClose:
		procDestroyWindow.Call(uintptr(hwnd))
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(uintptr(hwnd), uintptr(message), wParam, lParam)
	return r
})

func (j *janela) px(v int) int32 { return int32(float64(v) * j.escala) }

func (j *janela) montar() {
	if dpi, _, _ := procGetDpiForWindow.Call(uintptr(j.hwnd)); dpi > 0 {
		j.escala = float64(dpi) / 96
	}
	fonte := func(peso uintptr, tamanho int) windows.Handle {
		h, _, _ := procCreateFont.Call(uintptr(-int32(float64(tamanho)*j.escala)), 0, 0, 0, peso, 0, 0, 0,
			defaultCharSet, 0, 0, 0, 0, uintptr(unsafe.Pointer(utf16("Segoe UI"))))
		return windows.Handle(h)
	}
	j.fonte = fonte(fwNormal, 12)
	j.fonteTitulo = fonte(fwSemibold, 15)

	j.estado = j.controle("STATIC", "", ssLeft, idEstado, j.fonteTitulo)
	j.aviso = j.controle("STATIC", "", ssLeft, idAviso, j.fonte)
	j.dica = j.controle("STATIC", "", ssLeft, idDica, j.fonte)

	var r rect
	procGetWindowRect.Call(uintptr(j.hwnd), uintptr(unsafe.Pointer(&r)))
	procMoveWindow.Call(uintptr(j.hwnd), uintptr(r.Left), uintptr(r.Top),
		uintptr(j.px(760)), uintptr(j.px(600)), 1)

	if j.st.Server() {
		setText(j.dica, "Arraste as telas para a posição em que elas estão na mesa.")
	} else {
		setText(j.dica, "O arranjo é definido no servidor.")
	}
	j.posicionar()
	j.atualizar()
	procSetTimer.Call(uintptr(j.hwnd), 1, 1000, 0)
}

func mesmasTelas(a, b []setup.Screen) bool {
	if len(a) != len(b) {
		return false
	}
	em := func(lista []setup.Screen, t setup.Screen) bool {
		for _, e := range lista {
			if e == t {
				return true
			}
		}
		return false
	}
	for _, t := range a {
		if !em(b, t) {
			return false
		}
	}
	return true
}

func (j *janela) controle(classe, texto string, estilo uintptr, id int, f windows.Handle) windows.Handle {
	hwnd, _, _ := procCreateWindowEx.Call(0,
		uintptr(unsafe.Pointer(utf16(classe))),
		uintptr(unsafe.Pointer(utf16(texto))),
		wsChild|wsVisible|estilo,
		0, 0, 0, 0,
		uintptr(j.hwnd), uintptr(id), 0, 0)
	procSendMessage.Call(hwnd, wmSetFont, uintptr(f), 1)
	return windows.Handle(hwnd)
}

func (j *janela) posicionar() {
	if j.estado == 0 {
		return
	}
	var r rect
	procGetClientRect.Call(uintptr(j.hwnd), uintptr(unsafe.Pointer(&r)))
	W, H := r.Right, r.Bottom
	m := j.px(18)
	poe := func(h windows.Handle, x, y, w, alt int32) {
		procMoveWindow.Call(uintptr(h), uintptr(x), uintptr(y), uintptr(w), uintptr(alt), 1)
	}
	poe(j.estado, m, j.px(16), W-2*m, j.px(24))
	poe(j.aviso, m, j.px(44), W-2*m, j.px(20))
	poe(j.dica, m, H-m-j.px(18), W-2*m, j.px(18))
	j.grade = rect{m, j.px(74), W - m, H - m - j.px(28)}
	if j.grade.Bottom < j.grade.Top+j.px(80) {
		j.grade.Bottom = j.grade.Top + j.px(80)
	}
}

// atualizar mantem a tela contando a verdade sozinha: quem chegou, quem saiu,
// e o que o programa esta fazendo agora.
func (j *janela) atualizar() {
	setText(j.estado, Estado())
	setText(j.aviso, Aviso())

	if !j.st.Server() {
		antes := len(j.telasCliente)
		j.telasCliente = setup.DoTexto(Arranjo(), j.st.Name)
		if len(j.telasCliente) != antes {
			procInvalidateRect.Call(uintptr(j.hwnd), 0, 1)
		}
		return
	}
	if j.arrastando != "" {
		return
	}
	novo, err := setup.Load(j.path)
	if err != nil {
		return
	}
	// O arquivo manda: telas que chegaram aparecem, telas que sairam somem.
	if !mesmasTelas(j.st.Screens, novo.Screens) {
		j.st.Screens = novo.Screens
		procInvalidateRect.Call(uintptr(j.hwnd), 0, 1)
	}
}

// gravar acontece ao largar uma tela: nao ha botao de salvar porque nao ha
// nada a confirmar.
func (j *janela) gravar() {
	if err := setup.Save(j.path, *j.st); err != nil {
		setText(j.aviso, "não consegui gravar: "+err.Error())
		return
	}
	if j.onSave != nil {
		j.onSave()
	}
}

func (j *janela) erro(texto string) {
	procMessageBox.Call(uintptr(j.hwnd),
		uintptr(unsafe.Pointer(utf16(texto))),
		uintptr(unsafe.Pointer(utf16("flit"))), mbIconError)
}
