//go:build windows

package platform

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// O Windows tem mais de uma area de trabalho por sessao: a normal, chamada
// Default, e a segura, chamada Winlogon, que aparece na tela de bloqueio e no
// UAC. Injetar so chega na area de trabalho a que a *thread* esta ligada, e
// nenhum processo comum pode se ligar a segura. Um processo do sistema pode,
// desde que refaca a ligacao toda vez que ela troca.

var (
	procOpenInputDesktop = user32.NewProc("OpenInputDesktop")
	procSetThreadDesktop = user32.NewProc("SetThreadDesktop")
	procCloseDesktop     = user32.NewProc("CloseDesktop")
	procGetThreadDesktop = user32.NewProc("GetThreadDesktop")
	procGetUserObjectInf = user32.NewProc("GetUserObjectInformationW")
	procGetCurrentThread = kernel32.NewProc("GetCurrentThreadId")
)

const (
	uoiName            = 2
	desktopAllAccess   = 0x000F01FF
	dfAllowOtherAccess = 0x0001
)

// desktopDeEntrada abre a area de trabalho que esta recebendo o teclado e o
// mouse agora, seja ela qual for.
func desktopDeEntrada() (windows.Handle, string) {
	h, _, _ := procOpenInputDesktop.Call(dfAllowOtherAccess, 0, desktopAllAccess)
	if h == 0 {
		return 0, ""
	}
	return windows.Handle(h), nomeDoDesktop(windows.Handle(h))
}

func nomeDoDesktop(h windows.Handle) string {
	var buf [256]uint16
	var precisa uint32
	procGetUserObjectInf.Call(uintptr(h), uoiName,
		uintptr(unsafe.Pointer(&buf[0])), unsafe.Sizeof(buf), uintptr(unsafe.Pointer(&precisa)))
	return windows.UTF16ToString(buf[:])
}

// desktopDaThread diz a qual area de trabalho esta thread esta ligada.
func desktopDaThread() string {
	id, _, _ := procGetCurrentThread.Call()
	h, _, _ := procGetThreadDesktop.Call(id)
	if h == 0 {
		return ""
	}
	return nomeDoDesktop(windows.Handle(h))
}

// seguirEntrada liga esta thread a area de trabalho que recebe entrada agora,
// se ela ja nao for a mesma. Devolve o nome dela e se houve troca.
//
// Sem privilegio de sistema isto falha em silencio na area segura, e e por isso
// que a tela de bloqueio so funciona com o servico instalado.
func seguirEntrada(atual string) (string, bool) {
	h, nome := desktopDeEntrada()
	if h == 0 || nome == "" || nome == atual {
		if h != 0 {
			procCloseDesktop.Call(uintptr(h))
		}
		return atual, false
	}
	if r, _, _ := procSetThreadDesktop.Call(uintptr(h)); r == 0 {
		procCloseDesktop.Call(uintptr(h))
		return atual, false
	}
	// A antiga fica sem ninguem: o handle novo e quem manda desta thread em
	// diante, e fechar o antigo aqui derrubaria a ligacao recem feita.
	return nome, true
}
