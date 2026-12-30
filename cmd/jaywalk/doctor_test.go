package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestReportSecretSaysFoundWhenItIsThere(t *testing.T) {
	var b bytes.Buffer
	reportSecret(&b, load(t, serverYAML))

	if !strings.Contains(b.String(), "secret  found") {
		t.Errorf("output was %q", b.String())
	}
}

func TestReportSecretSaysWhereItLooked(t *testing.T) {
	var b bytes.Buffer
	reportSecret(&b, load(t, "name: srv\nsecret_file: nowhere/secret\n"))

	out := b.String()
	if !strings.Contains(out, "MISSING") {
		t.Fatalf("output was %q", out)
	}
	if !strings.Contains(out, filepath.Join("nowhere", "secret")) {
		t.Errorf("the message should name the path it wanted, got %q", out)
	}
}

func TestReportLayoutListsEveryLink(t *testing.T) {
	var b bytes.Buffer
	reportLayout(&b, load(t, serverYAML))

	out := b.String()
	for _, want := range []string{"srv", "cli", "cli right of srv", "srv left of cli"} {
		if !strings.Contains(out, want) {
			t.Errorf("wanted %q in:\n%s", want, out)
		}
	}
}

func TestReportLayoutSaysNothingWithoutScreens(t *testing.T) {
	var b bytes.Buffer
	reportLayout(&b, load(t, "name: cli\nsecret_file: secret\nclient:\n  connect: auto\n"))

	if b.Len() != 0 {
		t.Errorf("a client has no layout to report, got %q", b.String())
	}
}

func TestReportLayoutReportsABrokenOne(t *testing.T) {
	var b bytes.Buffer
	reportLayout(&b, load(t, "name: srv\nsecret_file: secret\nserver:\n  screens:\n    srv:\n      sideways: cli\n"))

	if !strings.Contains(b.String(), "BROKEN") {
		t.Errorf("a nonsense side should be reported, got %q", b.String())
	}
}
