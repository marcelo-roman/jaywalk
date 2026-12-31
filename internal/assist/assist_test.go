package assist

import (
	"bytes"
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/platform"
	"github.com/marcelo-roman/jaywalk/internal/platform/fake"
)

var desktop = geom.Rect{W: 1920, H: 1080}

type bench struct {
	link    *Link
	capture *fake.Capture
	in      *fake.Injector
	served  chan error
}

func together(t *testing.T) bench {
	t.Helper()
	near, far := net.Pipe()
	b := bench{capture: fake.NewCapture(desktop), in: fake.NewInjector(desktop), served: make(chan error, 1)}
	helper := &fake.Typist{Injector: b.in}
	go func() {
		b.served <- Serve(far, func() (platform.Capture, error) { return b.capture, nil }, helper)
	}()
	link, err := Join(near)
	if err != nil {
		t.Fatal(err)
	}
	b.link = link
	t.Cleanup(func() { link.Close() })
	return b
}

func soon(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("it never happened: %s", what)
}

func next[T any](t *testing.T, from <-chan T) T {
	t.Helper()
	select {
	case v := <-from:
		return v
	case <-time.After(3 * time.Second):
		t.Fatal("nothing arrived")
		panic("unreachable")
	}
}

func TestEverythingTheHelperReadsArrivesUnchanged(t *testing.T) {
	b := together(t)
	events := make(chan platform.Event, 8)
	go b.link.Capture(fake.NewCapture(desktop)).Run(t.Context(), events)
	b.capture.Started()
	for _, want := range []platform.Event{
		{Kind: platform.MouseMove, Pos: geom.Point{X: -5, Y: 7}, DX: -3, DY: 4},
		{Kind: platform.MouseMove, DX: 9, DY: -9, Away: true},
		{Kind: platform.MouseButton, Button: platform.ButtonX2, Down: true},
		{Kind: platform.MouseWheel, WheelX: 120, WheelY: -240},
		{Kind: platform.KeyStroke, Usage: hid.CapsLock, Down: true, Text: "ã", Dead: true},
	} {
		f := frameOf(want)
		if got := f.event(); got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	}
	b.capture.Wheel(1, 2)
	if e := next(t, events); e.WheelX != 1 || e.WheelY != 2 {
		t.Errorf("got %+v", e)
	}
}

func TestTheHelperMovesTypesAndAnswersWhereThePointerIs(t *testing.T) {
	b := together(t)
	in := b.link.Injector(&fake.Typist{Injector: fake.NewInjector(desktop)})
	in.Move(geom.Point{X: 10, Y: 20})
	if p := in.MoveBy(5, 5); p != (geom.Point{X: 15, Y: 25}) {
		t.Errorf("the pointer is at %v", p)
	}
	in.Key(hid.LeftShift, true)
	long := strings.Repeat("ação", 40)
	in.(platform.Typist).Type(long)
	in.Button(platform.ButtonLeft, true)
	typed := ""
	for {
		c := next(t, b.in.Calls)
		typed += c.Text
		if c.What == "button" {
			break
		}
	}
	if typed != long {
		t.Errorf("typed %q", typed)
	}
}

func TestTheMouseIsGivenBackWhenTheCaptureStops(t *testing.T) {
	b := together(t)
	ctx, stop := context.WithCancel(t.Context())
	c := b.link.Capture(fake.NewCapture(desktop))
	ended := make(chan error, 1)
	go func() { ended <- c.Run(ctx, make(chan platform.Event, 1)) }()
	b.capture.Started()
	c.Grab(true)
	soon(t, "the helper holds the mouse", b.capture.Grabbed)
	stop()
	if err := next(t, ended); err != nil {
		t.Error(err)
	}
	soon(t, "the mouse is free", func() bool { return !b.capture.Grabbed() })
}

func TestTheMouseIsGivenBackWhenJaywalkCloses(t *testing.T) {
	b := together(t)
	c := b.link.Capture(fake.NewCapture(desktop))
	ended := make(chan error, 1)
	go func() { ended <- c.Run(t.Context(), make(chan platform.Event, 1)) }()
	b.capture.Started()
	c.Grab(true)
	soon(t, "the helper holds the mouse", b.capture.Grabbed)
	b.link.Close()
	if err := next(t, ended); !errors.Is(err, ErrLost) {
		t.Errorf("got %v", err)
	}
	next(t, b.served)
	if b.capture.Grabbed() {
		t.Error("the mouse is still held")
	}
}

func TestAMessageThatIsNotValidEndsTheHelper(t *testing.T) {
	for name, spoil := range map[string]func(*frame){
		"no order":      func(f *frame) { f.Order = 0 },
		"unknown order": func(f *frame) { f.Order = lastOrder + 1 },
		"text too long": func(f *frame) { f.Size = longestText + 1 },
		"broken text":   func(f *frame) { f.Size, f.Text[0] = 1, 0xFF },
	} {
		t.Run(name, func(t *testing.T) {
			near, far := net.Pipe()
			served := make(chan error, 1)
			go func() { served <- Serve(far, nil, fake.NewInjector(desktop)) }()
			if _, err := read(near); err != nil {
				t.Fatal(err)
			}
			f := frame{Order: move}
			spoil(&f)
			write(near, f)
			if err := next(t, served); err == nil {
				t.Error("it was accepted")
			}
		})
	}
}

func TestAHelperOfAnotherVersionIsRefused(t *testing.T) {
	near, far := net.Pipe()
	go write(far, frame{Order: hello, X: Version + 1})
	if _, err := Join(near); !errors.Is(err, errVersion) {
		t.Errorf("got %v", err)
	}
}

func TestACutMessageIsAnError(t *testing.T) {
	var whole bytes.Buffer
	if err := write(&whole, frame{Order: move}); err != nil {
		t.Fatal(err)
	}
	if _, err := read(bytes.NewReader(whole.Bytes()[:frameSize-1])); err == nil {
		t.Error("it was accepted")
	}
}
