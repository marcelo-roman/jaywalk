package wire

import (
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/marcelo-roman/pointerdeck/internal/hid"
)

type decoder func(p []byte) (Message, error)

var decoders = map[Type]decoder{
	TypeHello:    decodeHello,
	TypeWelcome:  decodeWelcome,
	TypeEnter:    decodeEnter,
	TypeLeave:    func([]byte) (Message, error) { return Leave{}, nil },
	TypeMouse:    decodeMouse,
	TypeButton:   decodeButton,
	TypeWheel:    decodeWheel,
	TypeKey:      decodeKey,
	TypeReset:    func([]byte) (Message, error) { return Reset{}, nil },
	TypePing:     decodePing,
	TypePong:     decodePong,
	TypeBye:      func([]byte) (Message, error) { return Bye{}, nil },
	TypeLayout:   func(p []byte) (Message, error) { return Layout{Text: string(p)}, nil },
	TypeMouseRel: decodeMouseRel,
	TypePos:      decodePos,
}

func Decode(b []byte) (Message, error) {
	if len(b) == 0 {
		return nil, errors.New("wire: empty frame")
	}
	t := Type(b[0])
	decode, ok := decoders[t]
	if !ok {
		return nil, fmt.Errorf("wire: unknown message type %d", t)
	}
	return decode(b[1:])
}

func decodeHello(p []byte) (Message, error) {
	if len(p) < 17 {
		return nil, short(TypeHello)
	}
	h := Hello{X: i32(p[0:]), Y: i32(p[4:]), W: i32(p[8:]), H: i32(p[12:])}

	name, rest, err := lenPrefixed(p[16:], TypeHello)
	if err != nil {
		return nil, err
	}
	h.Name = name

	version, rest, err := lenPrefixed(rest, TypeHello)
	if err != nil {
		return nil, err
	}
	h.Version = version

	monitors, err := decodeMonitors(rest)
	if err != nil {
		return nil, err
	}
	h.Monitors = monitors
	return h, nil
}

func lenPrefixed(p []byte, t Type) (string, []byte, error) {
	if len(p) < 1 {
		return "", nil, short(t)
	}
	n := int(p[0])
	if len(p) < 1+n {
		return "", nil, short(t)
	}
	return string(p[1 : 1+n]), p[1+n:], nil
}

func decodeMonitors(p []byte) ([][4]int32, error) {
	if len(p) == 0 {
		return nil, nil
	}
	howMany, rest := int(p[0]), p[1:]
	if len(rest) < howMany*16 {
		return nil, short(TypeHello)
	}
	out := make([][4]int32, 0, howMany)
	for i := 0; i < howMany; i++ {
		out = append(out, [4]int32{i32(rest), i32(rest[4:]), i32(rest[8:]), i32(rest[12:])})
		rest = rest[16:]
	}
	return out, nil
}

func decodeWelcome(p []byte) (Message, error) {
	name, _, err := lenPrefixed(p, TypeWelcome)
	if err != nil {
		return nil, err
	}
	return Welcome{Server: name}, nil
}

func decodeEnter(p []byte) (Message, error) {
	if len(p) < 8 {
		return nil, short(TypeEnter)
	}
	e := Enter{X: i32(p), Y: i32(p[4:])}
	if len(p) < 24 {
		return e, nil
	}
	e.AreaX, e.AreaY = i32(p[8:]), i32(p[12:])
	e.AreaW, e.AreaH = i32(p[16:]), i32(p[20:])
	return e, nil
}

func decodeMouse(p []byte) (Message, error) {
	if len(p) < 8 {
		return nil, short(TypeMouse)
	}
	return Mouse{X: i32(p), Y: i32(p[4:])}, nil
}

func decodeButton(p []byte) (Message, error) {
	if len(p) < 2 {
		return nil, short(TypeButton)
	}
	return Button{Button: p[0], Down: p[1] != 0}, nil
}

func decodeWheel(p []byte) (Message, error) {
	if len(p) < 8 {
		return nil, short(TypeWheel)
	}
	return Wheel{DX: i32(p), DY: i32(p[4:])}, nil
}

func decodeKey(p []byte) (Message, error) {
	if len(p) < 4 {
		return nil, short(TypeKey)
	}
	return Key{
		Usage: hid.Usage(binary.BigEndian.Uint16(p)),
		Down:  p[2] != 0,
		Mods:  hid.Modifier(p[3]),
	}, nil
}

func decodePing(p []byte) (Message, error) {
	if len(p) < 8 {
		return nil, short(TypePing)
	}
	return Ping{Stamp: binary.BigEndian.Uint64(p)}, nil
}

func decodePong(p []byte) (Message, error) {
	if len(p) < 8 {
		return nil, short(TypePong)
	}
	return Pong{Stamp: binary.BigEndian.Uint64(p)}, nil
}

func decodeMouseRel(p []byte) (Message, error) {
	if len(p) < 8 {
		return nil, short(TypeMouseRel)
	}
	return MouseRel{DX: i32(p), DY: i32(p[4:])}, nil
}

func decodePos(p []byte) (Message, error) {
	if len(p) < 8 {
		return nil, short(TypePos)
	}
	return Pos{X: i32(p), Y: i32(p[4:])}, nil
}
