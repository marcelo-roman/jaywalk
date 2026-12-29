package setup

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/marcelo-roman/jaywalk/internal/config"
)

func screens(names ...string) []Screen {
	out := make([]Screen, 0, len(names))
	for i, n := range names {
		out = append(out, Screen{Name: n, X: i, Y: 0})
	}
	return out
}

func TestServerIsDecidedByTheRole(t *testing.T) {
	if !(State{Role: "server"}).Server() {
		t.Error("a server state should say so")
	}
	if (State{Role: "client"}).Server() {
		t.Error("a client state should not")
	}
}

func TestAtFindsTheScreenOnACell(t *testing.T) {
	s := State{Screens: screens("mba", "dell")}
	got := s.At(1, 0)
	if got == nil || got.Name != "dell" {
		t.Fatalf("wanted dell at 1,0, got %v", got)
	}
	if s.At(5, 5) != nil {
		t.Error("an empty cell should hold nobody")
	}
}

func TestAddPutsAScreenOnTheFirstFreeCell(t *testing.T) {
	s := State{Screens: []Screen{{Name: "mba", X: 0, Y: 0}}}
	if !s.Add("dell") {
		t.Fatal("dell should have been added")
	}
	got := s.At(1, 0)
	if got == nil || got.Name != "dell" {
		t.Fatalf("dell should sit on the first free cell, screens are %v", s.Screens)
	}
}

func TestAddRefusesAnExistingName(t *testing.T) {
	s := State{Screens: screens("mba")}
	if s.Add("mba") {
		t.Error("the same screen must not be added twice")
	}
	if len(s.Screens) != 1 {
		t.Errorf("screens are %v", s.Screens)
	}
}

func TestAddGivesUpWhenTheBoardIsFull(t *testing.T) {
	var s State
	for y := 0; y < Rows; y++ {
		for x := 0; x < Cols; x++ {
			s.Screens = append(s.Screens, Screen{Name: string(rune('a' + y*Cols + x)), X: x, Y: y})
		}
	}
	if s.Add("one-too-many") {
		t.Error("a full board has nowhere to put another screen")
	}
}

func TestRemoveTakesOnlyTheNamedScreen(t *testing.T) {
	s := State{Screens: screens("mba", "dell", "studio")}
	s.Remove("dell")

	if s.Has("dell") {
		t.Error("dell should be gone")
	}
	if !s.Has("mba") || !s.Has("studio") {
		t.Errorf("the others should have stayed, got %v", s.Screens)
	}
}

func TestRemoveOfSomethingAbsentChangesNothing(t *testing.T) {
	s := State{Screens: screens("mba")}
	s.Remove("nobody")
	if len(s.Screens) != 1 {
		t.Errorf("screens are %v", s.Screens)
	}
}

func TestMoveToAFreeCell(t *testing.T) {
	s := State{Screens: []Screen{{Name: "mba", X: 0, Y: 0}}}
	s.Move("mba", 2, 1)

	if got := s.At(2, 1); got == nil || got.Name != "mba" {
		t.Fatalf("mba should have moved, screens are %v", s.Screens)
	}
}

func TestMoveOntoAnotherScreenSwapsThem(t *testing.T) {
	s := State{Screens: []Screen{{Name: "mba", X: 0, Y: 0}, {Name: "dell", X: 1, Y: 0}}}
	s.Move("mba", 1, 0)

	if got := s.At(1, 0); got == nil || got.Name != "mba" {
		t.Fatalf("mba should now be at 1,0, screens are %v", s.Screens)
	}
	if got := s.At(0, 0); got == nil || got.Name != "dell" {
		t.Fatalf("dell should have taken the cell mba left, screens are %v", s.Screens)
	}
}

func TestMoveOfSomethingAbsentChangesNothing(t *testing.T) {
	s := State{Screens: screens("mba")}
	s.Move("nobody", 3, 3)

	if got := s.At(0, 0); got == nil || got.Name != "mba" {
		t.Errorf("screens are %v", s.Screens)
	}
}

func TestLinksFollowTheGrid(t *testing.T) {
	got := links([]Screen{
		{Name: "mba", X: 0, Y: 0},
		{Name: "dell", X: 1, Y: 0},
		{Name: "studio", X: 1, Y: 1},
	})
	if got["mba"]["right"] != "dell" {
		t.Errorf("dell should be right of mba, got %v", got["mba"])
	}
	if got["dell"]["left"] != "mba" {
		t.Errorf("mba should be left of dell, got %v", got["dell"])
	}
	if got["dell"]["down"] != "studio" {
		t.Errorf("studio should be below dell, got %v", got["dell"])
	}
	if got["studio"]["up"] != "dell" {
		t.Errorf("dell should be above studio, got %v", got["studio"])
	}
}

