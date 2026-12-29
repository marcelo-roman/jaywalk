package gui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"github.com/marcelo-roman/jaywalk/internal/setup"
)

type blocks struct{}

func (blocks) size(s string, f face) (int, int) {
	wide := 0.56
	if f.Family == iconFamily {
		wide = 1
	}
	return int(float64(len([]rune(s)))*f.Size*wide + 0.99), int(f.Size*1.33 + 0.99)
}

func (b blocks) mask(s string, f face) *mask {
	w, h := b.size(s, f)
	m := &mask{W: w, H: h, Pix: make([]uint8, w*h)}
	for i := range m.Pix {
		m.Pix[i] = 255
	}
	return m
}

func serverView(lang string, scale float64) *view {
	return &view{
		words: i18n.For(lang), theme: lightTheme(defaultLightAccent), letters: blocks{}, scale: scale,
		state:  setup.State{Role: "server", Name: "mesa", Screens: []setup.Screen{{Name: "mesa", X: 1, Y: 1}, {Name: "notebook", X: 2, Y: 1}, {Name: "oficina", X: 3, Y: 1}}},
		status: Status{Link: Linked, Machines: 1, Connected: []string{"mesa", "notebook"}, Active: "notebook"},
		facts:  facts{Address: "192.168.100.100", HasSecret: true, Hotkey: "Ctrl+Alt+F12", Version: "1.0.0"},
	}
}

func clientView(lang string, scale float64) *view {
	v := serverView(lang, scale)
	v.state.Role = "client"
	v.status = Status{Link: Linked, Server: "mesa"}
	return v
}

func (v *view) find(id string) *hot {
	i := slices.IndexFunc(v.hots, func(h hot) bool { return h.ID == id })
	if i < 0 {
		return nil
	}
	return &v.hots[i]
}

func TestEverythingFitsInTheWindow(t *testing.T) {
	sizes := []box{{W: leastWidth - 16, H: leastHeight - 40}, {W: defaultWidth - 16, H: defaultHeight - 40}, {W: 1600, H: 1000}}
	for _, lang := range []string{"en", "pt-BR"} {
		for _, scale := range []float64{1, 1.25, 1.5, 2} {
			for _, size := range sizes {
				for p := range settingsPage + 1 {
					for role, v := range map[string]*view{"server": serverView(lang, scale), "client": clientView(lang, scale)} {
						v.page = p
						c := newCanvas(v.px(float64(size.W)), v.px(float64(size.H)))
						v.draw(c)
						name := fmt.Sprintf("%s %s %v %dx%d page %d", lang, role, scale, size.W, size.H, p)
						for i, h := range v.hots {
							if h.Name == "" {
								t.Errorf("%s: %s has no name", name, h.ID)
							}
							if h.Box.X < 0 || h.Box.Y < 0 || h.Box.right() > c.W || h.Box.bottom() > c.H || h.Box.W <= 0 || h.Box.H <= 0 {
								t.Errorf("%s: %s is out of the window: %+v of %dx%d", name, h.ID, h.Box, c.W, c.H)
							}
							for _, other := range v.hots[:i] {
								if overlap(h.Box, other.Box) && !strings.HasPrefix(h.ID, idRemove) {
									t.Errorf("%s: %s is over %s", name, h.ID, other.ID)
								}
							}
						}
					}
				}
			}
		}
	}
}

func overlap(a, b box) bool {
	return a.X < b.right() && b.X < a.right() && a.Y < b.bottom() && b.Y < a.bottom()
}

func drawn(v *view) *view {
	v.draw(newCanvas(v.px(980), v.px(660)))
	return v
}

func place(v *view, name string) setup.Screen {
	return v.state.Screens[slices.IndexFunc(v.state.Screens, func(s setup.Screen) bool { return s.Name == name })]
}

func middle(b box) (int, int) { return b.X + b.W/2, b.Y + b.H/2 }

func TestDraggingMovesAScreen(t *testing.T) {
	v := drawn(serverView("en", 1))
	x, y := middle(v.cell(3, 1))
	v.take("oficina", x, y)
	x, y = middle(v.cell(2, 0))
	v.pull(x, y)
	drawn(v)
	if !v.drop() {
		t.Fatal("the arrangement should have changed")
	}
	if got := place(v, "oficina"); got.X != 2 || got.Y != 0 {
		t.Errorf("oficina went to %v", got)
	}
}

