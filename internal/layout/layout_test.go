package layout

import (
	"testing"

	"github.com/marcelo-roman/jaywalk/internal/geom"
)

func at(x, y, w, h int32) geom.Rect { return geom.Rect{X: x, Y: y, W: w, H: h} }

func deskOf(places map[string]geom.Rect) *Desk {
	d := New()
	for name, r := range places {
		d.Put(name, r)
	}
	return d
}

func anybody(string) bool { return true }

func sound(t *testing.T, d *Desk) {
	t.Helper()
	names := d.Names()
	for i, a := range names {
		alone := len(names) > 1
		for j, b := range names {
			if i == j {
				continue
			}
			if over(d.places[a], d.places[b]) {
				t.Errorf("%s %v is over %s %v", a, d.places[a], b, d.places[b])
			}
			alone = alone && !touching(d.places[a], d.places[b])
		}
		if alone {
			t.Errorf("%s %v touches nobody: %v", a, d.places[a], d.places)
		}
	}
}

func TestThePointerFollowsTheDrawing(t *testing.T) {
	d := deskOf(map[string]geom.Rect{
		"desk": at(0, 0, 1920, 1080),
		"low":  at(1920, 540, 1280, 800),
		"high": at(1920, -260, 1280, 800),
		"left": at(-1000, 200, 1000, 500),
	})
	for _, c := range []struct {
		side geom.Side
		y    int32
		want string
		land geom.Point
	}{
		{geom.Right, 100, "high", geom.Point{X: 1920, Y: 100}},
		{geom.Right, 700, "low", geom.Point{X: 1920, Y: 700}},
		{geom.Left, 300, "left", geom.Point{X: -1, Y: 300}},
		{geom.Left, 1000, "left", geom.Point{X: -1, Y: 699}},
	} {
		x := int32(1919)
		if c.side == geom.Left {
			x = 0
		}
		got, land, ok := d.Next("desk", c.side, geom.Point{X: x, Y: c.y}, anybody)
		if !ok || got != c.want || land != c.land {
			t.Errorf("%v at %d: got %q %v %v, want %q %v", c.side, c.y, got, land, ok, c.want, c.land)
		}
	}
	if got, _, ok := d.Next("desk", geom.Up, geom.Point{X: 900}, anybody); ok {
		t.Errorf("nobody is above, got %q", got)
	}
}

func TestAScreenThatIsAwayIsPassedOver(t *testing.T) {
	d := deskOf(map[string]geom.Rect{"a": at(0, 0, 100, 100), "b": at(100, 0, 100, 100), "c": at(200, 0, 100, 100)})
	awake := func(name string) bool { return name != "b" }
	if got, _, ok := d.Next("a", geom.Right, geom.Point{X: 99, Y: 50}, awake); !ok || got != "c" {
		t.Errorf("got %q %v", got, ok)
	}
	if got, _, ok := d.Next("c", geom.Left, geom.Point{X: 200, Y: 50}, awake); !ok || got != "a" {
		t.Errorf("got %q %v", got, ok)
	}
}

func TestDockingTakesTheNearestPlace(t *testing.T) {
	d := deskOf(map[string]geom.Rect{"desk": at(0, 0, 1920, 1080), "note": at(1920, 0, 1280, 800)})
	for name, c := range map[string]struct{ want, got geom.Rect }{
		"far to the right":    {at(4000, 420, 1280, 800), at(1920, 420, 1280, 800)},
		"aligned at the top":  {at(2300, 40, 1280, 800), at(1920, 0, 1280, 800)},
		"aligned at the foot": {at(2300, 250, 1280, 800), at(1920, 280, 1280, 800)},
		"left":                {at(-1500, 500, 1280, 800), at(-1280, 500, 1280, 800)},
		"above":               {at(300, -900, 1280, 800), at(320, -800, 1280, 800)},
		"on top of the desk":  {at(1500, 500, 1280, 800), at(1920, 500, 1280, 800)},
		"off the corner":      {at(2500, 2000, 1280, 800), at(1920, 880, 1280, 800)},
	} {
		if got := d.Dock("note", c.want); got != c.got {
			t.Errorf("%s: %v docked at %v, want %v", name, c.want, got, c.got)
		}
	}
}

