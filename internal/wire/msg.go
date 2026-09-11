package wire

import (
	"encoding/binary"
	"errors"
	"fmt"

	"flit/internal/hid"
)

// Type identifies a message on the wire.
type Type uint8

const (
	TypeHello Type = iota + 1
	TypeWelcome
	TypeEnter
	TypeLeave
	TypeMouse
	TypeButton
	TypeWheel
	TypeKey
	TypeReset
	TypePing
	TypePong
	TypeBye
	TypeLayout
	TypeMouseRel
	TypePos
)

// Message is one frame payload.
type Message interface {
	Type() Type
	encode() []byte
}

// Hello announces a client, the geometry of its desktop, and each monitor it
// has. Cada monitor vira uma tela no arranjo: e assim que se escolhe em qual
// deles o ponteiro entra, sem ninguem configurar nada.
type Hello struct {
	Name      string
	X, Y      int32
	W, H      int32
	Version   string
	Monitores [][4]int32
}

// Welcome acknowledges a client that the server knows about.
type Welcome struct {
	Server string
}

// Enter hands the pointer to the client at an absolute position, and says em
// que retangulo ele pode andar: com varios monitores, so um deles recebe.
type Enter struct {
	X, Y  int32
	AreaX int32
	AreaY int32
	AreaW int32
	AreaH int32
}

// Leave takes the pointer back.
type Leave struct{}

// Mouse moves the pointer to an absolute position on the client's desktop.
type Mouse struct {
	X, Y int32
}

// Button presses or releases a mouse button, 1 left, 2 middle, 3 right,
// 4 and 5 the side buttons.
type Button struct {
	Button uint8
	Down   bool
}

// Wheel scrolls, in wheel notches scaled by 120 like Windows reports them.
type Wheel struct {
	DX, DY int32
}

// Key presses or releases one key, identified by HID usage.
type Key struct {
	Usage hid.Usage
	Down  bool
	Mods  hid.Modifier
}

// Reset asks the client to release every key and button it holds.
type Reset struct{}

// Ping and Pong keep the link warm and measure it.
type Ping struct{ Stamp uint64 }
type Pong struct{ Stamp uint64 }

// Bye announces an orderly shutdown.
type Bye struct{}

// MouseRel is a movement, not a place: the machine receiving it applies its
// own pointer speed to the numbers, which is what makes it feel native there.
type MouseRel struct{ DX, DY int32 }

// Pos is where the pointer really ended up, sent back by the client. The
// server needs it because after the other machine's acceleration only that
// machine knows where the pointer is.
type Pos struct{ X, Y int32 }

// Layout tells a client how the screens are arranged, so its window can show
// the same picture the server draws. One line per link, "from>side>to".
type Layout struct{ Text string }

func (Hello) Type() Type    { return TypeHello }
func (Welcome) Type() Type  { return TypeWelcome }
func (Enter) Type() Type    { return TypeEnter }
func (Leave) Type() Type    { return TypeLeave }
func (Mouse) Type() Type    { return TypeMouse }
func (Button) Type() Type   { return TypeButton }
func (Wheel) Type() Type    { return TypeWheel }
func (Key) Type() Type      { return TypeKey }
func (Reset) Type() Type    { return TypeReset }
func (Ping) Type() Type     { return TypePing }
func (Pong) Type() Type     { return TypePong }
func (Bye) Type() Type      { return TypeBye }
func (Layout) Type() Type   { return TypeLayout }
func (MouseRel) Type() Type { return TypeMouseRel }
func (Pos) Type() Type      { return TypePos }

// Encode turns a message into a frame payload.
func Encode(m Message) []byte {
	b := m.encode()
	out := make([]byte, 0, len(b)+1)
	out = append(out, byte(m.Type()))
	return append(out, b...)
}

