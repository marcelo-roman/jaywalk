package assist

import (
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const wholePath = 1024

var (
	user32         = windows.NewLazySystemDLL("user32.dll")
	procForeground = user32.NewProc("GetForegroundWindow")
)

func Blocked() (string, bool) {
	front, _, _ := procForeground.Call()
	var id uint32
	if front == 0 {
		return "", false
	}
	windows.GetWindowThreadProcessId(windows.HWND(front), &id)
	theirs, err := levelOf(id)
	if err != nil {
		return "", false
	}
	mine, err := levelIn(windows.GetCurrentProcessToken())
	if err != nil || theirs <= mine {
		return "", false
	}
	path, err := pathOf(id)
	if err != nil {
		return "", false
	}
	name := filepath.Base(path)
	return strings.TrimSuffix(name, filepath.Ext(name)), true
}

func Privileged() bool {
	level, err := levelIn(windows.GetCurrentProcessToken())
	return err == nil && level >= highestLevel
}

func pathOf(id uint32) (string, error) {
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, id)
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(process)
	path := make([]uint16, wholePath)
	size := uint32(len(path))
	if err := windows.QueryFullProcessImageName(process, 0, &path[0], &size); err != nil {
		return "", err
	}
	return windows.UTF16ToString(path), nil
}

func levelOf(id uint32) (uint32, error) {
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, id)
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(process)
	var token windows.Token
	if err := windows.OpenProcessToken(process, windows.TOKEN_QUERY, &token); err != nil {
		return 0, err
	}
	defer token.Close()
	return levelIn(token)
}

func levelIn(token windows.Token) (uint32, error) {
	var size uint32
	windows.GetTokenInformation(token, windows.TokenIntegrityLevel, nil, 0, &size)
	if size == 0 {
		return 0, windows.ERROR_INVALID_PARAMETER
	}
	buffer := make([]byte, size)
	if err := windows.GetTokenInformation(token, windows.TokenIntegrityLevel, &buffer[0], size, &size); err != nil {
		return 0, err
	}
	sid := (*windows.Tokenmandatorylabel)(unsafe.Pointer(&buffer[0])).Label.Sid
	return sid.SubAuthority(uint32(sid.SubAuthorityCount()) - 1), nil
}

func hasUIAccess(token windows.Token) bool {
	var on, size uint32
	err := windows.GetTokenInformation(token, windows.TokenUIAccess, (*byte)(unsafe.Pointer(&on)), uint32(unsafe.Sizeof(on)), &size)
	return err == nil && on != 0
}
