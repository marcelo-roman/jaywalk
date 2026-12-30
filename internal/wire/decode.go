package wire

import (
	"bytes"
	"encoding/binary"
	"errors"

	"github.com/marcelo-roman/jaywalk/internal/hid"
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
	TypeState:    decodeState,
	TypeShare:    decodeShare,
	TypeOffer:    decodeOffer,
	TypeAnswer:   decodeAnswer,
	TypeChunk:    decodeChunk,
	TypeDone:     decodeDone,
	TypeRemoved:  func([]byte) (Message, error) { return Removed{}, nil },
	TypeHere:     decodeHere,
	TypeInvite:   func(p []byte) (Message, error) { return Invite{Commit: bytes.Clone(p)}, nil },
	TypeNonce:    func(p []byte) (Message, error) { return Nonce{Value: bytes.Clone(p)}, nil },
	TypeConsent:  decodeConsent,
	TypeGrant:    decodeGrant,
	TypeKept:     func([]byte) (Message, error) { return Kept{}, nil },
	TypeLead:     func(p []byte) (Message, error) { return Lead{Plan: bytes.Clone(p)}, nil },
	TypeReady:    decodeReady,
	TypeMoved:    decodeMoved,
	TypeAsk:      func([]byte) (Message, error) { return Ask{}, nil },
	TypeLock:     func([]byte) (Message, error) { return Lock{}, nil },
	TypeRefused:  decodeRefused,
}

func Decode(b []byte) (Message, error) {
	if len(b) == 0 {
		return nil, errors.New("wire: empty frame")
	}
	t := Type(b[0])
	decode, ok := decoders[t]
	if !ok {
		return Unknown{Kind: t}, nil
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

	if h.Monitors, rest, err = decodeMonitors(rest); err != nil {
		return nil, err
	}
	if len(rest) > 0 {
		if h.Keyboard, _, err = lenPrefixed(rest, TypeHello); err != nil {
			return nil, err
		}
	}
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

func decodeMonitors(p []byte) ([][4]int32, []byte, error) {
	if len(p) == 0 || p[0] == 0 {
		return nil, p[min(len(p), 1):], nil
	}
	howMany, rest := int(p[0]), p[1:]
	if len(rest) < howMany*16 {
		return nil, nil, short(TypeHello)
	}
	out := make([][4]int32, 0, howMany)
	for range howMany {
		out = append(out, [4]int32{i32(rest), i32(rest[4:]), i32(rest[8:]), i32(rest[12:])})
		rest = rest[16:]
	}
	return out, rest, nil
}

func decodeWelcome(p []byte) (Message, error) {
	name, ticket, err := twoNames(p, TypeWelcome)
	return Welcome{Server: name, Ticket: ticket}, err
}

func decodeShare(p []byte) (Message, error) {
	name, ticket, err := twoNames(p, TypeShare)
	return Share{Name: name, Ticket: ticket}, err
}

func twoNames(p []byte, t Type) (first, second string, err error) {
	first, rest, err := lenPrefixed(p, t)
	if err != nil || len(rest) == 0 {
		return first, "", err
	}
	second, _, err = lenPrefixed(rest, t)
	return first, second, err
}

func decodeState(p []byte) (Message, error) {
	if len(p) < 1 {
		return nil, short(TypeState)
	}
	return State{Paused: p[0]&1 != 0}, nil
}

func decodeOffer(p []byte) (Message, error) {
	if len(p) < 4 {
		return nil, short(TypeOffer)
	}
	return Offer{ID: binary.BigEndian.Uint32(p), Header: bytes.Clone(p[4:])}, nil
}

func decodeAnswer(p []byte) (Message, error) {
	if len(p) < 5 {
		return nil, short(TypeAnswer)
	}
	return Answer{ID: binary.BigEndian.Uint32(p), Final: p[4] != 0, Error: string(p[5:])}, nil
}

func decodeChunk(p []byte) (Message, error) {
	if len(p) < 4 {
		return nil, short(TypeChunk)
	}
	return Chunk{ID: binary.BigEndian.Uint32(p), Data: p[4:]}, nil
}

func decodeDone(p []byte) (Message, error) {
	if len(p) < 4 {
		return nil, short(TypeDone)
	}
	return Done{ID: binary.BigEndian.Uint32(p), Error: string(p[4:])}, nil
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
	if len(p) > 24 {
		e.Locks, e.HasLocks = p[24], true
	}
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
		Down:  p[2]&1 != 0,
		Dead:  p[2]&2 != 0,
		Mods:  hid.Modifier(p[3]),
		Text:  string(p[4:]),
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

func decodeHere(p []byte) (Message, error) {
	if len(p) < 1 {
		return nil, short(TypeHere)
	}
	name, version, err := twoNames(p[1:], TypeHere)
	return Here{Name: name, Version: version, Server: p[0]&1 != 0}, err
}

func decodeConsent(p []byte) (Message, error) {
	if len(p) < 1 {
		return nil, short(TypeConsent)
	}
	return Consent{Yes: p[0] == 1}, nil
}

func decodeGrant(p []byte) (Message, error) {
	if len(p) < 2 {
		return nil, short(TypeGrant)
	}
	return Grant{Port: binary.BigEndian.Uint16(p), Key: string(p[2:])}, nil
}

func decodeReady(p []byte) (Message, error) {
	if len(p) < 2 {
		return nil, short(TypeReady)
	}
	return Ready{Port: binary.BigEndian.Uint16(p), Error: string(p[2:])}, nil
}

func decodeRefused(p []byte) (Message, error) {
	if len(p) < 1 {
		return nil, short(TypeRefused)
	}
	return Refused{Why: Why(p[0]), With: string(p[1:])}, nil
}

func decodeMoved(p []byte) (Message, error) {
	server, rest, err := lenPrefixed(p, TypeMoved)
	if err != nil {
		return nil, err
	}
	address, _, err := lenPrefixed(rest, TypeMoved)
	if err != nil {
		return nil, err
	}
	return Moved{Server: server, Address: address}, nil
}