func TestNoPlaceIsRefused(t *testing.T) {
	for x := int32(-6000); x <= 6000; x += 470 {
		for y := int32(-4000); y <= 4000; y += 330 {
			d := deskOf(map[string]geom.Rect{
				"a": at(0, 0, 1920, 1080), "b": at(1920, 0, 1280, 800), "c": at(3200, 0, 1536, 864), "d": at(0, 1080, 2560, 1440),
			})
			for _, name := range []string{"a", "b", "d"} {
				r, _ := d.Place(name)
				d.Move(name, at(x, y, r.W, r.H), "a")
				sound(t, d)
			}
			if t.Failed() {
				t.Fatalf("moved to %d,%d", x, y)
			}
		}
	}
}

func TestTakingTheMiddleOneAwayClosesTheHole(t *testing.T) {
	d := deskOf(map[string]geom.Rect{"a": at(0, 0, 100, 100), "b": at(100, 0, 100, 100), "c": at(200, 0, 100, 100)})
	d.Remove("b")
	d.Gather("a")
	if got := d.places["c"]; got != at(100, 0, 100, 100) {
		t.Errorf("c is at %v", got)
	}
}

func TestResizingKeepsTheNeighbours(t *testing.T) {
	d, err := FromLinks(map[string]map[string]string{"desk": {"right": "note", "left": "mac"}, "note": {"right": "tv"}}, "desk")
	if err != nil {
		t.Fatal(err)
	}
	if !d.Resize("desk", map[string]Size{"desk": {2560, 1440}, "note": {1280, 800}, "tv": {3840, 2160}, "stranger": {1, 1}}) {
		t.Fatal("something changed")
	}
	sound(t, d)
	if got := d.places["note"]; got != at(2560, 320, 1280, 800) {
		t.Errorf("note is at %v, want it in the middle of the right side", got)
	}
	if got, _, _ := d.Next("note", geom.Right, geom.Point{X: 3839, Y: 700}, anybody); got != "tv" {
		t.Errorf("tv is not on the right of note, %q is", got)
	}
	if d.Resize("desk", map[string]Size{"desk": {2560, 1440}}) {
		t.Error("nothing changed")
	}
}

func TestResizingKeepsTheAlignment(t *testing.T) {
	d := deskOf(map[string]geom.Rect{"desk": at(0, 0, 1920, 1080), "top": at(1920, 0, 1280, 800), "foot": at(-1280, 280, 1280, 800)})
	d.Resize("desk", map[string]Size{"desk": {2560, 1440}})
	if got := d.places["top"]; got != at(2560, 0, 1280, 800) {
		t.Errorf("top is at %v", got)
	}
	if got := d.places["foot"]; got != at(-1280, 640, 1280, 800) {
		t.Errorf("foot is at %v", got)
	}
}

func TestLinksBecomeADrawing(t *testing.T) {
	d, err := FromLinks(map[string]map[string]string{
		"mba": {"right": "dell"}, "dell": {"down": "studio"}, "island": {},
	}, "mba")
	if err != nil {
		t.Fatal(err)
	}
	sound(t, d)
	if got := d.places["studio"]; got != at(1920, 1080, 1920, 1080) {
		t.Errorf("studio is at %v", got)
	}
	if !d.Has("island") {
		t.Error("the screen that nobody links to is lost")
	}
}

