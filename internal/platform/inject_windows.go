//go:build windows

package platform

import (
	"runtime"
	"time"

	"flit/internal/geom"
	"flit/internal/hid"
)

const vkPauseInject = 0x13

// winInjector faz tudo numa thread propria. A area de trabalho a que se
// injeta e uma propriedade da *thread*, e o Go troca goroutine de thread quando
// quer: sem uma thread fixa nao ha como seguir a troca para a tela de bloqueio.
type winInjector struct {
	keys    map[hid.Usage]bool
	buttons map[uint8]bool

	ordens  chan func()
	desktop string
	olhado  time.Time
}

func newInjector() (Injector, error) {
	markDPIAware()
	i := &winInjector{
		keys:    map[hid.Usage]bool{},
		buttons: map[uint8]bool{},
		ordens:  make(chan func(), 64),
	}
	pronto := make(chan struct{})
	go i.atender(pronto)
	<-pronto
	return i, nil
}

// atender e a thread que injeta. Antes de cada ordem ela confere se a area de
// trabalho que recebe entrada mudou -- e o que acontece ao bloquear a tela ou
// ao aparecer um UAC -- e se religa a ela.
func (i *winInjector) atender(pronto chan struct{}) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	i.desktop = desktopDaThread()
	close(pronto)

	for f := range i.ordens {
		if time.Since(i.olhado) > 200*time.Millisecond {
			i.olhado = time.Now()
			if nome, trocou := seguirEntrada(i.desktop); trocou {
				i.desktop = nome
			}
		}
		f()
	}
}

// fazer entrega uma ordem a thread da injecao e espera ela terminar.
func (i *winInjector) fazer(f func()) {
	feito := make(chan struct{})
	i.ordens <- func() { f(); close(feito) }
	<-feito
}

// Desktop diz a qual area de trabalho a injecao esta ligada agora.
func (i *winInjector) Desktop() string { return i.desktop }

func (i *winInjector) Bounds() geom.Rect { return virtualScreen() }

func (i *winInjector) Move(p geom.Point) {
	b := virtualScreen()
	// NoCoalesce keeps Windows from merging positions it thinks are close
	// together, which is what makes a forwarded pointer look like it skips.
	sendInputs(mouseEvent(mouseEventFMove|mouseEventFAbsolute|mouseEventFVirtualDsk|mouseEventFNoCoalesce,
		normalize(p.X-b.X, b.W), normalize(p.Y-b.Y, b.H), 0))
}

// normalize turns a pixel offset into the 0..65535 range SendInput wants,
// rounding to the nearest pixel on the way back.
func normalize(v, size int32) int32 {
	if size <= 1 {
		return 0
	}
	span := int64(size - 1)
	return int32((int64(v)*65535 + span/2) / span)
}

// MoveBy hands the movement to Windows, which applies the pointer speed and
// the precision curve this machine is set to.
func (i *winInjector) MoveBy(dx, dy int32) {
	if dx == 0 && dy == 0 {
		return
	}
	i.fazer(func() { sendInputs(mouseEvent(mouseEventFMove, dx, dy, 0)) })
}

func (i *winInjector) Cursor() geom.Point {
	var p geom.Point
	i.fazer(func() {
		q := getCursorPos()
		p = geom.Point{X: q.X, Y: q.Y}
	})
	return p
}

func (i *winInjector) Button(b uint8, down bool) {
	i.fazer(func() { i.botao(b, down) })
}

func (i *winInjector) botao(b uint8, down bool) {
	var flags uint32
	var data uint32
	switch b {
	case ButtonLeft:
		flags = pick(down, mouseEventFLeftDown, mouseEventFLeftUp)
	case ButtonRight:
		flags = pick(down, mouseEventFRightDown, mouseEventFRightUp)
	case ButtonMiddle:
		flags = pick(down, mouseEventFMiddleDown, mouseEventFMiddleUp)
	case ButtonX1, ButtonX2:
		flags = pick(down, mouseEventFXDown, mouseEventFXUp)
		data = 1
		if b == ButtonX2 {
			data = 2
		}
	default:
		return
	}
	if down {
		i.buttons[b] = true
	} else {
		delete(i.buttons, b)
	}
	sendInputs(mouseEvent(flags, 0, 0, data))
}

func (i *winInjector) Wheel(dx, dy int32) {
	i.fazer(func() { i.roda(dx, dy) })
}

func (i *winInjector) roda(dx, dy int32) {
	var ins []input
	if dy != 0 {
		ins = append(ins, mouseEvent(mouseEventFWheel, 0, 0, uint32(dy)))
	}
	if dx != 0 {
		ins = append(ins, mouseEvent(mouseEventFHWheel, 0, 0, uint32(dx)))
	}
	sendInputs(ins...)
}

func (i *winInjector) Key(u hid.Usage, down bool) {
	i.fazer(func() { i.tecla(u, down) })
}

func (i *winInjector) tecla(u hid.Usage, down bool) {
	if u == hid.Pause {
		sendInputs(keyEvent(vkPauseInject, 0, pick(down, 0, keyEventFKeyUp)))
		i.track(u, down)
		return
	}
	sc, ok := hid.ToScanCode(u)
	if !ok {
		return
	}
	flags := uint32(keyEventFScanCode)
	if sc.Extended {
		flags |= keyEventFExtended
	}
	if !down {
		flags |= keyEventFKeyUp
	}
	sendInputs(keyEvent(0, sc.Code, flags))
	i.track(u, down)
}

func (i *winInjector) track(u hid.Usage, down bool) {
	if down {
		i.keys[u] = true
	} else {
		delete(i.keys, u)
	}
}

func (i *winInjector) Reset() {
	i.fazer(func() {
		for u := range i.keys {
			i.tecla(u, false)
		}
		for b := range i.buttons {
			i.botao(b, false)
		}
	})
}

func (i *winInjector) Close() error {
	i.Reset()
	close(i.ordens)
	return nil
}

func pick(cond bool, yes, no uint32) uint32 {
	if cond {
		return yes
	}
	return no
}
