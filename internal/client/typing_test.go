package client

import (
	"io"
	"log/slog"
	"reflect"
	"testing"

	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/platform"
	"github.com/marcelo-roman/jaywalk/internal/platform/fake"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

func typistClient(t *testing.T, same bool) (*Client, *fake.Injector) {
	t.Helper()
	in := fake.NewInjector(desktop)
	c, err := New(Options{
		Name: "cli", Secret: []byte("s"), SameCharacters: same,
		Injector: &fake.Typist{
			Injector: in,
			Keys:     map[hid.Usage]string{hid.A: "a", hid.Z: "y", hid.Y: "z", hid.Semicolon: ";", hid.Quote: "'", hid.Grave: "^"},
			Dead:     map[hid.Usage]bool{hid.Grave: true},
		},
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	c.here = true
	return c, in
}

func typed(t *testing.T, same bool, keys ...wire.Key) []string {
	t.Helper()
	c, in := typistClient(t, same)
	for _, k := range keys {
		k.Down = true
		c.replay(nil, k)
		c.replay(nil, wire.Key{Usage: k.Usage, Mods: k.Mods})
	}
	names := map[hid.Usage]string{hid.A: "A", hid.Z: "Z", hid.Y: "Y", hid.Semicolon: "Semicolon", hid.Quote: "Quote", hid.Grave: "Grave", hid.Enter: "Enter", hid.LeftCtrl: "Ctrl", hid.LeftShift: "Shift", hid.RightAlt: "AltGr"}
	var out []string
	for _, c := range calls(t, in) {
		switch {
		case c.What == "text":
			out = append(out, "text "+c.Text)
		case c.Down:
			out = append(out, "+"+names[c.Usage])
		default:
			out = append(out, "-"+names[c.Usage])
		}
	}
	return out
}

func TestTheSameCharacterComesOutOnAnotherKeyboard(t *testing.T) {
	for name, c := range map[string]struct {
		keys []wire.Key
		want []string
	}{
		"same key on both":           {[]wire.Key{{Usage: hid.A, Text: "a"}}, []string{"+A", "-A"}},
		"another character":          {[]wire.Key{{Usage: hid.Semicolon, Text: "ç"}}, []string{"text ç"}},
		"no character":               {[]wire.Key{{Usage: hid.Enter}}, []string{"+Enter", "-Enter"}},
		"accent only on the server":  {[]wire.Key{{Usage: hid.Quote, Text: "´", Dead: true}, {Usage: hid.A, Text: "á"}}, []string{"text á"}},
		"accent on both":             {[]wire.Key{{Usage: hid.Grave, Text: "^", Dead: true}, {Usage: hid.A, Text: "â"}, {Usage: hid.A, Text: "a"}}, []string{"+Grave", "-Grave", "+A", "-A", "+A", "-A"}},
		"shortcut follows the sign":  {[]wire.Key{{Usage: hid.Z, Text: "z", Mods: hid.ModLeftCtrl}}, []string{"+Ctrl", "+Y", "-Y"}},
		"shift stays for the others": {[]wire.Key{{Usage: hid.Quote, Text: "`", Mods: hid.ModLeftShift}}, []string{"+Shift", "text `"}},
	} {
		if got := typed(t, true, c.keys...); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

func TestAltIsNotTappedAfterACharacterOfAltGr(t *testing.T) {
	c, in := typistClient(t, true)
	for _, k := range []wire.Key{
		{Usage: hid.RightAlt, Down: true, Mods: hid.ModRightAlt},
		{Usage: hid.Y, Down: true, Mods: hid.ModRightAlt, Text: "/"},
		{Usage: hid.Y, Mods: hid.ModRightAlt},
		{Usage: hid.Quote, Down: true, Mods: hid.ModRightAlt, Text: "{"},
		{Usage: hid.RightAlt},
		{Usage: hid.Quote},
		{Usage: hid.A, Down: true, Text: "a"},
	} {
		c.replay(nil, k)
	}
	alt, texts := 0, ""
	for _, call := range calls(t, in) {
		texts += call.Text
		if call.What == "key" && call.Usage == hid.RightAlt && call.Down {
			alt++
		}
	}
	if alt != 1 || texts != "/{" || c.mods != 0 {
		t.Errorf("Alt went down %d times, typed %q, still held %#x", alt, texts, c.mods)
	}
}

func TestAltGrStillWorksWithAKeyThatTypesNothing(t *testing.T) {
	c, in := typistClient(t, true)
	c.replay(nil, wire.Key{Usage: hid.RightAlt, Down: true, Mods: hid.ModRightAlt})
	c.replay(nil, wire.Key{Usage: hid.Y, Down: true, Mods: hid.ModRightAlt, Text: "/"})
	calls(t, in)
	c.replay(nil, wire.Key{Usage: hid.Enter, Down: true, Mods: hid.ModRightAlt})
	got := calls(t, in)
	if len(got) != 2 || got[0].Usage != hid.RightAlt || got[1].Usage != hid.Enter {
		t.Errorf("got %v", got)
	}
}

func TestPhysicalKeysStayAsTheyAre(t *testing.T) {
	got := typed(t, false, wire.Key{Usage: hid.Semicolon, Text: "ç"})
	if want := []string{"+Semicolon", "-Semicolon"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAPausedClientReplaysNothing(t *testing.T) {
	c, in := typistClient(t, true)
	c.Pause(true)
	c.replay(nil, wire.Key{Usage: hid.A, Down: true})
	c.here = false
	c.enter(nil, wire.Enter{AreaW: 10, AreaH: 10})
	if got := calls(t, in); len(got) != 0 || c.here {
		t.Errorf("got %v, here is %v", got, c.here)
	}
}

func TestTheLockKeysFollowTheServer(t *testing.T) {
	in := &fake.LockInjector{Injector: fake.NewInjector(desktop), On: platform.CapsLock}
	c, err := New(Options{Name: "cli", Secret: []byte("s"), Injector: in, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	if err != nil {
		t.Fatal(err)
	}
	conn := pipe(t)
	c.enter(conn, wire.Enter{AreaW: 10, AreaH: 10})
	if in.On != platform.CapsLock {
		t.Errorf("a server that says nothing about them changed them to %b", in.On)
	}
	c.enter(conn, wire.Enter{AreaW: 10, AreaH: 10, HasLocks: true, Locks: uint8(platform.NumLock)})
	if in.On != platform.NumLock {
		t.Errorf("got %b", in.On)
	}
}