func TestWrongLinksAreExplained(t *testing.T) {
	for name, links := range map[string]map[string]map[string]string{
		"side": {"a": {"rigth": "b"}},
		"self": {"a": {"right": "a"}},
	} {
		if _, err := FromLinks(links, "a"); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestLinksInACircleAreDrawnAnyway(t *testing.T) {
	d, err := FromLinks(map[string]map[string]string{"a": {"right": "b"}, "b": {"right": "a", "up": "c"}, "c": {"left": "a"}}, "a")
	if err != nil {
		t.Fatal(err)
	}
	sound(t, d)
}

func TestManyNewScreensFindAPlace(t *testing.T) {
	d := deskOf(map[string]geom.Rect{"srv": at(0, 0, 1920, 1080)})
	for i := range 12 {
		d.Add("srv", map[string]geom.Rect{string(rune('a' + i)): at(0, 0, 1280, 800)})
		sound(t, d)
	}
}

func TestMonitorsOfAMachineArriveTogether(t *testing.T) {
	d := deskOf(map[string]geom.Rect{"srv": at(0, 0, 1920, 1080)})
	d.Add("srv", map[string]geom.Rect{"note": at(-1920, 442, 1920, 1080), "note-2": at(0, 0, 1920, 2160)})
	a, b := d.places["note"], d.places["note-2"]
	if b.X-a.X != 1920 || a.Y-b.Y != 442 {
		t.Errorf("the monitors came apart: %v %v", a, b)
	}
	if a.X != 1920 {
		t.Errorf("they should be on the right of the server, note is at %v", a)
	}
}

func TestSameIgnoresWhereTheDrawingIs(t *testing.T) {
	a := deskOf(map[string]geom.Rect{"a": at(0, 0, 10, 10), "b": at(10, 0, 10, 10)})
	b := deskOf(map[string]geom.Rect{"a": at(5, 5, 10, 10), "b": at(15, 5, 10, 10)})
	c := deskOf(map[string]geom.Rect{"a": at(5, 5, 10, 10), "b": at(15, 6, 10, 10)})
	if !a.Same(b) || a.Same(c) || a.Same(New()) {
		t.Error("wrong comparison")
	}
}

func BenchmarkDock(b *testing.B) {
	d := New()
	d.Put("srv", geom.Rect{})
	for i := range 8 {
		d.Add("srv", map[string]geom.Rect{string(rune('a' + i)): at(0, 0, 1280, 800)})
	}
	for b.Loop() {
		d.Dock("a", at(2000, 900, 1280, 800))
	}
}

func TestAScreenTakenFarAwayIsSwitchedOff(t *testing.T) {
	d := deskOf(map[string]geom.Rect{"a": at(0, 0, 1920, 1080), "b": at(1920, 0, 1920, 1080), "c": at(3840, 0, 1920, 1080)})
	d.Drag("b", at(1920, 2600, 1920, 1080), "a")
	if !d.Apart("b") || d.Apart("a") || d.Apart("c") {
		t.Fatalf("only b should be off: %v", d.apart)
	}
	if got, _, ok := d.Next("a", geom.Right, geom.Point{X: 1919, Y: 500}, anybody); !ok || got != "c" {
		t.Errorf("the pointer should reach c, got %q %v", got, ok)
	}
	if c, _ := d.Place("c"); c.X != 1920 {
		t.Errorf("c should close the gap that b left, it is at %v", c)
	}
	if got, _, ok := d.Next("a", geom.Down, geom.Point{X: 1919, Y: 1079}, anybody); ok {
		t.Errorf("a screen that is off has no border, got %q", got)
	}
	if _, _, ok := d.Next("b", geom.Up, geom.Point{X: 2000, Y: 2600}, anybody); ok {
		t.Error("there is no way out of a screen that is off")
	}
	d.Drag("b", at(-1900, 100, 1920, 1080), "a")
	if got, _, ok := d.Next("a", geom.Left, geom.Point{X: 0, Y: 500}, anybody); d.Apart("b") || !ok || got != "b" {
		t.Errorf("b came back beside a, got %q %v", got, ok)
	}
	sound(t, d)
}

func TestAScreenThatIsOffStaysWhereItWasLeft(t *testing.T) {
	d := deskOf(map[string]geom.Rect{"a": at(0, 0, 1920, 1080), "b": at(1920, 0, 1920, 1080), "c": at(-1920, 0, 1920, 1080)})
	d.Drag("b", at(9000, 9000, 1920, 1080), "a")
	before, _ := d.Place("b")
	if before.X > 1920+farthest || before.Y > 1080+farthest {
		t.Errorf("it is too far to be seen: %v", before)
	}
	d.Gather("a")
	d.Resize("a", map[string]Size{"c": {2560, 1440}})
	if after, _ := d.Place("b"); after != before || !d.Apart("b") {
		t.Errorf("it went from %v to %v", before, after)
	}
	d.Move("c", at(before.X, before.Y-1080, 2560, 1440), "a")
	b, _ := d.Place("b")
	if c, _ := d.Place("c"); over(b, c) {
		t.Errorf("c %v covers b %v", c, b)
	}
	other := d.Clone()
	if other.Part("b", false); other.Same(d) {
		t.Error("a screen that is on is not the same desk")
	}
}

func TestAScreenPutAsideIsOffAndLeavesNoHole(t *testing.T) {
	d := New()
	d.Put("a", geom.Rect{W: 1920, H: 1080})
	d.Put("b", geom.Rect{X: 1920, W: 1920, H: 1080})
	d.Put("c", geom.Rect{X: 3840, W: 1920, H: 1080})
	d.Aside("b", "a")
	if !d.Apart("b") || d.Apart("a") || d.Apart("c") {
		t.Fatal("only b is off")
	}
	open := func(string) bool { return true }
	if next, _, ok := d.Next("a", geom.Right, geom.Point{X: 1919, Y: 500}, open); !ok || next != "c" {
		t.Errorf("c takes the place of b, got %q %v", next, ok)
	}
	b, _ := d.Place("b")
	for _, other := range []string{"a", "c"} {
		if r, _ := d.Place(other); over(b, r) || touching(b, r) {
			t.Errorf("b at %v is against %s at %v", b, other, r)
		}
	}
	before := d.Clone()
	if d.Aside("a", "a"); !d.Same(before) {
		t.Error("the screen of the server stays")
	}
}

func TestTheScreenOfTheServerCannotBeSwitchedOffByDragging(t *testing.T) {
	d := deskOf(map[string]geom.Rect{"a": at(0, 0, 1920, 1080), "b": at(1920, 0, 1920, 1080)})
	if d.Drag("a", at(9000, 9000, 1920, 1080), "a"); d.Apart("a") {
		t.Error("the server is off")
	}
	sound(t, d)
}

func TestAMachineNameThatReadsAsAMonitorOfAnother(t *testing.T) {
	known := []string{"media", "laptop", "study-3", "pc-1"}
	for name, want := range map[string]string{
		"note": "", "laptop": "", "laptop-2": "laptop", "laptop-10": "laptop", "study": "study-3", "study-3": "", "study-2": "",
		"laptop-1": "", "laptop-02": "", "laptop-x": "", "office-2": "", "pc": "", "-2": "",
	} {
		if got := Clash(name, known); got != want {
			t.Errorf("%q: clashes with %q, want %q", name, got, want)
		}
	}
	for screen, want := range map[string]string{"note-2": "note", "note-12": "note", "note": "", "note-1": "", "note-0": "", "note-+2": "", "a-b-3": "a-b"} {
		machine, part := WholeOf(screen)
		if part != (want != "") || part && machine != want {
			t.Errorf("%q: got %q %v", screen, machine, part)
		}
	}
	for i := range 4 {
		if machine, part := WholeOf(PartOf("note", i)); machine != "note" || part != (i > 0) {
			t.Errorf("monitor %d: got %q %v", i, machine, part)
		}
	}
}
