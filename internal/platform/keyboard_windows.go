package platform

import (
	"fmt"
	"strconv"
	"sync"
	"unicode"
	"unicode/utf16"
	"unsafe"

	"github.com/marcelo-roman/jaywalk/internal/hid"
	"golang.org/x/sys/windows/registry"
)

var (
	procToUnicodeEx        = user32.NewProc("ToUnicodeEx")
	procMapVirtualKeyEx    = user32.NewProc("MapVirtualKeyExW")
	procVkKeyScanEx        = user32.NewProc("VkKeyScanExW")
	procGetKeyboardLayout  = user32.NewProc("GetKeyboardLayout")
	procGetKeyState        = user32.NewProc("GetKeyState")
	procGetForeground      = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadPid = user32.NewProc("GetWindowThreadProcessId")
	procGetKeyboardList    = user32.NewProc("GetKeyboardLayoutList")
	procLockWorkStation    = user32.NewProc("LockWorkStation")
)

const (
	vkShift, vkControl, vkMenu    = 0x10, 0x11, 0x12
	vkCapital, vkNumLock          = 0x14, 0x90
	vkScroll                      = 0x91
	vkLShift, vkLControl, vkRMenu = 0xA0, 0xA2, 0xA5
	vkNothing                     = 0xE8

	scanToKeyEx  = 3
	keyToScanEx  = 4
	leaveNoTrace = 4
)

type press struct {
	key, scan uintptr
	state     [256]byte
}

type typing struct{ dead *press }

func layoutInUse() uintptr {
	thread := uintptr(0)
	if front, _, _ := procGetForeground.Call(); front != 0 {
		thread, _, _ = procGetWindowThreadPid.Call(front, 0)
	}
	layout, _, _ := procGetKeyboardLayout.Call(thread)
	return layout
}

func pressOf(u hid.Usage, layout uintptr) (*press, bool) {
	sc, ok := hid.ToScanCode(u)
	if !ok || hid.IsModifier(u) {
		return nil, false
	}
	scan := uintptr(sc.Code)
	if sc.Extended {
		scan |= 0xE000
	}
	key, _, _ := procMapVirtualKeyEx.Call(scan, scanToKeyEx, layout)
	if key == 0 {
		return nil, false
	}
	return &press{key: key, scan: uintptr(sc.Code)}, true
}

func (p *press) hold(keys ...int) {
	for _, k := range keys {
		p.state[k] = 0x80
	}
}

func (p *press) text(layout, flags uintptr) (string, bool) {
	var buf [16]uint16
	r, _, _ := procToUnicodeEx.Call(p.key, p.scan, uintptr(unsafe.Pointer(&p.state[0])), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), flags, layout)
	n := int32(r)
	if n == 0 {
		return "", false
	}
	text := string(utf16.Decode(buf[:min(max(n, -n), int32(len(buf)))]))
	for _, c := range text {
		if unicode.IsControl(c) {
			return "", false
		}
	}
	return text, n < 0
}

func (t *typing) text(layout uintptr, u hid.Usage, mods hid.Modifier) (string, bool) {
	p, ok := pressOf(u, layout)
	if !ok {
		return "", false
	}
	shortcut := mods&(hid.ModCtrl|hid.ModLeftAlt|hid.ModMeta) != 0
	if mods&hid.ModShift != 0 && !shortcut {
		p.hold(vkShift, vkLShift)
	}
	if mods&hid.ModRightAlt != 0 && !shortcut {
		with := *p
		with.hold(vkControl, vkLControl, vkMenu, vkRMenu)
		if text, _ := with.text(layout, leaveNoTrace); text == "" {
			return "", false
		}
		p = &with
	}
	before := t.dead
	t.dead = nil
	if before == nil || shortcut {
		text, dead := p.text(layout, leaveNoTrace)
		if dead && !shortcut {
			t.dead = p
		}
		return text, dead
	}
	before.text(layout, 0)
	text, dead := p.text(layout, 0)
	for range 3 {
		if dead {
			_, dead = p.text(layout, 0)
		}
	}
	return text, false
}

func (i *winInjector) Keyboard() string { return Keyboard() }

func Keyboard() string { return fmt.Sprintf("%08X", uint32(layoutInUse())) }

func layoutOf(id string) uintptr {
	n, err := strconv.ParseUint(id, 16, 32)
	if err != nil {
		return 0
	}
	return uintptr(int64(int32(uint32(n))))
}

