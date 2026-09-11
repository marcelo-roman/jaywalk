package geom

import "testing"

func TestClamp(t *testing.T) {
	r := Rect{X: 0, Y: 0, W: 1920, H: 1080}
	for _, tc := range []struct{ in, want Point }{
		{Point{-5, 500}, Point{0, 500}},
		{Point{5000, 500}, Point{1919, 500}},
		{Point{100, -1}, Point{100, 0}},
		{Point{100, 2000}, Point{100, 1079}},
		{Point{100, 100}, Point{100, 100}},
	} {
		if got := r.Clamp(tc.in); got != tc.want {
			t.Errorf("Clamp(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestExit(t *testing.T) {
	r := Rect{X: 0, Y: 0, W: 1920, H: 1080}
	for _, tc := range []struct {
		p    Point
		side Side
	}{
		{Point{100, 100}, NoSide},
		{Point{1919, 100}, NoSide},
		{Point{1920, 100}, Right},
		{Point{-1, 100}, Left},
		{Point{100, -1}, Up},
		{Point{100, 1080}, Down},
		// A corner leaves through the edge it went furthest past.
		{Point{1930, 1085}, Right},
		{Point{1922, 1100}, Down},
	} {
		if side, _ := Exit(r, tc.p); side != tc.side {
			t.Errorf("Exit(%v) = %v, want %v", tc.p, side, tc.side)
		}
	}
}

func TestExitOnOffsetDesktop(t *testing.T) {
	// A second monitor to the left puts the origin at a negative x.
	r := Rect{X: -1280, Y: 0, W: 3200, H: 1080}
	if side, _ := Exit(r, Point{-1281, 10}); side != Left {
		t.Errorf("want Left, got %v", side)
	}
	if side, _ := Exit(r, Point{-1280, 10}); side != NoSide {
		t.Errorf("want NoSide at the very edge, got %v", side)
	}
}

func TestEntryKeepsTheRelativePosition(t *testing.T) {
	from := Rect{X: 0, Y: 0, W: 1920, H: 1080}
	to := Rect{X: 0, Y: 0, W: 1280, H: 800}

	// A entrada fica um pouco para dentro da borda, nao colada nela.
	got := Entry(from, Point{1919, 540}, Right, to)
	if got.X < 4 || got.X > to.W/20 {
		t.Errorf("entrou em x = %d, esperava um pouco para dentro da borda esquerda", got.X)
	}
	if want := int32(399); got.Y != want {
		t.Errorf("y = %d, want %d", got.Y, want)
	}

	top := Entry(from, Point{0, 0}, Right, to)
	if top.Y != 0 {
		t.Errorf("the top corner should stay at the top, got %d", top.Y)
	}
	bottom := Entry(from, Point{0, 1079}, Right, to)
	if bottom.Y != 799 {
		t.Errorf("the bottom corner should stay at the bottom, got %d", bottom.Y)
	}
}

func TestEntradaLongeDaBorda(t *testing.T) {
	// Uma tremida de poucos pixels no sentido contrario nao pode devolver o
	// ponteiro para a tela de onde ele veio.
	from := Rect{X: 0, Y: 0, W: 1920, H: 2160}
	to := Rect{X: -1920, Y: 0, W: 3840, H: 2160}
	p := Entry(from, Point{1919, 1000}, Right, to)
	tremida := Point{X: p.X - 3, Y: p.Y}
	if side, _ := Exit(to, tremida); side != NoSide {
		t.Fatalf("tres pixels para tras ja saem da tela: entrou em %v, saiu por %v", p, side)
	}
}

func TestEntryIsAlwaysInside(t *testing.T) {
	from := Rect{X: 0, Y: 0, W: 1920, H: 1080}
	to := Rect{X: -100, Y: -50, W: 640, H: 480}
	for _, side := range Sides {
		for _, p := range []Point{{0, 0}, {1919, 1079}, {960, 540}} {
			if got := Entry(from, p, side, to); !to.Contains(got) {
				t.Errorf("Entry(%v, %v) = %v, outside %v", p, side, got, to)
			}
		}
	}
}

func TestOppositeSides(t *testing.T) {
	for _, s := range Sides {
		if s.Opposite().Opposite() != s {
			t.Errorf("%v is not its own opposite twice", s)
		}
	}
}
