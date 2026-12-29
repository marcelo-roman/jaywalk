package gui

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/client"
	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/finder"
	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"github.com/marcelo-roman/jaywalk/internal/layout"
	"github.com/marcelo-roman/jaywalk/internal/pair"
	"github.com/marcelo-roman/jaywalk/internal/setup"
	"github.com/marcelo-roman/jaywalk/internal/share"
	"github.com/marcelo-roman/jaywalk/internal/update"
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

const deskText = "aos 0 0 1920 1080 mesa\no 1920 180 1280 720 notebook\n- -1920 0 1920 1080 oficina\n"

func serverView(lang string, scale float64) *view {
	d := layout.New()
	d.Put("mesa", geom.Rect{W: 1920, H: 1080})
	d.Put("notebook", geom.Rect{X: 1920, Y: 180, W: 1280, H: 720})
	d.Put("oficina", geom.Rect{X: -1920, W: 1920, H: 1080})
	v := &view{
		words: i18n.For(lang), theme: lightTheme(defaultLightAccent), letters: blocks{}, scale: scale,
		state: setup.State{
			Server: true, Name: "mesa", Desk: d, HasSecret: true, Clipboard: true, Files: true, Advertise: true, SameCharacters: true,
			Updates: config.UpdatesAuto, Hotkeys: config.Hotkeys{Home: config.DefaultHome, Pause: config.DefaultPause},
		},
		status: Status{
			Link: Linked, Arrangement: deskText,
			Machines: []Machine{{Name: "notebook", Address: "192.168.100.101", Version: "v1.0.0", Delay: 4 * time.Millisecond}},
		},
		facts: facts{Address: "192.168.100.100", Host: "mesa", Version: "1.0.0", Downloads: `C:\Users\somebody\Downloads`},
	}
	v.motion.still = true
	return v
}

func clientView(lang string, scale float64) *view {
	v := serverView(lang, scale)
	v.state.Server, v.state.Name = false, "notebook"
	v.status.Server = "mesa"
	v.status.Machines = nil
	v.status.Found = []finder.Found{{Name: "mesa", Addrs: []string{"192.168.100.100:24801"}}, {Name: "sala", Addrs: []string{"sala.empresa.com:24801"}, ByDNS: true}}
	return v
}

func (v *view) find(id string) *hot {
	i := slices.IndexFunc(v.hots, func(h hot) bool { return h.ID == id })
	if i < 0 {
		return nil
	}
	return &v.hots[i]
}

func views(lang string, scale float64) map[string]*view {
	alone := serverView(lang, scale)
	alone.status.Arrangement, alone.status.Machines = "", nil
	alone.state.Desk = layout.New()
	alone.state.Desk.Put("mesa", geom.Rect{W: 1920, H: 1080})
	lost := clientView(lang, scale)
	lost.status = Status{Link: Searching, Problem: client.WrongSecret}
	chosen := serverView(lang, scale)
	chosen.chosen = "notebook"
	gone := serverView(lang, scale)
	gone.chosen, gone.status.Others = "oficina", []string{"escritorio (192.168.100.12:24801)"}
	paused := serverView(lang, scale)
	paused.status.Paused = true
	busy := serverView(lang, scale)
	busy.status.Transfers = []share.Transfer{{ID: 1, From: "mesa", To: "notebook", Names: []string{"relatorio.pdf", "foto.jpg"}, Count: 12, Size: 1 << 30, Moved: 1 << 29, Started: time.Now().Add(-time.Second)}}
	busy.status.Update = update.State{Phase: update.Downloading, Version: "1.1.0", Share: 0.4}
	adding := serverView(lang, scale)
	adding.adding = true
	adding.status.Nearby = []pair.Peer{{Name: "escritorio", Address: "192.168.100.12", Version: "v1.0.0"}, {Name: "sala", Address: "192.168.100.15", Server: true}, {Name: "tv", Address: "192.168.100.16"}}
	code, agreed := serverView(lang, scale), serverView(lang, scale)
	code.status.Pairing, agreed.status.Pairing = pairing(pair.Comparing, false), pairing(pair.Agreed, false)
	asked, trusting := serverView(lang, scale), clientView(lang, scale)
	asked.status.Pairing, trusting.status.Pairing = pairing(pair.Asked, true), pairing(pair.Trusting, true)
	failed := serverView(lang, scale)
	failed.status.Pairing = pair.State{Phase: pair.Failed, With: pair.Peer{Name: "tv"}, Err: pair.ErrTaken}
	removing := serverView(lang, scale)
	removing.removing = "notebook"
	unpaired := clientView(lang, scale)
	unpaired.status = Status{Link: Searching, Unpaired: true, Found: unpaired.status.Found}
	monitors := serverView(lang, scale)
	monitors.status.Arrangement = "aos 0 0 4480 1440 mesa\nm 0 360 1920 1080 mesa\nm 1920 0 2560 1440 mesa\no 4480 360 1366 768 notebook\n"
	monitors.state.Desk = layout.New()
	monitors.state.Desk.Put("mesa", geom.Rect{W: 4480, H: 1440})
	monitors.state.Desk.Put("notebook", geom.Rect{X: 4480, Y: 360, W: 1366, H: 768})
	asking, counting := serverView(lang, scale), clientView(lang, scale)
	yes := true
	asking.status.CanCount, counting.status.CanCount, counting.state.Counts = true, true, &yes
	store := serverView(lang, scale)
	store.facts.Packaged = true
	return map[string]*view{
		"asking": asking, "counting": counting, "store": store,
		"adding": adding, "code": code, "agreed": agreed, "asked": asked, "trusting": trusting, "failed": failed,
		"removing": removing, "unpaired": unpaired, "monitors": monitors,
		"server": serverView(lang, scale), "client": clientView(lang, scale),
		"alone": alone, "lost": lost, "chosen": chosen, "gone": gone, "paused": paused, "busy": busy,
	}
}

