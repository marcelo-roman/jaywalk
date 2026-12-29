package server

import (
	"testing"

	"github.com/marcelo-roman/pointerdeck/internal/geom"
)

func TestOneMonitorTakesTheMachineName(t *testing.T) {
	ses := &session{
		name:   "note",
		bounds: geom.Rect{W: 1920, H: 1080},
	}
	screens := screensOf(ses)
	if len(screens) != 1 {
		t.Fatalf("a one-monitor machine offered %d screens", len(screens))
	}
	if _, ok := screens["note"]; !ok {
		t.Fatalf("the screen should take the machine name, got %v", screens)
	}
}

func TestEachMonitorBecameAScreen(t *testing.T) {

	ses := &session{
		name:   "note",
		bounds: geom.Rect{X: -1920, W: 3840, H: 2160},
		monitors: []geom.Rect{
			{X: -1920, Y: 442, W: 1920, H: 1080},
			{X: 0, Y: 0, W: 1920, H: 2160},
		},
	}
	screens := screensOf(ses)
	if len(screens) != 2 {
		t.Fatalf("wanted two screens, got %v", screens)
	}
	if area, ok := screens["note-1"]; !ok || area.X != -1920 {
		t.Errorf("note-1 = %v", area)
	}
	if area, ok := screens["note-2"]; !ok || area.W != 1920 || area.H != 2160 {
		t.Errorf("note-2 = %v", area)
	}
}
