package main

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func downloads() string {
	if dir, err := windows.KnownFolderPath(windows.FOLDERID_Downloads, 0); err == nil {
		return dir
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Downloads")
}

func openFolder(path string) {
	verb, _ := windows.UTF16PtrFromString("open")
	target, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return
	}
	windows.ShellExecute(0, verb, target, nil, nil, windows.SW_SHOWNORMAL)
}

func systemVersion() (name, number string) {
	v := windows.RtlGetVersion()
	return "Windows", fmt.Sprintf("%d.%d.%d", v.MajorVersion, v.MinorVersion, v.BuildNumber)
}

func installedByInstaller() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	if _, err = os.Stat(filepath.Join(filepath.Dir(exe), "unins000.exe")); err != nil {
		return false
	}
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Services\`+serviceName, registry.QUERY_VALUE)
	if err != nil {
		return true
	}
	k.Close()
	return false
}
