//go:build windows

package session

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

const None = 0xFFFFFFFF

func Active() uint32 {
	r, _, _ := procWTSGetActiveConsoleSession.Call()
	return uint32(r)
}

func Launch(exe string, args []string, id uint32, desktop string) (uint32, error) {
	mine, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return 0, fmt.Errorf("opening our own token: %w", err)
	}
	defer mine.Close()

	var dup windows.Token
	if err := windows.DuplicateTokenEx(mine, windows.MAXIMUM_ALLOWED, nil,
		windows.SecurityIdentification, windows.TokenPrimary, &dup); err != nil {
		return 0, fmt.Errorf("duplicating the token: %w", err)
	}
	defer dup.Close()

	if err := windows.SetTokenInformation(dup, windows.TokenSessionId,
		(*byte)(unsafe.Pointer(&id)), uint32(unsafe.Sizeof(id))); err != nil {
		return 0, fmt.Errorf("moving the token to another session: %w", err)
	}

	line := windows.EscapeArg(exe)
	for _, a := range args {
		line += " " + windows.EscapeArg(a)
	}

	si := windows.StartupInfo{
		Cb:      uint32(unsafe.Sizeof(windows.StartupInfo{})),
		Desktop: windows.StringToUTF16Ptr(`winsta0\` + desktop),
	}
	var pi windows.ProcessInformation
	const createNoWindow = 0x08000000 | 0x00000400

	dir := exe
	if i := strings.LastIndexAny(dir, `\/`); i > 0 {
		dir = dir[:i]
	}
	if err := windows.CreateProcessAsUser(dup,
		windows.StringToUTF16Ptr(exe),
		windows.StringToUTF16Ptr(line),
		nil, nil, false, createNoWindow, nil,
		windows.StringToUTF16Ptr(dir), &si, &pi); err != nil {
		return 0, fmt.Errorf("creating the process in session %d: %w", id, err)
	}
	windows.CloseHandle(pi.Thread)
	windows.CloseHandle(pi.Process)
	return pi.ProcessId, nil
}

func Alive(pid uint32) bool {
	if pid == 0 {
		return false
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var code uint32
	if err := windows.GetExitCodeProcess(h, &code); err != nil {
		return false
	}
	const stillActive = 259
	return code == stillActive
}

func Kill(pid uint32) {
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

func Self() string {
	p, err := os.Executable()
	if err != nil {
		return ""
	}
	return p
}
