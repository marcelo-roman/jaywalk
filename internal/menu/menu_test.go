package menu

import "testing"

func TestNoLineIsLeftAlone(t *testing.T) {
	got := ""
	for _, i := range Tidy([]Item{Line, {Label: "a"}, Line, Line, {Label: "b"}, Line}) {
		if i.line() {
			got += "-"
		}
		got += i.Label
	}
	if got != "a-b" {
		t.Errorf("got %q", got)
	}
	if len(Tidy([]Item{Line})) != 0 {
		t.Error("only a line is no menu")
	}
}