// Decode parses a frame payload.
func Decode(b []byte) (Message, error) {
	if len(b) == 0 {
		return nil, errors.New("wire: empty frame")
	}
	t, p := Type(b[0]), b[1:]
	switch t {
	case TypeHello:
		if len(p) < 17 {
			return nil, short(t)
		}
		h := Hello{
			X: i32(p[0:]), Y: i32(p[4:]), W: i32(p[8:]), H: i32(p[12:]),
		}
		n := int(p[16])
		if len(p) < 17+n+1 {
			return nil, short(t)
		}
		h.Name = string(p[17 : 17+n])
		v := int(p[17+n])
		if len(p) < 18+n+v {
			return nil, short(t)
		}
		h.Version = string(p[18+n : 18+n+v])
		resto := p[18+n+v:]
		if len(resto) > 0 {
			quantos := int(resto[0])
			resto = resto[1:]
			for i := 0; i < quantos && len(resto) >= 16; i++ {
				h.Monitores = append(h.Monitores, [4]int32{
					i32(resto), i32(resto[4:]), i32(resto[8:]), i32(resto[12:]),
				})
				resto = resto[16:]
			}
		}
		return h, nil
	case TypeWelcome:
		if len(p) < 1 || len(p) < 1+int(p[0]) {
			return nil, short(t)
		}
		return Welcome{Server: string(p[1 : 1+int(p[0])])}, nil
	case TypeEnter:
		if len(p) < 8 {
			return nil, short(t)
		}
		e := Enter{X: i32(p), Y: i32(p[4:])}
		if len(p) >= 24 {
			e.AreaX, e.AreaY = i32(p[8:]), i32(p[12:])
			e.AreaW, e.AreaH = i32(p[16:]), i32(p[20:])
		}
		return e, nil
	case TypeLeave:
		return Leave{}, nil
	case TypeMouse:
		if len(p) < 8 {
			return nil, short(t)
		}
		return Mouse{X: i32(p), Y: i32(p[4:])}, nil
	case TypeButton:
		if len(p) < 2 {
			return nil, short(t)
		}
		return Button{Button: p[0], Down: p[1] != 0}, nil
	case TypeWheel:
		if len(p) < 8 {
			return nil, short(t)
		}
		return Wheel{DX: i32(p), DY: i32(p[4:])}, nil
	case TypeKey:
		if len(p) < 4 {
			return nil, short(t)
		}
		return Key{
			Usage: hid.Usage(binary.BigEndian.Uint16(p)),
			Down:  p[2] != 0,
			Mods:  hid.Modifier(p[3]),
		}, nil
	case TypeReset:
		return Reset{}, nil
	case TypePing:
		if len(p) < 8 {
			return nil, short(t)
		}
		return Ping{Stamp: binary.BigEndian.Uint64(p)}, nil
	case TypePong:
		if len(p) < 8 {
			return nil, short(t)
		}
		return Pong{Stamp: binary.BigEndian.Uint64(p)}, nil
	case TypeBye:
		return Bye{}, nil
	case TypeLayout:
		return Layout{Text: string(p)}, nil
	case TypeMouseRel:
		if len(p) < 8 {
			return nil, short(t)
		}
		return MouseRel{DX: i32(p), DY: i32(p[4:])}, nil
	case TypePos:
		if len(p) < 8 {
			return nil, short(t)
		}
		return Pos{X: i32(p), Y: i32(p[4:])}, nil
	}
	return nil, fmt.Errorf("wire: unknown message type %d", t)
}

func (m Hello) encode() []byte {
	b := make([]byte, 0, 18+len(m.Name)+len(m.Version))
	b = p32(b, m.X, m.Y, m.W, m.H)
	b = append(b, byte(len(m.Name)))
	b = append(b, m.Name...)
	b = append(b, byte(len(m.Version)))
	b = append(b, m.Version...)
	b = append(b, byte(len(m.Monitores)))
	for _, t := range m.Monitores {
		b = p32(b, t[0], t[1], t[2], t[3])
	}
	return b
}

func (m Welcome) encode() []byte {
	b := make([]byte, 0, 1+len(m.Server))
	b = append(b, byte(len(m.Server)))
	return append(b, m.Server...)
}

func (m Enter) encode() []byte {
	return p32(nil, m.X, m.Y, m.AreaX, m.AreaY, m.AreaW, m.AreaH)
}
func (Leave) encode() []byte   { return nil }
func (m Mouse) encode() []byte { return p32(nil, m.X, m.Y) }

func (m Button) encode() []byte { return []byte{m.Button, b2b(m.Down)} }
func (m Wheel) encode() []byte  { return p32(nil, m.DX, m.DY) }

func (m Key) encode() []byte {
	b := make([]byte, 4)
	binary.BigEndian.PutUint16(b, uint16(m.Usage))
	b[2] = b2b(m.Down)
	b[3] = byte(m.Mods)
	return b
}

func (Reset) encode() []byte      { return nil }
func (m Layout) encode() []byte   { return []byte(m.Text) }
func (m MouseRel) encode() []byte { return p32(nil, m.DX, m.DY) }
func (m Pos) encode() []byte      { return p32(nil, m.X, m.Y) }
func (Bye) encode() []byte        { return nil }

func (m Ping) encode() []byte { return p64(m.Stamp) }
func (m Pong) encode() []byte { return p64(m.Stamp) }

func p32(b []byte, vs ...int32) []byte {
	for _, v := range vs {
		b = binary.BigEndian.AppendUint32(b, uint32(v))
	}
	return b
}

func p64(v uint64) []byte { return binary.BigEndian.AppendUint64(nil, v) }

func i32(b []byte) int32 { return int32(binary.BigEndian.Uint32(b)) }

func b2b(v bool) byte {
	if v {
		return 1
	}
	return 0
}

func short(t Type) error { return fmt.Errorf("wire: truncated message type %d", t) }

// Name of a message type, for logs.
func (t Type) String() string {
	switch t {
	case TypeHello:
		return "hello"
	case TypeWelcome:
		return "welcome"
	case TypeEnter:
		return "enter"
	case TypeLeave:
		return "leave"
	case TypeMouse:
		return "mouse"
	case TypeButton:
		return "button"
	case TypeWheel:
		return "wheel"
	case TypeKey:
		return "key"
	case TypeReset:
		return "reset"
	case TypePing:
		return "ping"
	case TypePong:
		return "pong"
	case TypeBye:
		return "bye"
	case TypeLayout:
		return "layout"
	case TypeMouseRel:
		return "mouserel"
	case TypePos:
		return "pos"
	}
	return fmt.Sprintf("type(%d)", uint8(t))
}
