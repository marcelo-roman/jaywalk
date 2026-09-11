//go:build windows

package platform

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// O gancho de baixo nivel entrega a posicao do cursor, que o Windows ja
// calculou aplicando a curva de aceleracao. Reenviar esse numero e mandar um
// movimento acelerado para uma maquina que vai acelera-lo de novo. Raw Input
// entrega o que o dispositivo relatou, antes de qualquer curva: e o unico jeito
// de cada maquina aplicar a sensibilidade dela uma vez so.

var (
	procRegisterRawInputDevices = user32.NewProc("RegisterRawInputDevices")
	procGetRawInputData         = user32.NewProc("GetRawInputData")
)

const (
	wmInput = 0x00FF

	ridevInputSink = 0x00000100
	ridInput       = 0x10000003
	rimTypeMouse   = 0

	mouseMoveAbsolute = 0x01

	usagePageGeneric = 0x01
	usageMouse       = 0x02
)

type rawInputDevice struct {
	usUsagePage uint16
	usUsage     uint16
	dwFlags     uint32
	hwndTarget  windows.Handle
}

type rawInputHeader struct {
	dwType  uint32
	dwSize  uint32
	hDevice windows.Handle
	wParam  uintptr
}

type rawMouse struct {
	usFlags            uint16
	_                  uint16
	ulButtons          uint32
	ulRawButtons       uint32
	lLastX             int32
	lLastY             int32
	ulExtraInformation uint32
}

type rawInput struct {
	header rawInputHeader
	mouse  rawMouse
}

// ouvirDispositivo asks Windows to send this window what the mouse reported,
// even while another program has the focus.
func ouvirDispositivo(hwnd windows.Handle) bool {
	rid := rawInputDevice{
		usUsagePage: usagePageGeneric,
		usUsage:     usageMouse,
		dwFlags:     ridevInputSink,
		hwndTarget:  hwnd,
	}
	r, _, _ := procRegisterRawInputDevices.Call(
		uintptr(unsafe.Pointer(&rid)), 1, unsafe.Sizeof(rid))
	return r != 0
}

// movimentoCru reads the movement out of a WM_INPUT, and reports whether there
// was any. Absolute reports come from tablets and remote desktops, and those
// carry a place rather than a movement, so they are left to the hook.
func movimentoCru(lParam uintptr) (int32, int32, bool) {
	var dados rawInput
	tamanho := uint32(unsafe.Sizeof(dados))
	r, _, _ := procGetRawInputData.Call(lParam, ridInput,
		uintptr(unsafe.Pointer(&dados)), uintptr(unsafe.Pointer(&tamanho)),
		unsafe.Sizeof(rawInputHeader{}))
	if int32(r) < 0 || dados.header.dwType != rimTypeMouse {
		return 0, 0, false
	}
	if dados.mouse.usFlags&mouseMoveAbsolute != 0 {
		return 0, 0, false
	}
	if dados.mouse.lLastX == 0 && dados.mouse.lLastY == 0 {
		return 0, 0, false
	}
	return dados.mouse.lLastX, dados.mouse.lLastY, true
}