func TestAPlaceOutOfReachIsRefused(t *testing.T) {
	v := drawn(serverView("en", 1))
	x, y := middle(v.cell(3, 1))
	v.take("oficina", x, y)
	x, y = middle(v.cell(0, 2))
	v.pull(x, y)
	if v.drop() {
		t.Error("nothing should be saved")
	}
	if got := place(v, "oficina"); got.X != 3 || got.Y != 1 {
		t.Errorf("oficina should be back in its place, it is at %v", got)
	}
	if v.note != v.words.KeepTogether || !v.noteBad {
		t.Errorf("the reason was not said, got %q", v.note)
	}
}

func TestLettingGoOutsideOfTheBoardChangesNothing(t *testing.T) {
	v := drawn(serverView("en", 1))
	x, y := middle(v.cell(3, 1))
	v.take("oficina", x, y)
	v.pull(2, 2)
	if v.drop() || v.note != "" {
		t.Errorf("nothing should happen, note is %q", v.note)
	}
}

func TestAClientDoesNotMoveScreens(t *testing.T) {
	v := drawn(clientView("en", 1))
	if v.take("oficina", 1, 1); v.drag != nil {
		t.Error("the screen came along")
	}
	if v.step("oficina", 0, 1) {
		t.Error("the keyboard moved the screen")
	}
}

func TestArrowsSkipThePlacesOutOfReach(t *testing.T) {
	v := drawn(serverView("en", 1))
	if v.step("oficina", 1, 0) {
		t.Error("the place on the right touches nobody")
	}
	if !v.step("oficina", -1, 0) {
		t.Fatal("oficina should trade places with notebook")
	}
	if got := place(v, "oficina"); got.X != 2 {
		t.Errorf("oficina is at %v", got)
	}
}

func TestOnlyADisconnectedScreenCanBeRemoved(t *testing.T) {
	v := drawn(serverView("en", 1))
	if v.find(idRemove+"notebook") != nil || v.find(idRemove+"mesa") != nil {
		t.Error("a screen in use can be removed")
	}
	if v.find(idRemove+"oficina") == nil {
		t.Error("oficina is disconnected and cannot be removed")
	}
	if drawn(clientView("en", 1)); v.find(idRemove+"mesa") != nil {
		t.Error("a client removes screens")
	}
}

func TestRemovingTheOneInTheMiddleKeepsTheOthersTogether(t *testing.T) {
	v := drawn(serverView("en", 1))
	v.remove("notebook")
	if len(v.state.Screens) != 2 || !v.state.Joined() {
		t.Errorf("screens are %v", v.state.Screens)
	}
}

func TestTheScreenWithTheMouseSaysSo(t *testing.T) {
	v := drawn(serverView("pt-BR", 1))
	if h := v.find(idScreen + "notebook"); h == nil || !strings.Contains(h.Name, "Mouse aqui") {
		t.Errorf("got %+v", h)
	}
	if h := v.find(idScreen + "oficina"); h == nil || !strings.Contains(h.Name, "Desconectada") {
		t.Errorf("got %+v", h)
	}
}

func TestTheSecretIsOnlyOfferedWhenThereIsOne(t *testing.T) {
	v := serverView("en", 1)
	v.page = connectionPage
	if drawn(v); v.find(idCopySecret) == nil {
		t.Error("the secret cannot be copied")
	}
	v.facts.HasSecret = false
	if drawn(v); v.find(idCopySecret) != nil {
		t.Error("there is no secret to copy")
	}
}

func TestHotkeyNames(t *testing.T) {
	if got := hotkeyName("ctrl+alt+f12"); got != "Ctrl+Alt+F12" {
		t.Errorf("got %q", got)
	}
	if got := hotkeyName(""); got != "" {
		t.Errorf("got %q", got)
	}
}

func BenchmarkDraw(b *testing.B) {
	v := serverView("en", 2)
	c := newCanvas(2000, 1400)
	for b.Loop() {
		v.draw(c)
	}
}
