package wire

import (
	"encoding/binary"
	"fmt"

	"github.com/marcelo-roman/jaywalk/internal/hid"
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
	TypeState
	TypeShare
	TypeOffer
	TypeAnswer
	TypeChunk
	TypeDone
	TypeRemoved
	TypeHere
	TypeInvite
	TypeNonce
	TypeConsent
	TypeGrant
	TypeKept
	TypeLead
	TypeReady
	TypeMoved
	TypeAsk
	TypeLock
	TypeRefused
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
	Keyboard string
}

type Welcome struct {
	Server string
	Ticket string
}

type Enter struct {
	X, Y  int32
	AreaX int32
	AreaY int32
	AreaW int32
	AreaH int32

	Locks    uint8
	HasLocks bool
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
	Dead  bool
	Text  string
}

type Reset struct{}

type Ping struct{ Stamp uint64 }
type Pong struct{ Stamp uint64 }

type Bye struct{}

type MouseRel struct{ DX, DY int32 }

type Pos struct{ X, Y int32 }

type Layout struct{ Text string }

type State struct{ Paused bool }

type Share struct{ Name, Ticket string }

type Offer struct {
	ID     uint32
	Header []byte
}

type Answer struct {
	ID    uint32
	Final bool
	Error string
}

type Chunk struct {
	ID   uint32
	Data []byte
}

type Done struct {
	ID    uint32
	Error string
}

type Removed struct{}

type Here struct {
	Name, Version string
	Server        bool
}

type Invite struct{ Commit []byte }

type Nonce struct{ Value []byte }

type Consent struct{ Yes bool }

type Grant struct {
	Key  string
	Port uint16
}

type Kept struct{}

type Lead struct{ Plan []byte }

type Ready struct {
	Port  uint16
	Error string
}

type Moved struct{ Server, Address string }

type Ask struct{}

type Lock struct{}

type Why uint8

const NameClash Why = 1

type Refused struct {
	Why  Why
	With string
}

type Unknown struct{ Kind Type }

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
func (State) Type() Type    { return TypeState }
func (Share) Type() Type    { return TypeShare }
func (Offer) Type() Type    { return TypeOffer }
func (Answer) Type() Type   { return TypeAnswer }
func (Chunk) Type() Type    { return TypeChunk }
func (Done) Type() Type     { return TypeDone }
func (Removed) Type() Type  { return TypeRemoved }
func (Here) Type() Type     { return TypeHere }
func (Invite) Type() Type   { return TypeInvite }
func (Nonce) Type() Type    { return TypeNonce }
func (Consent) Type() Type  { return TypeConsent }
func (Grant) Type() Type    { return TypeGrant }
func (Kept) Type() Type     { return TypeKept }
func (Lead) Type() Type     { return TypeLead }
func (Ready) Type() Type    { return TypeReady }
func (Moved) Type() Type    { return TypeMoved }
func (Ask) Type() Type      { return TypeAsk }
func (Lock) Type() Type     { return TypeLock }
func (Refused) Type() Type  { return TypeRefused }

func (m Unknown) Type() Type { return m.Kind }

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
	b = append(b, byte(len(m.Keyboard)))
	return append(b, m.Keyboard...)
}

func (m Welcome) encode() []byte { return prefixed(m.Server, m.Ticket) }

func (m Share) encode() []byte { return prefixed(m.Name, m.Ticket) }

func prefixed(parts ...string) []byte {
	var b []byte
	for _, s := range parts {
		b = append(b, byte(len(s)))
		b = append(b, s...)
	}
	return b
}

func (m State) encode() []byte { return []byte{b2b(m.Paused)} }

func numbered(id uint32, rest ...byte) []byte {
	b := make([]byte, 0, 4+len(rest))
	b = binary.BigEndian.AppendUint32(b, id)
	return append(b, rest...)
}

func (m Offer) encode() []byte { return numbered(m.ID, m.Header...) }

func (m Answer) encode() []byte { return append(numbered(m.ID, b2b(m.Final)), m.Error...) }

func (m Chunk) encode() []byte { return numbered(m.ID, m.Data...) }

func (m Done) encode() []byte { return numbered(m.ID, []byte(m.Error)...) }

func (Removed) encode() []byte { return nil }

func (m Here) encode() []byte { return append([]byte{b2b(m.Server)}, prefixed(m.Name, m.Version)...) }

func (m Invite) encode() []byte { return m.Commit }

func (m Nonce) encode() []byte { return m.Value }

func (m Consent) encode() []byte { return []byte{b2b(m.Yes)} }

func (m Grant) encode() []byte { return append(binary.BigEndian.AppendUint16(nil, m.Port), m.Key...) }

func (Kept) encode() []byte { return nil }

func (m Lead) encode() []byte { return m.Plan }

func (m Ready) encode() []byte {
	return append(binary.BigEndian.AppendUint16(nil, m.Port), m.Error...)
}

func (m Moved) encode() []byte { return prefixed(m.Server, m.Address) }

func (Ask) encode() []byte { return nil }

func (Lock) encode() []byte { return nil }

func (m Refused) encode() []byte { return append([]byte{byte(m.Why)}, m.With...) }

func (Unknown) encode() []byte { return nil }

func (m Enter) encode() []byte {
	b := p32(nil, m.X, m.Y, m.AreaX, m.AreaY, m.AreaW, m.AreaH)
	if m.HasLocks {
		b = append(b, m.Locks)
	}
	return b
}
func (Leave) encode() []byte   { return nil }
func (m Mouse) encode() []byte { return p32(nil, m.X, m.Y) }

func (m Button) encode() []byte { return []byte{m.Button, b2b(m.Down)} }
func (m Wheel) encode() []byte  { return p32(nil, m.DX, m.DY) }

func (m Key) encode() []byte {
	b := make([]byte, 4, 4+len(m.Text))
	binary.BigEndian.PutUint16(b, uint16(m.Usage))
	b[2] = b2b(m.Down) | b2b(m.Dead)<<1
	b[3] = byte(m.Mods)
	return append(b, m.Text...)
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

var typeNames = [...]string{
	TypeHello: "hello", TypeWelcome: "welcome", TypeEnter: "enter", TypeLeave: "leave", TypeMouse: "mouse",
	TypeButton: "button", TypeWheel: "wheel", TypeKey: "key", TypeReset: "reset", TypePing: "ping", TypePong: "pong",
	TypeBye: "bye", TypeLayout: "layout", TypeMouseRel: "mouserel", TypePos: "pos", TypeState: "state",
	TypeShare: "share", TypeOffer: "offer", TypeAnswer: "answer", TypeChunk: "chunk", TypeDone: "done",
	TypeRemoved: "removed", TypeHere: "here", TypeInvite: "invite", TypeNonce: "nonce", TypeConsent: "consent",
	TypeGrant: "grant", TypeKept: "kept", TypeLead: "lead", TypeReady: "ready", TypeMoved: "moved", TypeAsk: "ask", TypeLock: "lock", TypeRefused: "refused",
}

func (t Type) String() string {
	if int(t) < len(typeNames) && typeNames[t] != "" {
		return typeNames[t]
	}
	return fmt.Sprintf("type(%d)", uint8(t))
}
