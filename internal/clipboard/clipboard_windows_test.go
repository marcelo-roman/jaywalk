package clipboard

import (
	"os"
	"reflect"
	"testing"
)

func TestTheClipboardOfWindows(t *testing.T) {
	if os.Getenv("JAYWALK_CLIPBOARD") == "" {
		t.Skip("JAYWALK_CLIPBOARD is not set: this test replaces what is in the clipboard")
	}
	b, err := New()
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]Content{
		"text":  {Formats: []Format{{Text, []byte("café 👋\r\nsecond line")}, {"HTML Format", []byte("Version:0.9\r\n<b>a</b>\x00")}}},
		"files": {Files: []string{`C:\Windows\win.ini`, `C:\Windows\System32`}},
	} {
		if err := b.Write(c); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got, err := b.Read()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !reflect.DeepEqual(got, c) {
			t.Errorf("%s: wrote %q, read %q", name, c, got)
		}
	}
}