func TestAGapMeansNoLink(t *testing.T) {
	got := links([]Screen{{Name: "mba", X: 0, Y: 0}, {Name: "far", X: 3, Y: 0}})
	if len(got["mba"]) != 0 {
		t.Errorf("nothing is next to mba, got %v", got["mba"])
	}
}

func TestOfTextReadsAnArrangement(t *testing.T) {
	got := OfText("mba>right>dell\ndell>left>mba\n", "mba")
	if len(got) != 2 {
		t.Fatalf("wanted two screens, got %v", got)
	}
	byName := map[string]Screen{}
	for _, s := range got {
		byName[s.Name] = s
	}
	if byName["dell"].X <= byName["mba"].X {
		t.Errorf("dell should sit to the right of mba, got %v", got)
	}
}

func TestOfTextKeepsALoneScreen(t *testing.T) {
	got := OfText("mba>>\n", "mba")
	if len(got) != 1 || got[0].Name != "mba" {
		t.Fatalf("a screen with no neighbour still belongs, got %v", got)
	}
}

func TestOfTextIgnoresRubbishLines(t *testing.T) {
	got := OfText("\nnot a link\nmba>right>dell\n   \n", "mba")
	if len(got) != 2 {
		t.Errorf("wanted the one good line to stand, got %v", got)
	}
}

func TestOfTextOfNothingIsNothing(t *testing.T) {
	if got := OfText("", ""); got != nil {
		t.Errorf("wanted nothing, got %v", got)
	}
}

func TestSaveRefusesAnUnnamedMachine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jaywalk.yaml")
	if err := Save(path, State{Role: "client"}); err == nil {
		t.Fatal("a machine with no name cannot be written")
	}
}

func TestSaveWritesTheLayoutOfAServer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "jaywalk.yaml")

	err := Save(path, State{
		Name:    "mba",
		Role:    "server",
		Screens: []Screen{{Name: "mba", X: 0, Y: 0}, {Name: "dell", X: 1, Y: 0}},
	})
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Screens["mba"]["right"] != "dell" {
		t.Errorf("the layout should have been written, got %v", cfg.Server.Screens)
	}
}

func TestSaveKeepsTheNameOutOfTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jaywalk.yaml")
	if err := Save(path, State{Name: "mba", Role: "client", Connect: "auto"}); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) == "" {
		t.Fatal("the file is empty")
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Name != "" {
		t.Errorf("the name comes from the machine, it should not be pinned in the file, got %q", cfg.Name)
	}
}

func TestSaveThenLoadKeepsTheClientAddress(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jaywalk.yaml")
	if err := Save(path, State{Name: "mba", Role: "client", Connect: "10.0.0.1"}); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Connect != "10.0.0.1" {
		t.Errorf("connect came back as %q", got.Connect)
	}
	if got.Server() {
		t.Error("a file with only a client section is a client")
	}
}

func TestJoinedNeedsEveryScreenToTouchAnother(t *testing.T) {
	for name, c := range map[string]struct {
		screens []Screen
		want    bool
	}{
		"alone":    {[]Screen{{"a", 2, 1}}, true},
		"line":     {[]Screen{{"a", 0, 0}, {"b", 1, 0}, {"c", 2, 0}}, true},
		"corner":   {[]Screen{{"a", 0, 0}, {"b", 1, 1}}, false},
		"apart":    {[]Screen{{"a", 0, 0}, {"b", 1, 0}, {"c", 3, 0}}, false},
		"L shaped": {[]Screen{{"a", 0, 0}, {"b", 1, 0}, {"c", 1, 1}}, true},
	} {
		if got := (State{Screens: c.screens}).Joined(); got != c.want {
			t.Errorf("%s: joined is %v", name, got)
		}
	}
}

func TestCenterKeepsTheArrangement(t *testing.T) {
	before := []Screen{{"a", 0, 0}, {"b", 1, 0}, {"c", 1, 1}}
	after := Center(before)
	if after[0] != (Screen{"a", 1, 0}) {
		t.Errorf("a went to %v", after[0])
	}
	if !SameArrangement(before, after) {
		t.Error("the screens are beside the same ones")
	}
	if SameArrangement(before, []Screen{{"a", 0, 0}, {"b", 1, 0}, {"c", 0, 1}}) {
		t.Error("c moved to under a")
	}
	if len(Center(nil)) != 0 {
		t.Error("nothing to center")
	}
}

func TestGatherClosesTheHoleLeftByAScreen(t *testing.T) {
	s := State{Screens: []Screen{{"a", 0, 1}, {"b", 1, 1}, {"c", 2, 1}}}
	s.Remove("b")
	s.Gather()
	if !s.Joined() || len(s.Screens) != 2 {
		t.Fatalf("screens are %v", s.Screens)
	}
	if got := s.At(1, 1); got == nil || got.Name != "c" {
		t.Errorf("c should stay on the right of a, screens are %v", s.Screens)
	}
}
