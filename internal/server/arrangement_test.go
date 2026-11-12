package server

import "testing"

func TestArrangementTextIsSorted(t *testing.T) {
	got := arrangementText(map[string]map[string]string{
		"studio": {"up": "dell"},
		"dell":   {"left": "mba", "down": "studio"},
		"mba":    {"right": "dell"},
	})
	want := "dell>down>studio\ndell>left>mba\nmba>right>dell\nstudio>up>dell\n"
	if got != want {
		t.Errorf("arrangementText =\n%q\nwant\n%q", got, want)
	}
}

func TestArrangementTextMarksALoneScreen(t *testing.T) {
	got := arrangementText(map[string]map[string]string{"mba": {}})
	if got != "mba>>\n" {
		t.Errorf("a screen with no neighbour should still appear, got %q", got)
	}
}

func TestArrangementTextOfNothingIsEmpty(t *testing.T) {
	if got := arrangementText(nil); got != "" {
		t.Errorf("want empty, got %q", got)
	}
}
