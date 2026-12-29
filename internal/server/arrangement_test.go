package server

import (
	"testing"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/layout"
)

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

func TestNewScreenFindsAPlaceWhenTheSidesOfTheServerAreTaken(t *testing.T) {
	l := layout.New()
	for i, side := range geom.Sides {
		l.Link("srv", side, string(rune('a'+i)))
	}
	l.Mirror()
	s := &Server{opts: Options{Name: "srv"}, layout: l}
	beside, side, ok := s.freePlace()
	if !ok || beside == "srv" {
		t.Fatalf("got %q %v %v", beside, side, ok)
	}
	l.Link(beside, side, "new")
	l.Mirror()
	if err := l.Validate("srv"); err != nil {
		t.Error(err)
	}
}
