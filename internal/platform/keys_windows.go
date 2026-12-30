package platform

import (
	"fmt"

	"golang.org/x/sys/windows"

	"github.com/marcelo-roman/jaywalk/internal/hid"
)

const (
	eventDesktopSwitch = 0x0020

	mostNotedKeys = 32
)

var (
	procSetWinEventHook  = user32.NewProc("SetWinEventHook")
	procUnhookWinEvent   = user32.NewProc("UnhookWinEvent")
	procGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")
)

var desktopCallback = windows.NewCallback(func(_, _, _, _, _, _, _ uintptr) uintptr {
	if c := active.Load(); c != nil {
		c.liftAll()
	}
	return 0
})

func (c *winCapture) strike(h *kbdLLHook, down bool) {
	usage, ok := c.usageOf(h)
	if !ok {
		return
	}
	grabbed := c.grabbed.Load()
	if !grabbed {
		c.liftLost(h.VkCode)
	}
	switch {
	case !down:
		delete(c.held, usage)
	case grabbed:
		c.held[usage] = 0
	default:
		c.held[usage] = h.VkCode
	}
	e := Event{Kind: KeyStroke, Usage: usage, Down: down}
	if bit := hid.ModifierOf(usage); bit != 0 {
		c.mods &^= bit
		if down {
			c.mods |= bit
		}
	} else if down && grabbed {
		e.Text, e.Dead = c.typing.text(c.layout(), usage, c.mods)
	}
	c.emit(e)
}

func (c *winCapture) usageOf(h *kbdLLHook) (hid.Usage, bool) {
	extended := h.Flags&llkhfExtended != 0
	if u, ok := hid.FromWindows(h.VkCode, h.ScanCode, extended); ok {
		return u, true
	}
	if h.ScanCode > 0xFF || h.VkCode == hid.CharacterPacket {
		return hid.None, false
	}
	if found, _, _ := procMapVirtualKeyEx.Call(uintptr(h.VkCode), keyToScanEx, c.layout()); found != 0 {
		if u, ok := hid.FromWindows(h.VkCode, uint32(found&0xFF), found>>8 == 0xE0); ok {
			return u, true
		}
	}
	if h.ScanCode == 0 {
		return hid.None, false
	}
	u := hid.Raw(uint8(h.ScanCode), extended)
	c.note(u, h.VkCode)
	return u, true
}

func (c *winCapture) note(u hid.Usage, key uint32) {
	if c.noted == nil || c.noted[u] || len(c.noted) >= mostNotedKeys {
		return
	}
	c.noted[u] = true
	c.log("this key has no name, it goes by its scan code", "key", hid.Name(u), "virtual_key", fmt.Sprintf("%#x", key))
}

func (c *winCapture) liftLost(but uint32) {
	for u, key := range c.held {
		if key == 0 || key == but {
			continue
		}
		if state, _, _ := procGetAsyncKeyState.Call(uintptr(key)); state&0x8000 == 0 {
			c.lift(u)
		}
	}
}

func (c *winCapture) liftAll() {
	for u := range c.held {
		c.lift(u)
	}
}

func (c *winCapture) lift(u hid.Usage) {
	delete(c.held, u)
	c.mods &^= hid.ModifierOf(u)
	c.emit(Event{Kind: KeyStroke, Usage: u})
}

var locks = []struct {
	lock  Locks
	key   uintptr
	usage hid.Usage
}{
	{CapsLock, vkCapital, hid.CapsLock},
	{NumLock, vkNumLock, hid.NumLock},
	{ScrollLock, vkScroll, hid.ScrollLock},
}

func locksNow() Locks {
	var on Locks
	for _, l := range locks {
		if state, _, _ := procGetKeyState.Call(l.key); state&1 != 0 {
			on |= l.lock
		}
	}
	return on
}

func setLocks(want Locks) {
	now := locksNow()
	for _, l := range locks {
		if (now^want)&l.lock == 0 {
			continue
		}
		sc, _ := hid.ToScanCode(l.usage)
		sendInputs(keyEvent(0, sc.Code, keyEventFScanCode), keyEvent(0, sc.Code, keyEventFScanCode|keyEventFKeyUp))
	}
}

func (c *winCapture) Locks() Locks { return locksNow() }

func (c *winCapture) SetLocks(want Locks) { setLocks(want) }

func (i *winInjector) Locks() (on Locks) {
	i.build(func() { on = locksNow() })
	return on
}

func (i *winInjector) SetLocks(want Locks) { i.build(func() { setLocks(want) }) }