func TestEverythingFitsInTheWindow(t *testing.T) {
	sizes := []box{{W: leastWidth - 16, H: leastHeight - 40}, {W: defaultWidth - 16, H: defaultHeight - 40}, {W: 1600, H: 1000}}
	for _, lang := range []string{"en", "pt-BR", "es"} {
		for _, scale := range []float64{1, 1.5} {
			t.Run(fmt.Sprint(lang, scale), func(t *testing.T) {
				t.Parallel()
				all := views(lang, scale)
				for _, size := range sizes {
					c := newCanvas(int(float64(size.W)*scale), int(float64(size.H)*scale))
					for p := range aboutPage + 1 {
						last := &view{}
						for role, v := range all {
							if v.busy() && p != screensPage {
								continue
							}
							v.page = p
							v.behind, v.behindFor, v.table, v.tableFor = last.behind, last.behindFor, last.table, last.tableFor
							v.draw(c, 1)
							last = v
							name := fmt.Sprintf("%s %dx%d page %d", role, size.W, size.H, p)
							for i, h := range v.hots {
								checkHot(t, name, v, c, h)
								for _, other := range v.hots[:i] {
									if !h.Shown.meet(other.Shown).empty() {
										t.Errorf("%s: %s is over %s", name, h.ID, other.ID)
									}
								}
							}
						}
					}
				}
			})
		}
	}
}

func checkHot(t *testing.T, name string, v *view, c *canvas, h hot) {
	t.Helper()
	if h.Name == "" {
		t.Errorf("%s: %s has no name", name, h.ID)
	}
	b := h.Box
	if b.X < 0 || b.right() > c.W || b.empty() || !h.Rolls && (b.Y < 0 || b.bottom() > c.H) {
		t.Errorf("%s: %s is out of the window: %+v of %dx%d", name, h.ID, b, c.W, c.H)
	}
	if h.Rolls && b.bottom()-v.body.Y+v.shift > v.reach[v.page] {
		t.Errorf("%s: %s is after the end of the page", name, h.ID)
	}
}

func drawn(v *view) *view {
	v.draw(newCanvas(v.px(980), v.px(660)), v.motion.clock+1.0/60)
	return v
}

func middle(b box) (int, int) { return b.X + b.W/2, b.Y + b.H/2 }

func place(t *testing.T, v *view, name string) geom.Rect {
	t.Helper()
	r, ok := v.state.Desk.Place(name)
	if !ok {
		t.Fatalf("%s is not on the desk", name)
	}
	return r
}

func dragBy(v *view, name string, dx, dy int) {
	x, y := middle(v.find(idScreen + name).Box)
	v.take(name, x, y)
	v.pull(x+dx, y+dy)
	drawn(v)
}

func TestAScreenGoesWhereItIsDropped(t *testing.T) {
	t.Parallel()
	v := drawn(serverView("en", 1))
	before := place(t, v, "notebook")
	dragBy(v, "notebook", -100, -150)
	at, _ := v.onScreen(float64(v.drag.Want.X), float64(v.drag.Want.Y))
	if got := v.find(idScreen + "notebook").Box; got.X > int(at) {
		t.Errorf("the screen does not follow the mouse, it is at %v and the mouse wants %v", got, at)
	}
	if !v.drop() {
		t.Fatal("the arrangement should have changed")
	}
	got := place(t, v, "notebook")
	if got == before || got.Y+got.H != 0 {
		t.Errorf("notebook should be on top of mesa, it is at %v", got)
	}
}

