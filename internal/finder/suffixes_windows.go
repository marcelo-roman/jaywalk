package finder

import (
	"slices"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const skipEverythingElse = 0x0001 | 0x0002 | 0x0004 | 0x0008

func suffixes() []string {
	size := uint32(16 << 10)
	for range 4 {
		buf := make([]byte, size)
		first := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
		err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, skipEverythingElse, 0, first, &size)
		if err == windows.ERROR_BUFFER_OVERFLOW {
			continue
		}
		if err != nil {
			return nil
		}
		var out []string
		for a := first; a != nil; a = a.Next {
			s := strings.Trim(windows.UTF16PtrToString(a.DnsSuffix), ".")
			if a.OperStatus == windows.IfOperStatusUp && s != "" && !strings.EqualFold(s, "local") && !slices.Contains(out, s) {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}
