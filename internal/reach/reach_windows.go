package reach

import (
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var procSendARP = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("SendARP")

func open(way Way, address string) error {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	switch way {
	case Desktop:
		return exec.Command(filepath.Join(system, "mstsc.exe"), "/v:"+bracketed(address)).Start()
	case Folders:
		windowsFolder, err := windows.GetWindowsDirectory()
		if err != nil {
			return err
		}
		return exec.Command(filepath.Join(windowsFolder, "explorer.exe"), shared(address)).Start()
	case Terminal:
		cmd := exec.Command(filepath.Join(system, "cmd.exe"))
		cmd.SysProcAttr = &syscall.SysProcAttr{
			CmdLine:       `cmd.exe /k title ` + address + ` & ssh ` + address,
			CreationFlags: windows.CREATE_NEW_CONSOLE,
		}
		return cmd.Start()
	}
	return fmt.Errorf("%q is not a way to reach a machine", way)
}

func Hardware(address string) string {
	ip, err := netip.ParseAddr(address)
	if err != nil || !ip.Is4() || ip.IsLoopback() {
		return ""
	}
	raw := ip.As4()
	var mac [8]byte
	size := uint32(len(mac))
	r, _, _ := procSendARP.Call(uintptr(binary.LittleEndian.Uint32(raw[:])), 0, uintptr(unsafe.Pointer(&mac[0])), uintptr(unsafe.Pointer(&size)))
	if r != 0 || size != 6 {
		return ""
	}
	return net.HardwareAddr(mac[:6]).String()
}