func TestNoPlaceIsRefused(t *testing.T) {
	t.Parallel()
	for _, to := range [][2]int{{-900, 900}, {900, -900}, {0, 2000}, {-3000, 0}} {
		v := drawn(serverView("en", 1))
		dragBy(v, "notebook", to[0], to[1])
		v.drop()
		if v.note != "" {
			t.Errorf("%v: it complained: %q", to, v.note)
		}
		if name, _, ok := v.state.Desk.Next("notebook", geom.Left, place(t, v, "notebook").Center(), func(string) bool { return true }); !ok {
			if name, _, ok = v.state.Desk.Next("notebook", geom.Down, place(t, v, "notebook").Center(), func(string) bool { return true }); !ok {
				if name, _, ok = v.state.Desk.Next("notebook", geom.Up, place(t, v, "notebook").Center(), func(string) bool { return true }); !ok {
					if name, _, ok = v.state.Desk.Next("notebook", geom.Right, place(t, v, "notebook").Center(), func(string) bool { return true }); !ok {
						t.Errorf("%v: the mouse has no way out of notebook, it is at %v, %s", to, place(t, v, "notebook"), name)
					}
				}
			}
		}
	}
}

func TestLettingGoInTheSamePlaceChangesNothing(t *testing.T) {
	t.Parallel()
	v := drawn(serverView("en", 1))
	dragBy(v, "notebook", 1, 1)
	if v.drop() {
		t.Errorf("it moved to %v", place(t, v, "notebook"))
	}
}

func TestTheScreenGlidesToItsPlace(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	v.motion.still = false
	drawn(v)
	for range 200 {
		drawn(v)
	}
	dragBy(v, "notebook", 60, 90)
	let := v.find(idScreen + "notebook").Box
	v.drop()
	if after := drawn(v).find(idScreen + "notebook").Box; max(after.X-let.X, let.X-after.X) > 30 || !v.motion.moving {
		t.Errorf("it jumped from %v to %v", let, after)
	}
	for range 200 {
		drawn(v)
	}
	if v.motion.moving {
		t.Error("it never stops")
	}
	still := serverView("en", 1)
	still.state.Desk = v.state.Desk
	want := drawn(still).find(idScreen + "notebook").Box
	if got := v.find(idScreen + "notebook").Box; max(got.X-want.X, want.X-got.X, got.Y-want.Y, want.Y-got.Y) > 1 {
		t.Errorf("it stopped at %v, want %v", got, want)
	}
}

func TestAClientDoesNotMoveScreens(t *testing.T) {
	t.Parallel()
	v := drawn(clientView("en", 1))
	if v.take("mesa", 1, 1); v.drag != nil {
		t.Error("the screen came along")
	}
	if v.step("mesa", 0, 1) {
		t.Error("the keyboard moved the screen")
	}
}

func TestTheArrowsMoveAScreen(t *testing.T) {
	t.Parallel()
	v := drawn(serverView("en", 1))
	if !v.step("notebook", 0, -1) {
		t.Fatal("it should go up")
	}
	if got := place(t, v, "notebook"); got.Y >= 180 {
		t.Errorf("notebook is at %v", got)
	}
	if !v.step("notebook", -1, 0) {
		t.Fatal("it should go to the left")
	}
	if got := place(t, v, "notebook"); got.X >= 1920 {
		t.Errorf("notebook is at %v", got)
	}
}

func TestEveryOtherMachineCanBeDeleted(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	for name, want := range map[string]bool{"mesa": false, "notebook": true, "oficina": true} {
		v.chosen = name
		if got := drawn(v).find(idRemove) != nil; got != want {
			t.Errorf("%s can be removed: %v", name, got)
		}
	}
	v.removing = "oficina"
	drawn(v)
	if v.find(idDelete) == nil || v.find(idKeep) == nil || len(v.hots) != 2 {
		t.Errorf("it must ask first, and nothing else can be clicked: %+v", v.hots)
	}
	c := clientView("en", 1)
	c.chosen = "mesa"
	if drawn(c).find(idRemove) != nil {
		t.Error("a client deletes nobody")
	}
}

func pairing(phase pair.Phase, guest bool) pair.State {
	return pair.State{Phase: phase, With: pair.Peer{Name: "escritorio-da-frente", Address: "192.168.100.12"}, Code: "482913", Guest: guest}
}

