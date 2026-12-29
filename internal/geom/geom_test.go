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
	if !to.Contains(jitter) {
		t.Fatalf("three pixels back already leaves the screen: entered at %v", p)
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
