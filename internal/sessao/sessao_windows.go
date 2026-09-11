//go:build windows

// Package sessao lanca um processo dentro da sessao em que a pessoa esta
// sentada, a partir de um servico que vive fora dela.
//
// O Windows separa a sessao 0, onde os servicos rodam, da sessao da pessoa.
// Nada que rode na sessao 0 alcanca o teclado, o mouse ou a tela de quem esta
// usando a maquina. Para chegar la, o servico duplica o proprio token, troca a
// sessao dele, e cria o processo com esse token.
package sessao

import (
	"fmt"
	"os"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32                       = windows.NewLazySystemDLL("kernel32.dll")
	procWTSGetActiveConsoleSession = kernel32.NewProc("WTSGetActiveConsoleSessionId")
)

// SemSessao e o que o Windows devolve quando ninguem esta no console.
const SemSessao = 0xFFFFFFFF

// Ativa diz qual sessao esta no console agora. Ela muda quando alguem troca de
// usuario, e continua a mesma quando a tela e bloqueada.
func Ativa() uint32 {
	r, _, _ := procWTSGetActiveConsoleSession.Call()
	return uint32(r)
}

// Lancar cria um processo na sessao pedida, com o token deste servico. O
// desktop e o nome da area de trabalho: "Default" e a normal, "Winlogon" e a
// da tela de bloqueio.
func Lancar(exe string, args []string, sessao uint32, desktop string) (uint32, error) {
	meu, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return 0, fmt.Errorf("abrindo o próprio token: %w", err)
	}
	defer meu.Close()

	var copia windows.Token
	if err := windows.DuplicateTokenEx(meu, windows.MAXIMUM_ALLOWED, nil,
		windows.SecurityIdentification, windows.TokenPrimary, &copia); err != nil {
		return 0, fmt.Errorf("duplicando o token: %w", err)
	}
	defer copia.Close()

	if err := windows.SetTokenInformation(copia, windows.TokenSessionId,
		(*byte)(unsafe.Pointer(&sessao)), uint32(unsafe.Sizeof(sessao))); err != nil {
		return 0, fmt.Errorf("mudando a sessão do token: %w", err)
	}

	linha := windows.EscapeArg(exe)
	for _, a := range args {
		linha += " " + windows.EscapeArg(a)
	}

	si := windows.StartupInfo{
		Cb:      uint32(unsafe.Sizeof(windows.StartupInfo{})),
		Desktop: windows.StringToUTF16Ptr(`winsta0\` + desktop),
	}
	var pi windows.ProcessInformation
	const criarSemJanela = 0x08000000 | 0x00000400 // CREATE_NO_WINDOW | CREATE_UNICODE_ENVIRONMENT

	dir := exe
	if i := strings.LastIndexAny(dir, `\/`); i > 0 {
		dir = dir[:i]
	}
	if err := windows.CreateProcessAsUser(copia,
		windows.StringToUTF16Ptr(exe),
		windows.StringToUTF16Ptr(linha),
		nil, nil, false, criarSemJanela, nil,
		windows.StringToUTF16Ptr(dir), &si, &pi); err != nil {
		return 0, fmt.Errorf("criando o processo na sessão %d: %w", sessao, err)
	}
	windows.CloseHandle(pi.Thread)
	windows.CloseHandle(pi.Process)
	return pi.ProcessId, nil
}

// Vivo diz se um processo ainda existe.
func Vivo(pid uint32) bool {
	if pid == 0 {
		return false
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var codigo uint32
	if err := windows.GetExitCodeProcess(h, &codigo); err != nil {
		return false
	}
	const aindaAtivo = 259
	return codigo == aindaAtivo
}

// Matar encerra um processo lancado antes.
func Matar(pid uint32) {
	if pid == 0 {
		return
	}
	h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, pid)
	if err != nil {
		return
	}
	defer windows.CloseHandle(h)
	windows.TerminateProcess(h, 0)
}

// Eu devolve o caminho deste executavel.
func Eu() string {
	p, err := os.Executable()
	if err != nil {
		return ""
	}
	return p
}