func TestTheSheetTakesOnlyTheAnswersThatMakeSense(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		state pair.State
		want  []string
	}{
		"calling":   {pairing(pair.Calling, false), []string{idNo}},
		"comparing": {pairing(pair.Comparing, false), []string{idNo}},
		"agreed":    {pairing(pair.Agreed, false), []string{idNo, idYes}},
		"asked":     {pairing(pair.Asked, true), []string{idNo, idYes}},
		"trusting":  {pairing(pair.Trusting, true), []string{idNo}},
		"refused":   {pairing(pair.Refused, false), []string{idDismiss}},
		"cancelled": {pairing(pair.Cancelled, true), []string{idDismiss}},
	} {
		v := serverView("en", 1)
		v.status.Pairing = c.state
		var got []string
		for _, h := range drawn(v).hots {
			got = append(got, h.ID)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", name, got, c.want)
		}
	}
}

func TestTheMachinesOnTheNetworkCanBeAdded(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	if drawn(v).find(idAdd) == nil {
		t.Fatal("there is no button to add a machine")
	}
	v.adding = true
	for i := range 20 {
		v.status.Nearby = append(v.status.Nearby, pair.Peer{Name: fmt.Sprint("pc-", i)})
	}
	if drawn(v); v.find(idInvite+"pc-0") == nil || v.find(idInvite+"pc-19") != nil || v.find(idAdd) != nil {
		t.Errorf("got %+v", v.hots)
	}
	for range 30 {
		v.scrollBy(100)
		drawn(v)
	}
	if v.find(idInvite+"pc-19") == nil {
		t.Error("the last one cannot be reached")
	}
	if c := drawn(clientView("en", 1)); c.find(idAdd) != nil {
		t.Error("a client adds nobody")
	}
}

func TestTheScreensHaveTheirRealProportions(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	v.state.Desk.Put("notebook", geom.Rect{X: 1920, W: 3840, H: 2160})
	drawn(v)
	small, large := v.find(idScreen+"mesa").Box, v.find(idScreen+"notebook").Box
	gap := 2 * v.px(tileGap)
	if off := large.W + gap - 2*(small.W+gap); max(off, -off) > 2 {
		t.Errorf("3840 must be twice 1920: %v and %v", large, small)
	}
}

func TestEachMonitorOfAMachineIsDrawnInItsPlace(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	v.status.Arrangement = "aos 0 0 4480 1440 mesa\nm 0 360 1920 1080 mesa\nm 1920 0 2560 1440 mesa\n"
	v.state.Desk = layout.New()
	v.state.Desk.Put("mesa", geom.Rect{W: 4480, H: 1440})
	drawn(v)
	tile := v.tile("mesa")
	if len(tile.Monitors) != 2 {
		t.Fatalf("got %+v", tile)
	}
	whole := v.find(idScreen + "mesa").Box
	first, second := within(*tile, whole, tile.Monitors[0], 2), within(*tile, whole, tile.Monitors[1], 2)
	if !first.meet(second).empty() || first.Y <= second.Y || first.bottom() != whole.bottom() || second.right() != whole.right() {
		t.Errorf("%v and %v in %v", first, second, whole)
	}
}

func TestFilesGoOnlyToWhoCanTakeThem(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	for name, want := range map[string]bool{"mesa": false, "notebook": true, "oficina": false} {
		v.chosen = name
		if got := drawn(v).find(idSend) != nil; got != want {
			t.Errorf("%s takes files: %v", name, got)
		}
		if got := v.takesFiles(*v.tile(name)); got != want {
			t.Errorf("%s takes dropped files: %v", name, got)
		}
	}
	v.status.Paused = true
	if drawn(v); v.takesFiles(*v.tile("notebook")) {
		t.Error("nothing goes out while paused")
	}
}

func TestTheScreenWithTheMouseSaysSo(t *testing.T) {
	t.Parallel()
	v := drawn(serverView("pt-BR", 1))
	if h := v.find(idScreen + "mesa"); h == nil || !strings.Contains(h.Name, "Mouse aqui") {
		t.Errorf("got %+v", h)
	}
	if h := v.find(idScreen + "oficina"); h == nil || !strings.Contains(h.Name, "Desconectada") {
		t.Errorf("got %+v", h)
	}
}

