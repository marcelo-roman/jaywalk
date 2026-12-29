package layout

import (
	"testing"

	"github.com/marcelo-roman/pointerdeck/internal/geom"
)

func TestMirrorFillsTheWayBack(t *testing.T) {
	l := New()
	l.Link("mba", geom.Right, "dell")
	l.Mirror()

	if to, ok := l.Neighbor("dell", geom.Left); !ok || to != "mba" {
		t.Fatalf("dell left = %q %v, want mba", to, ok)
	}
}

func TestMirrorKeepsAnExplicitLink(t *testing.T) {
	l := New()
	l.Link("mba", geom.Right, "dell")
	l.Link("dell", geom.Left, "studio")
	l.Link("studio", geom.Right, "mba")
	l.Mirror()

	if to, _ := l.Neighbor("dell", geom.Left); to != "studio" {
		t.Fatalf("dell left = %q, want the link the config asked for", to)
	}
}

func TestValidate(t *testing.T) {
	t.Run("unknown target", func(t *testing.T) {
		l := New()
		l.Declare("mba")
		l.links["mba"][geom.Right] = "ghost"
		if err := l.Validate("mba"); err == nil {
			t.Fatal("want an error for a screen nobody declared")
		}
	})

	t.Run("unreachable", func(t *testing.T) {
		l := New()
		l.Declare("mba")
		l.Link("a", geom.Right, "b")
		if err := l.Validate("mba"); err == nil {
			t.Fatal("want an error for a screen the pointer cannot reach")
		}
	})

	t.Run("self link", func(t *testing.T) {
		l := New()
		l.Link("mba", geom.Right, "mba")
		if err := l.Validate("mba"); err == nil {
			t.Fatal("want an error for a screen linked to itself")
		}
	})

	t.Run("good", func(t *testing.T) {
		l := New()
		l.Link("mba", geom.Right, "dell")
		l.Mirror()
		if err := l.Validate("mba"); err != nil {
			t.Fatal(err)
		}
	})
}
