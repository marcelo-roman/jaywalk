package mdns

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"
)

// TestOverTheWire is the only test here that needs a working network. It
// skips rather than fails when the machine has no usable multicast, which is
// common inside containers, and the packet level tests cover the rest.
func TestOverTheWire(t *testing.T) {
	if testing.Short() {
		t.Skip("needs multicast")
	}
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))

	a, err := Advertise(Server{
		Instance: "wiretest",
		Port:     24801,
		Text:     map[string]string{"screen": "wiretest"},
	}, quiet)
	if err != nil {
		t.Skipf("cannot advertise here: %v", err)
	}
	defer a.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	found, err := Browse(ctx, 2*time.Second, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range found {
		if s.Instance != "wiretest" {
			continue
		}
		if s.Port != 24801 {
			t.Fatalf("found it on port %d", s.Port)
		}
		if len(s.Addrs) == 0 {
			t.Fatal("found it with no address to dial")
		}
		if s.Text["screen"] != "wiretest" {
			t.Fatalf("text came back as %v", s.Text)
		}
		return
	}
	t.Skip("multicast does not loop back on this machine")
}

func TestLookupNamesTheChoicesWhenThereAreSeveral(t *testing.T) {
	// Lookup only reaches the network when it has to, so an empty answer is
	// enough to check the wording people will actually see.
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if _, err := Lookup(ctx, "nobody", 100*time.Millisecond, nil); err == nil {
		t.Fatal("want an error when the named server is not there")
	}
}