func (c *winCapture) ReadAs(layout string) { c.reads.Store(layoutOf(layout)) }

func (c *winCapture) layout() uintptr {
	if chosen := c.reads.Load(); chosen != 0 {
		return chosen
	}
	return layoutInUse()
}

func Keyboards() []string {
	var all [32]uintptr
	n, _, _ := procGetKeyboardList.Call(uintptr(len(all)), uintptr(unsafe.Pointer(&all[0])))
	var out []string
	for _, layout := range all[:min(int(n), len(all))] {
		out = append(out, fmt.Sprintf("%08X", uint32(layout)))
	}
	return out
}

const keyboardsKey = `SYSTEM\CurrentControlSet\Control\Keyboard Layouts`

const mostKeyboardNames = 256

var keyboardNames = struct {
	sync.Mutex
	of map[string]string
}{of: map[string]string{}}

func KeyboardName(id string) string {
	keyboardNames.Lock()
	defer keyboardNames.Unlock()
	if name, ok := keyboardNames.of[id]; ok {
		return name
	}
	name := readKeyboardName(id)
	if len(keyboardNames.of) < mostKeyboardNames {
		keyboardNames.of[id] = name
	}
	return name
}

func readKeyboardName(id string) string {
	layout := uint32(layoutOf(id))
	if layout == 0 {
		return ""
	}
	device := layout >> 16
	if device>>12 != 0xF {
		return nameOfKeyboard(fmt.Sprintf("%08X", device))
	}
	all, err := registry.OpenKey(registry.LOCAL_MACHINE, keyboardsKey, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return ""
	}
	defer all.Close()
	names, _ := all.ReadSubKeyNames(-1)
	for _, name := range names {
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, keyboardsKey+`\`+name, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		text, _, _ := k.GetStringValue("Layout Id")
		k.Close()
		if n, err := strconv.ParseUint(text, 16, 32); err == nil && uint32(n) == device&0xFFF {
			return nameOfKeyboard(name)
		}
	}
	return ""
}

func nameOfKeyboard(key string) string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, keyboardsKey+`\`+key, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	if name, err := k.GetMUIStringValue("Layout Display Name"); err == nil && name != "" {
		return name
	}
	name, _, _ := k.GetStringValue("Layout Text")
	return name
}

func Lock() { procLockWorkStation.Call() }

func (i *winInjector) Produces(u hid.Usage, mods hid.Modifier) (string, bool) {
	var fresh typing
	return fresh.text(layoutInUse(), u, mods)
}

func (i *winInjector) Locate(text string) (hid.Usage, bool) {
	units := utf16.Encode([]rune(text))
	if len(units) != 1 {
		return hid.None, false
	}
	layout := layoutInUse()
	r, _, _ := procVkKeyScanEx.Call(uintptr(units[0]), layout)
	if int16(r) == -1 {
		return hid.None, false
	}
	scan, _, _ := procMapVirtualKeyEx.Call(r&0xFF, keyToScanEx, layout)
	return hid.FromScanCode(uint16(scan&0xFF), scan>>8 == 0xE0)
}

func (i *winInjector) Type(text string) {
	i.build(func() {
		var held []hid.Usage
		for u := range i.keys {
			if hid.ModifierOf(u)&(hid.ModCtrl|hid.ModAlt|hid.ModMeta) != 0 {
				held = append(held, u)
			}
		}
		if len(held) > 0 {
			sendInputs(keyEvent(vkNothing, 0, 0), keyEvent(vkNothing, 0, keyEventFKeyUp))
		}
		for _, u := range held {
			i.key(u, false)
		}
		if on, _, _ := procGetKeyState.Call(vkCapital); on&1 != 0 {
			text = flipCase(text)
		}
		var ins []input
		for _, unit := range utf16.Encode([]rune(text)) {
			ins = append(ins, keyEvent(0, unit, keyEventFUnicode), keyEvent(0, unit, keyEventFUnicode|keyEventFKeyUp))
		}
		sendInputs(ins...)
	})
}

func flipCase(text string) string {
	out := []rune(text)
	for i, r := range out {
		if unicode.IsUpper(r) {
			out[i] = unicode.ToLower(r)
		} else {
			out[i] = unicode.ToUpper(r)
		}
	}
	return string(out)
}
