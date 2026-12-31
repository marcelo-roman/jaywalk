package assist

import (
	"encoding/binary"
	"fmt"
	"io"
	"unicode/utf8"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/platform"
)

const Version = 1

const longestText = 64

type order uint8

const (
	hello order = iota + 1
	startCapture
	stopCapture
	captureEnded
	happened
	grab
	warp
	readAs
	setLocks
	move
	moveBy
	where
	at
	button
	wheel
	key
	typeText
	reset
	lastOrder = reset
)

type frame struct {
	Order  order
	Kind   platform.Kind
	Button uint8
	On     bool
	Away   bool
	Dead   bool
	Usage  uint32
	X, Y   int32
	DX, DY int32
	Size   uint8
	Text   [longestText]byte
}

var frameSize = binary.Size(frame{})

func (f *frame) say(text string) {
	for len(text) > longestText {
		_, last := utf8.DecodeLastRuneInString(text)
		text = text[:len(text)-last]
	}
	f.Size = uint8(copy(f.Text[:], text))
}

func (f *frame) text() string { return string(f.Text[:f.Size]) }

func (f *frame) point() geom.Point { return geom.Point{X: f.X, Y: f.Y} }

func write(w io.Writer, f frame) error {
	body, err := binary.Append(make([]byte, 0, frameSize), binary.LittleEndian, f)
	if err != nil {
		return err
	}
	_, err = w.Write(body)
	return err
}

func read(r io.Reader) (frame, error) {
	var f frame
	body := make([]byte, frameSize)
	if _, err := io.ReadFull(r, body); err != nil {
		return f, err
	}
	if _, err := binary.Decode(body, binary.LittleEndian, &f); err != nil {
		return f, err
	}
	if f.Order == 0 || f.Order > lastOrder || f.Size > longestText || !utf8.ValidString(f.text()) {
		return f, fmt.Errorf("assist: a message that is not valid")
	}
	return f, nil
}

func frameOf(e platform.Event) frame {
	f := frame{Order: happened, Kind: e.Kind, Button: e.Button, On: e.Down, Away: e.Away, Dead: e.Dead, Usage: uint32(e.Usage), X: e.Pos.X, Y: e.Pos.Y, DX: e.DX, DY: e.DY}
	if e.Kind == platform.MouseWheel {
		f.DX, f.DY = e.WheelX, e.WheelY
	}
	f.say(e.Text)
	return f
}

func (f *frame) event() platform.Event {
	e := platform.Event{Kind: f.Kind, Button: f.Button, Down: f.On, Away: f.Away, Dead: f.Dead, Usage: hid.Usage(f.Usage), Pos: f.point(), Text: f.text()}
	if f.Kind == platform.MouseWheel {
		e.WheelX, e.WheelY = f.DX, f.DY
	} else {
		e.DX, e.DY = f.DX, f.DY
	}
	return e
}
