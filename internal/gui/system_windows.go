package gui

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/edition"
	"github.com/marcelo-roman/jaywalk/internal/platform"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	runKey   = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValue = "jaywalk"
	site     = "https://github.com/marcelo-roman/jaywalk"
)

func readFacts() facts {
	f := facts{Autostart: StartsWithSystem(), Packaged: edition.Packaged(), Address: address(), Version: strings.TrimPrefix(Version, "v")}
	if host, err := os.Hostname(); err == nil {
		f.Host = strings.ToLower(host)
	}
	f.Downloads, _ = windows.KnownFolderPath(windows.FOLDERID_Downloads, 0)
	for _, id := range platform.Keyboards() {
		f.Keyboards = append(f.Keyboards, keyboard{ID: id, Name: platform.KeyboardName(id)})
	}
	return f
}

func animates() bool {
	on := int32(1)
	procSystemParametersInfo.Call(spiGetAnimation, 0, uintptr(unsafe.Pointer(&on)), 0)
	return on != 0
}

func address() string {
	c, err := net.Dial("udp4", "192.0.2.1:9")
	if err != nil {
		return ""
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).IP.String()
}

func StartsWithSystem() bool {
	if edition.Packaged() {
		on, _ := edition.Starts()
		return on
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(runValue)
	return err == nil
}

var errRefused = errors.New("it is kept off by Windows")

func startWithWindows(on bool) error {
	if edition.Packaged() {
		now, err := edition.Start(on)
		if err == nil && now != on {
			return errRefused
		}
		return err
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		return k.DeleteValue(runValue)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return k.SetStringValue(runValue, fmt.Sprintf(`"%s" -background`, exe))
}

func openSettings(path string) error {
	if path == "" {
		path = config.Find()
	}
	dir, err := filepath.Abs(filepath.Dir(config.Expand(path)))
	if err != nil {
		return err
	}
	return openAnything(dir)
}

func openReceived(folder string) {
	if folder = config.Expand(folder); folder == "" {
		folder, _ = windows.KnownFolderPath(windows.FOLDERID_Downloads, 0)
	}
	openAnything(folder)
}

func openAnything(target string) error {
	return windows.ShellExecute(0, utf16("open"), utf16(target), nil, nil, windows.SW_SHOWNORMAL)
}

func secretOf(path string) (string, error) {
	cfg, err := config.Load(path)
	if err != nil {
		return "", err
	}
	b, err := cfg.ResolveSecret()
	return string(b), err
}

func copyText(owner windows.Handle, text string, private bool) error {
	if r, _, err := procOpenClipboard.Call(uintptr(owner)); r == 0 {
		return err
	}
	defer procCloseClipboard.Call()
	procEmptyClipboard.Call()
	if err := putOnClipboard(cfUnicodeText, windows.StringToUTF16(text)); err != nil {
		return err
	}
	if private {
		format, _, _ := procRegisterClipboardFormat.Call(uintptr(unsafe.Pointer(utf16("ExcludeClipboardContentFromMonitorProcessing"))))
		return putOnClipboard(format, []uint16{0})
	}
	return nil
}

func putOnClipboard(format uintptr, data []uint16) error {
	memory, _, err := procGlobalAlloc.Call(gmemMoveable, uintptr(len(data)*2))
	if memory == 0 {
		return err
	}
	at, _, err := procGlobalLock.Call(memory)
	if at == 0 {
		return err
	}
	procMoveMemory.Call(at, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)*2))
	procGlobalUnlock.Call(memory)
	if r, _, err := procSetClipboardData.Call(format, memory); r == 0 {
		return err
	}
	return nil
}

func currentTheme() theme {
	if t, on := contrastTheme(); on {
		return t
	}
	dark := false
	if k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE); err == nil {
		v, _, err := k.GetIntegerValue("AppsUseLightTheme")
		dark = err == nil && v == 0
		k.Close()
	}
	shade, accent := 4, defaultLightAccent
	if dark {
		shade, accent = 1, defaultDarkAccent
	}
	if k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Explorer\Accent`, registry.QUERY_VALUE); err == nil {
		if p, _, err := k.GetBinaryValue("AccentPalette"); err == nil && len(p) >= 32 {
			accent = opaque(uint32(p[shade*4])<<16 | uint32(p[shade*4+1])<<8 | uint32(p[shade*4+2]))
		}
		k.Close()
	}
	if dark {
		return darkTheme(accent)
	}
	return lightTheme(accent)
}

func contrastTheme() (theme, bool) {
	info := highContrast{}
	info.cbSize = uint32(unsafe.Sizeof(info))
	r, _, _ := procSystemParametersInfo.Call(spiGetHighContrast, uintptr(info.cbSize), uintptr(unsafe.Pointer(&info)), 0)
	if r == 0 || info.dwFlags&hcfOn == 0 {
		return theme{}, false
	}
	system := func(index uintptr) colour {
		c, _, _ := procGetSysColor.Call(index)
		return opaque(uint32(c)&0xFF<<16 | uint32(c)&0xFF00 | uint32(c)>>16&0xFF)
	}
	window, text, accent, onAccent := system(colorWindow), system(colorWindowText), system(colorHighlight), system(colorHighlightText)
	return theme{
		Dark:   true,
		Window: window, Page: window, Card: window, CardStroke: text, Divider: text,
		Text: text, Quiet: text, Hover: accent.faded(0.35), Pressed: accent.faded(0.2),
		Button: window, ButtonHover: accent.faded(0.35), ButtonPressed: accent.faded(0.5), ButtonStroke: text, ButtonLip: text,
		Slot: text.faded(0.08), SwitchStroke: text, Accent: accent, OnAccent: onAccent, Float: window, Field: window, Dot: text.faded(0.2),
	}, true
}

func opaque(rgb uint32) colour { return colour(0xFF000000 | rgb) }

func showInExplorer(path string) error {
	if _, err := os.Stat(path); err != nil {
		return err
	}
	return windows.ShellExecute(0, utf16("open"), utf16("explorer.exe"), utf16(`/select,"`+path+`"`), nil, windows.SW_SHOWNORMAL)
}

func runs(path string) bool {
	extension := filepath.Ext(path)
	if extension == "" {
		return true
	}
	dangerous, _, _ := procAssocIsDangerous.Call(uintptr(unsafe.Pointer(utf16(extension))))
	return dangerous != 0
}