func TestASecondMonitorBelongsToItsMachine(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	v.state.Desk.Put("notebook-2", geom.Rect{X: 3200, Y: 180, W: 1280, H: 720})
	drawn(v)
	if got := v.machineOf("notebook-2"); got != "notebook" {
		t.Errorf("got %q", got)
	}
	if got := v.machineOf("sala-2"); got != "sala-2" {
		t.Errorf("sala-2 is the name of a machine, got %q", got)
	}
}

func TestPauseIsOnEveryPage(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	for p := range aboutPage + 1 {
		v.page = p
		if drawn(v).find(idPause) == nil {
			t.Errorf("page %d has no pause", p)
		}
	}
}

func TestTheSecretIsOnlyOfferedWhenThereIsOne(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	v.page = connectionPage
	if drawn(v); v.find(idCopySecret) == nil {
		t.Error("the secret cannot be copied")
	}
	v.state.HasSecret = false
	if drawn(v); v.find(idCopySecret) != nil {
		t.Error("there is no secret to copy")
	}
}

func TestTheClientChoosesItsServer(t *testing.T) {
	t.Parallel()
	v := clientView("en", 1)
	v.page = connectionPage
	drawn(v)
	if v.find(idUse+"sala") == nil || v.find(idUse+"mesa") != nil {
		t.Error("only the server that is not in use can be chosen")
	}
	v.state.Connect = "10.0.0.1"
	if drawn(v); v.find(idUse+"sala") != nil || v.find(idAddressField) == nil {
		t.Error("with an address by hand there is no list")
	}
}

func TestTheFocusBringsThePageAlong(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	v.page = settingsPage
	drawn(v)
	if v.find(idFolder).Shown.contains(middle(v.find(idFolder).Box)) {
		t.Skip("the page fits")
	}
	v.reveal(idFolder)
	drawn(v)
	if h := v.find(idFolder); h.Shown != h.Box {
		t.Errorf("it is still hidden: %+v", h)
	}
	v.reveal(idAutostart)
	drawn(v)
	if h := v.find(idAutostart); h.Shown != h.Box {
		t.Errorf("it is hidden again: %+v", h)
	}
}

func TestChoices(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	v.page = settingsPage
	drawn(v)
	h := v.find(idChoose + idLanguage + ":2")
	if h == nil || !strings.Contains(h.Name, "Português") {
		t.Fatalf("got %+v", h)
	}
	if what, i, ok := choiceOf(h.ID); what != idLanguage || i != 2 || !ok {
		t.Errorf("got %q %d %v", what, i, ok)
	}
}

func TestHotkeyNames(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{"ctrl+alt+f12": "Ctrl+Alt+F12", "meta+l": "Win+L", "": ""} {
		if got := hotkeyName(in); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestNothingMovesWhenNothingChanges(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	v.motion.still = false
	for range 300 {
		drawn(v)
	}
	if v.motion.moving || v.motion.loops {
		t.Error("the window would be drawn forever")
	}
}

func BenchmarkDraw(b *testing.B) {
	v := serverView("en", 1.5)
	c := newCanvas(1500, 1000)
	for b.Loop() {
		v.draw(c, v.motion.clock+1)
	}
}

func TestTheQuestionAboutStatisticsShowsUpOnce(t *testing.T) {
	draw := func(v *view) { v.draw(newCanvas(defaultWidth-16, defaultHeight-40), 1) }
	yes, no := true, false
	for name, c := range map[string]struct {
		can           bool
		answer        *bool
		asks, settles bool
	}{
		"a build with no key": {false, nil, false, false},
		"nobody answered":     {true, nil, true, true},
		"yes":                 {true, &yes, false, true},
		"no":                  {true, &no, false, true},
	} {
		v := serverView("en", 1)
		v.status.CanCount, v.state.Counts = c.can, c.answer
		draw(v)
		if got := v.find(idShareUse) != nil && v.find(idShareNothing) != nil && v.find(idPrivacy) != nil; got != c.asks {
			t.Errorf("%s: the question shows up: %v", name, got)
		}
		v.page = settingsPage
		draw(v)
		if got := v.find(idStatistics) != nil; got != c.settles {
			t.Errorf("%s: the switch shows up: %v", name, got)
		}
	}
}

func TestTheStoreTakesCareOfTheUpdates(t *testing.T) {
	v := serverView("en", 1)
	v.page, v.facts.Packaged = aboutPage, true
	v.draw(newCanvas(defaultWidth-16, defaultHeight-40), 1)
	for _, h := range v.hots {
		if h.ID == idCheck || h.ID == idInstall || strings.HasPrefix(h.ID, idChoose+idUpdates) {
			t.Errorf("%s is still there", h.ID)
		}
	}
}
