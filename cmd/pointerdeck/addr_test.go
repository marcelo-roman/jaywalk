package main

import "testing"

func TestListenAddr(t *testing.T) {
	for _, c := range []struct {
		name       string
		flag, file string
		want       string
	}{
		{"flag wins over file", "0.0.0.0:9000", "10.0.0.1:24801", "0.0.0.0:9000"},
		{"file when no flag", "", "10.0.0.1:24801", "10.0.0.1:24801"},
		{"bare host gets the default port", "", "10.0.0.1", "10.0.0.1:24801"},
		{"port only is kept", ":9000", "", ":9000"},
		{"nothing means every address", "", "", ":24801"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := listenAddr(c.flag, c.file); got != c.want {
				t.Errorf("listenAddr(%q, %q) = %q, want %q", c.flag, c.file, got, c.want)
			}
		})
	}
}

func TestDialAddr(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"", ""},
		{"auto", "auto"},
		{"AUTO", "AUTO"},
		{"10.0.0.1", "10.0.0.1:24801"},
		{"10.0.0.1:9000", "10.0.0.1:9000"},
		{"mba.local", "mba.local:24801"},
	} {
		if got := dialAddr(c.in); got != c.want {
			t.Errorf("dialAddr(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestDialAddrKeepsDiscoveryWord(t *testing.T) {
	if got := dialAddr("auto"); got != "auto" {
		t.Fatalf("auto must reach the client untouched, got %q", got)
	}
}

func TestOrElse(t *testing.T) {
	if got := orElse("", "fallback"); got != "fallback" {
		t.Errorf("empty should fall back, got %q", got)
	}
	if got := orElse("value", "fallback"); got != "value" {
		t.Errorf("a value should win, got %q", got)
	}
}
