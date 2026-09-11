//go:build linux

package platform

import (
	"fmt"
	"os"
	"sync"

	"flit/internal/geom"
	"flit/internal/hid"
)

// Numa placa em modo gadget USB, o flit nao injeta na maquina em que roda: ele
// e um teclado e um mouse de verdade, ligados na porta USB da outra. Quem esta
// do outro lado nao precisa de programa, de driver nem de permissao, e por isso
// funciona na tela de bloqueio e ate antes do sistema subir.
//
// O preco e nao ter retorno: mouse HID so fala em movimento, nunca em posicao.
// A placa mantem a propria conta de onde o ponteiro esta, dentro do tamanho de
// tela declarado, e a reconcilia toda vez que recebe o ponteiro -- jogando o
// cursor contra o canto, que e o unico ponto conhecido de um mouse relativo.

const (
	tecladoHID = "/dev/hidg0"
	mouseHID   = "/dev/hidg1"

	teclasNoRelatorio = 6
	limiteDelta       = 127
)

// TelaDeclarada e o tamanho da tela da maquina do outro lado. Sem ela a placa
// nao teria como saber onde ficam as bordas.
var TelaDeclarada = geom.Rect{W: 1920, H: 1080}

type hidgInjector struct {
	mu             sync.Mutex
	teclado, mouse *os.File

	mods    hid.Modifier
	teclas  []hid.Usage
	botoes  uint8
	virtual geom.Point
}

func newInjector() (Injector, error) {
	teclado, err := os.OpenFile(tecladoHID, os.O_WRONLY, 0)
	if err != nil {
		return nil, fmt.Errorf("sem teclado USB em %s: a placa está em modo gadget? (%w)", tecladoHID, err)
	}
	mouse, err := os.OpenFile(mouseHID, os.O_WRONLY, 0)
	if err != nil {
		teclado.Close()
		return nil, fmt.Errorf("sem mouse USB em %s: %w", mouseHID, err)
	}
	i := &hidgInjector{teclado: teclado, mouse: mouse}
	i.virtual = TelaDeclarada.Center()
	return i, nil
}

func (i *hidgInjector) Bounds() geom.Rect { return TelaDeclarada }

// Move reconcilia a conta com a realidade. Um mouse relativo so tem um ponto
// conhecido: o canto, onde o cursor para de andar por mais que se empurre.
// Encostar nele e depois medir dali e o unico jeito de saber onde se esta.
func (i *hidgInjector) Move(p geom.Point) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.encostarNoCanto()
	alvo := TelaDeclarada.Clamp(p)
	i.andar(alvo.X-TelaDeclarada.X, alvo.Y-TelaDeclarada.Y)
	i.virtual = alvo
}

func (i *hidgInjector) encostarNoCanto() {
	// Bem mais que qualquer tela, para nao depender de acertar o tamanho.
	for n := 0; n < 60; n++ {
		i.relatorioMouse(-limiteDelta, -limiteDelta, 0)
	}
}

func (i *hidgInjector) MoveBy(dx, dy int32) {
	i.mu.Lock()
	defer i.mu.Unlock()
	antes := i.virtual
	i.virtual = TelaDeclarada.Clamp(geom.Point{X: i.virtual.X + dx, Y: i.virtual.Y + dy})
	// So se anda o que coube dentro da tela: empurrar contra a borda nao pode
	// desencontrar a conta da realidade.
	i.andar(i.virtual.X-antes.X, i.virtual.Y-antes.Y)
}

func (i *hidgInjector) Cursor() geom.Point {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.virtual
}

// andar quebra o movimento em pedacos que cabem num relatorio HID, que fala em
// um byte com sinal.
func (i *hidgInjector) andar(dx, dy int32) {
	for dx != 0 || dy != 0 {
		px := recorte(dx)
		py := recorte(dy)
		i.relatorioMouse(px, py, 0)
		dx -= px
		dy -= py
	}
}

func recorte(v int32) int32 {
	if v > limiteDelta {
		return limiteDelta
	}
	if v < -limiteDelta {
		return -limiteDelta
	}
	return v
}

func (i *hidgInjector) Button(b uint8, down bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	var bit uint8
	switch b {
	case ButtonLeft:
		bit = 1 << 0
	case ButtonRight:
		bit = 1 << 1
	case ButtonMiddle:
		bit = 1 << 2
	default:
		return
	}
	if down {
		i.botoes |= bit
	} else {
		i.botoes &^= bit
	}
	i.relatorioMouse(0, 0, 0)
}

func (i *hidgInjector) Wheel(dx, dy int32) {
	i.mu.Lock()
	defer i.mu.Unlock()
	passos := dy / WheelNotch
	if passos == 0 && dy != 0 {
		if dy > 0 {
			passos = 1
		} else {
			passos = -1
		}
	}
	for passos != 0 {
		p := recorte(passos)
		i.relatorioMouse(0, 0, p)
		passos -= p
	}
}

func (i *hidgInjector) relatorioMouse(dx, dy, roda int32) {
	r := []byte{i.botoes, byte(int8(dx)), byte(int8(dy)), byte(int8(roda))}
	i.mouse.Write(r)
}

func (i *hidgInjector) Key(u hid.Usage, down bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if bit := hid.ModifierOf(u); bit != 0 {
		if down {
			i.mods |= bit
		} else {
			i.mods &^= bit
		}
		i.relatorioTeclado()
		return
	}
	if down {
		if !temTecla(i.teclas, u) && len(i.teclas) < teclasNoRelatorio {
			i.teclas = append(i.teclas, u)
		}
	} else {
		fora := i.teclas[:0]
		for _, t := range i.teclas {
			if t != u {
				fora = append(fora, t)
			}
		}
		i.teclas = fora
	}
	i.relatorioTeclado()
}

func temTecla(lista []hid.Usage, u hid.Usage) bool {
	for _, t := range lista {
		if t == u {
			return true
		}
	}
	return false
}

// relatorioTeclado monta os oito bytes do teclado HID: os modificadores num
// byte de bits, um byte reservado, e ate seis teclas. A ordem dos bits e a
// mesma que o flit ja usa, porque as duas vem do mesmo lugar.
func (i *hidgInjector) relatorioTeclado() {
	r := make([]byte, 2+teclasNoRelatorio)
	r[0] = byte(i.mods)
	for n, t := range i.teclas {
		if n >= teclasNoRelatorio {
			break
		}
		r[2+n] = byte(t)
	}
	i.teclado.Write(r)
}

func (i *hidgInjector) Reset() {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.mods, i.teclas, i.botoes = 0, nil, 0
	i.relatorioTeclado()
	i.relatorioMouse(0, 0, 0)
}

func (i *hidgInjector) Close() error {
	i.Reset()
	i.mu.Lock()
	defer i.mu.Unlock()
	i.teclado.Close()
	return i.mouse.Close()
}
