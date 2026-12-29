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

		{Point{1930, 1085}, Right},
		{Point{1922, 1100}, Down},
	} {
		if side, _ := Exit(r, tc.p); side != tc.side {
			t.Errorf("Exit(%v) = %v, want %v", tc.p, side, tc.side)
		}
	}
}

func TestExitOnOffsetDesktop(t *testing.T) {

	r := Rect{X: -1280, Y: 0, W: 3200, H: 1080}
	if side, _ := Exit(r, Point{-1281, 10}); side != Left {
		t.Errorf("want Left, got %v", side)
	}
	if side, _ := Exit(r, Point{-1280, 10}); side != NoSide {
		t.Errorf("want NoSide at the very edge, got %v", side)
	}
}

func TestProjectReachesBothEnds(t *testing.T) {
	from, to := Rect{X: 0, Y: 0, W: 1920, H: 1080}, Rect{X: -100, Y: 50, W: 1280, H: 800}
	for p, want := range map[Point]Point{{0, 0}: {-100, 50}, {1919, 1079}: {1179, 849}, {0, 540}: {-100, 449}} {
		if got := Project(p, from, to); got != want {
			t.Errorf("%v became %v, want %v", p, got, want)
		}
	}
}

func TestInsideIsInsetFromTheEdge(t *testing.T) {
	to := Rect{X: -1920, Y: 0, W: 3840, H: 2160}
	p := Inside(to, Point{-1920, 1000}, Right)
	jitter := Point{X: p.X - 3, Y: p.Y}
	if side, _ := Exit(to, jitter); side != NoSide {
		t.Fatalf("three pixels back already leaves the screen: entered at %v, left by %v", p, side)
	}
}

func TestInsideIsAlwaysInside(t *testing.T) {
	to := Rect{X: -100, Y: -50, W: 640, H: 480}
	for _, side := range Sides {
		for _, p := range []Point{{-5000, -5000}, {5000, 5000}, {200, 100}} {
			if got := Inside(to, p, side); !to.Contains(got) {
				t.Errorf("Inside(%v, %v) = %v, outside %v", p, side, got, to)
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
