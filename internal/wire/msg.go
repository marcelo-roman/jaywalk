package wire

import (
	"encoding/binary"
	"fmt"

	"github.com/marcelo-roman/pointerdeck/internal/hid"
)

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

type Message interface {
	Type() Type
	encode() []byte
}

type Hello struct {
	Name     string
	X, Y     int32
	W, H     int32
	Version  string
	Monitors [][4]int32
}

type Welcome struct {
	Server string
}

type Enter struct {
	X, Y  int32
	AreaX int32
	AreaY int32
	AreaW int32
	AreaH int32
}

type Leave struct{}

type Mouse struct {
	X, Y int32
}

type Button struct {
	Button uint8
	Down   bool
}

type Wheel struct {
	DX, DY int32
}

type Key struct {
	Usage hid.Usage
	Down  bool
	Mods  hid.Modifier
}

type Reset struct{}

type Ping struct{ Stamp uint64 }
type Pong struct{ Stamp uint64 }

type Bye struct{}

type MouseRel struct{ DX, DY int32 }

type Pos struct{ X, Y int32 }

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

func Encode(m Message) []byte {
	b := m.encode()
	out := make([]byte, 0, len(b)+1)
	out = append(out, byte(m.Type()))
	return append(out, b...)
}

func (m Hello) encode() []byte {
	b := make([]byte, 0, 18+len(m.Name)+len(m.Version))
	b = p32(b, m.X, m.Y, m.W, m.H)
	b = append(b, byte(len(m.Name)))
	b = append(b, m.Name...)
	b = append(b, byte(len(m.Version)))
	b = append(b, m.Version...)
	b = append(b, byte(len(m.Monitors)))
	for _, t := range m.Monitors {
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
