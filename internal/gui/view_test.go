package gui

import (
	"fmt"
	"maps"
	"math"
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
	"github.com/marcelo-roman/jaywalk/internal/stats"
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

const deskText = "aos 0 0 1920 1080 media\no 1920 180 1280 720 notebook\n- -1920 0 1920 1080 office\n"

func serverView(lang string, scale float64) *view {
	d := layout.New()
	d.Put("media", geom.Rect{W: 1920, H: 1080})
	d.Put("notebook", geom.Rect{X: 1920, Y: 180, W: 1280, H: 720})
	d.Put("office", geom.Rect{X: -1920, W: 1920, H: 1080})
	v := &view{
		words: i18n.For(lang), theme: lightTheme(defaultLightAccent), letters: blocks{}, scale: scale,
		state: setup.State{
			Server: true, Name: "media", Desk: d, HasSecret: true, Clipboard: true, Files: true, Advertise: true, SameCharacters: true,
			Updates: config.UpdatesAuto, Hotkeys: config.Hotkeys{Home: config.DefaultHome, Pause: config.DefaultPause},
		},
		status: Status{
			Link: Linked, Arrangement: deskText,
			Machines: []Machine{{Name: "notebook", Address: "192.168.100.101", Version: "v1.0.0", Delay: 4 * time.Millisecond}},
		},
		facts: facts{Address: "192.168.100.100", Host: "media", Version: "1.0.0", Downloads: `C:\Users\somebody\Downloads`},
	}
	v.motion.still = true
	return v
}

func clientView(lang string, scale float64) *view {
	v := serverView(lang, scale)
	v.state.Server, v.state.Name = false, "notebook"
	v.status.Server = "media"
	v.status.Machines = nil
	v.status.Found = []finder.Found{{Name: "media", Addrs: []string{"192.168.100.100:24801"}}, {Name: "study", Addrs: []string{"study.example.com:24801"}, ByDNS: true}}
	return v
}

func views(lang string, scale float64) map[string]*view {
	alone := serverView(lang, scale)
	alone.status.Arrangement, alone.status.Machines = "", nil
	alone.state.Desk = layout.New()
	alone.state.Desk.Put("media", geom.Rect{W: 1920, H: 1080})
	lost := clientView(lang, scale)
	lost.status = Status{Link: Searching, Problem: client.WrongSecret}
	chosen := serverView(lang, scale)
	chosen.chosen = "notebook"
	gone := serverView(lang, scale)
	gone.chosen, gone.status.Others = "office", []string{"entrance (192.168.100.12:24801)"}
	paused := serverView(lang, scale)
	paused.status.Paused = true
	busy := serverView(lang, scale)
	busy.status.Transfers = []share.Transfer{{ID: 1, From: "media", To: "notebook", Names: []string{"relatorio.pdf", "foto.jpg"}, Count: 12, Size: 1 << 30, Moved: 1 << 29, Started: time.Now().Add(-time.Second)}}
	busy.status.Update = update.State{Phase: update.Downloading, Version: "1.1.0", Share: 0.4}
	adding := serverView(lang, scale)
	adding.adding = true
	adding.status.Nearby = []pair.Peer{{Name: "entrance", Address: "192.168.100.12", Version: "v1.0.0"}, {Name: "study", Address: "192.168.100.15", Server: true}, {Name: "tv", Address: "192.168.100.16"}}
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
	monitors.status.Arrangement = "aos 0 0 4480 1440 media\nm 0 360 1920 1080 media\nm 1920 0 2560 1440 media\no 4480 360 1366 768 notebook\n"
	monitors.state.Desk = layout.New()
	monitors.state.Desk.Put("media", geom.Rect{W: 4480, H: 1440})
	monitors.state.Desk.Put("notebook", geom.Rect{X: 4480, Y: 360, W: 1366, H: 768})
	asking, counting := serverView(lang, scale), clientView(lang, scale)
	yes := true
	asking.status.CanCount, counting.status.CanCount, counting.state.Counts = true, true, &yes
	store := serverView(lang, scale)
	store.facts.Packaged = true
	named := serverView(lang, scale)
	named.state.Machines = map[string]config.Machine{"notebook": {Label: "Notebook of the meeting room", Hotkey: "ctrl+alt+2", Swap: config.SwapCtrlWin, Last: "192.168.100.101"}}
	named.state.Layout, named.facts.Keyboards = "00010416", []keyboard{{"00000409", "US"}, {"00010416", "Portuguese (Brazil ABNT2)"}}
	named.state.Desk.Aside("office", "media")
	named.status.Machines[0].Keyboard = "Portuguese (Brazil ABNT2)"
	general, mouse, keys, own := *named, *named, *named, *named
	general.editing = &properties{Machine: "notebook", Draft: named.state.Machines["notebook"]}
	mouse.editing = &properties{Machine: "notebook", Tab: mouseTab, Draft: config.Machine{Pointer: 1.5, Reverse: true}}
	keys.editing = &properties{Machine: "notebook", Tab: keyboardTab, Draft: config.Machine{Keyboard: config.KeyboardPhysical, Swap: config.SwapAltWin}}
	own.editing = &properties{Machine: "media"}
	wanted, waiting, passing := serverView(lang, scale), clientView(lang, scale), serverView(lang, scale)
	wanted.status.Leading = Leading{Machine: "notebook", Phase: LeadAsked}
	waiting.status.Leading = Leading{Machine: "media", Phase: LeadWaiting}
	passing.status.Leading = Leading{Machine: "notebook", Phase: LeadMoving}
	stuck := func(p client.Problem) *view {
		v := clientView(lang, scale)
		v.status = Status{Link: Searching, Problem: p, Found: v.status.Found}
		return v
	}
	dropping := clientView(lang, scale)
	dropping.status.Link, dropping.status.Problem = Searching, client.Unreachable
	noted := serverView(lang, scale)
	noted.note, noted.noteBad = fmt.Sprintf(i18n.For(lang).CannotSave, "open jaywalk.yaml: access is denied"), true
	tours := map[string]*view{}
	for i := range 7 {
		first, later := *alone, *clientView(lang, scale)
		first.status.Administrator, later.status.Administrator = Asks, Allowed
		later.state.HasSecret, later.state.Paired = false, ""
		first.tour, later.tour = &tour{at: i}, &tour{at: i}
		tours[fmt.Sprint("tour", i)], tours[fmt.Sprint("tour", i, "-client")] = &first, &later
	}
	guarded := serverView(lang, scale)
	guarded.status.Administrator = Allowed
	healthy, sick, scanning, offered := scanned(serverView(lang, scale)), scanned(clientView(lang, scale)), serverView(lang, scale), serverView(lang, scale)
	healthy.state.Desk = layout.New()
	healthy.state.Desk.Put("media", geom.Rect{W: 1920, H: 1080})
	healthy.state.Desk.Put("notebook", geom.Rect{X: 1920, W: 1280, H: 720})
	healthy.status.Administrator = Allowed
	sick.status = Status{Link: Searching, Problem: client.Unreachable, Administrator: Asks, CanCount: true, Scan: sick.status.Scan}
	sick.status.Scan.Firewall, sick.status.Scan.Held = WallBlocked, true
	scanning.status.Scan.Running = true
	offered.status.Administrator, offered.offering = Asks, true
	invited, invitedStore := serverView(lang, scale), serverView(lang, scale)
	invited.state.InviteOn, invitedStore.state.InviteOn, invitedStore.facts.Packaged = "2020-01-01", "2020-01-01", true
	files, clientFiles := shared(serverView(lang, scale)), shared(clientView(lang, scale))
	files.page, clientFiles.page = screensPage, screensPage
	all := map[string]*view{
		"files": files, "client files": clientFiles,
		"invited": invited, "invited store": invitedStore,
		"healthy": healthy, "sick": sick, "scanning": scanning, "offered": offered,
		"guarded": guarded,
		"nobody":  stuck(client.Nobody), "several": stuck(client.Several), "silent": stuck(client.Unreachable), "version": stuck(client.OtherVersion),
		"clash": stuck(client.NameClash), "erased": stuck(client.Removed), "dropping": dropping, "noted": noted,
		"named": named, "general": &general, "mouse": &mouse, "keys": &keys, "own": &own,
		"wanted": wanted, "waiting": waiting, "passing": passing,
		"asking": asking, "counting": counting, "store": store,
		"adding": adding, "code": code, "agreed": agreed, "asked": asked, "trusting": trusting, "failed": failed,
		"removing": removing, "unpaired": unpaired, "monitors": monitors,
		"server": serverView(lang, scale), "client": clientView(lang, scale),
		"alone": alone, "lost": lost, "chosen": chosen, "gone": gone, "paused": paused, "busy": busy,
	}
	maps.Copy(all, tours)
	return all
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
					for p := range allPages {
						last := &view{}
						for role, v := range all {
							if v.busy() && p != screensPage {
								continue
							}
							v.page = p
							v.behind, v.behindFor = last.behind, last.behindFor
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
		t.Errorf("notebook should be on top of media, it is at %v", got)
	}
}

func TestNoPlaceIsRefused(t *testing.T) {
	t.Parallel()
	everybody := func(string) bool { return true }
	for _, to := range [][2]int{{-60, 60}, {60, -60}, {0, 50}, {-80, 0}, {-900, 900}, {900, -900}, {0, 2000}, {-3000, 0}} {
		v := drawn(serverView("en", 1))
		dragBy(v, "notebook", to[0], to[1])
		v.drop()
		if v.note != "" {
			t.Errorf("%v: it complained: %q", to, v.note)
		}
		at := place(t, v, "notebook")
		out := slices.ContainsFunc(geom.Sides, func(side geom.Side) bool {
			_, _, ok := v.state.Desk.Next("notebook", side, at.Center(), everybody)
			return ok
		})
		if off := v.state.Desk.Apart("notebook"); off == out {
			t.Errorf("%v: notebook at %v is off: %v, and the mouse gets out of it: %v", to, at, off, out)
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
	if v.take("media", 1, 1); v.drag != nil {
		t.Error("the screen came along")
	}
	if v.step("media", 0, 1) {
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
	for name, want := range map[string]bool{"media": false, "notebook": true, "office": true} {
		v.chosen = name
		if got := drawn(v).find(idRemove) != nil; got != want {
			t.Errorf("%s can be removed: %v", name, got)
		}
	}
	v.removing = "office"
	drawn(v)
	if v.find(idDelete) == nil || v.find(idKeep) == nil || len(v.hots) != 2 {
		t.Errorf("it must ask first, and nothing else can be clicked: %+v", v.hots)
	}
	c := clientView("en", 1)
	c.chosen = "media"
	if drawn(c).find(idRemove) != nil {
		t.Error("a client deletes nobody")
	}
}

func pairing(phase pair.Phase, guest bool) pair.State {
	return pair.State{Phase: phase, With: pair.Peer{Name: "entrance-of-the-house", Address: "192.168.100.12"}, Code: "482913", Guest: guest}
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
	small, large := v.find(idScreen+"media").Box, v.find(idScreen+"notebook").Box
	gap := 2 * v.px(tileGap)
	if off := large.W + gap - 2*(small.W+gap); max(off, -off) > 2 {
		t.Errorf("3840 must be twice 1920: %v and %v", large, small)
	}
}

func TestEachMonitorOfAMachineIsDrawnInItsPlace(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	v.status.Arrangement = "aos 0 0 4480 1440 media\nm 0 360 1920 1080 media\nm 1920 0 2560 1440 media\n"
	v.state.Desk = layout.New()
	v.state.Desk.Put("media", geom.Rect{W: 4480, H: 1440})
	drawn(v)
	tile := v.tile("media")
	if len(tile.Monitors) != 2 {
		t.Fatalf("got %+v", tile)
	}
	whole := v.find(idScreen + "media").Box
	first, second := within(*tile, whole, tile.Monitors[0], 2), within(*tile, whole, tile.Monitors[1], 2)
	if !first.meet(second).empty() || first.Y <= second.Y || first.bottom() != whole.bottom() || second.right() != whole.right() {
		t.Errorf("%v and %v in %v", first, second, whole)
	}
}

func TestFilesGoOnlyToWhoCanTakeThem(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	for name, want := range map[string]bool{"media": false, "notebook": true, "office": false} {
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
	if h := v.find(idScreen + "media"); h == nil || !strings.Contains(h.Name, "Mouse aqui") {
		t.Errorf("got %+v", h)
	}
	if h := v.find(idScreen + "office"); h == nil || !strings.Contains(h.Name, "Desconectada") {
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
	if got := v.machineOf("study-2"); got != "study-2" {
		t.Errorf("study-2 is the name of a machine, got %q", got)
	}
}

func TestPauseIsOnEveryPage(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	for p := range allPages {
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
	if v.find(idUse+"study") == nil || v.find(idUse+"media") != nil {
		t.Error("only the server that is not in use can be chosen")
	}
	v.state.Connect = "10.0.0.1"
	if drawn(v); v.find(idUse+"study") != nil || v.find(idAddressField) == nil {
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
	if h == nil || !strings.Contains(h.Name, i18n.Tongues[1].Name) {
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
		v.page = privacyPage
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

func TestTheMachineWithTheMouseAndKeyboardSaysSo(t *testing.T) {
	t.Parallel()
	for role, v := range map[string]*view{"server": drawn(serverView("en", 1)), "client": drawn(clientView("en", 1))} {
		if name := v.find(idScreen + "media").Name; !strings.Contains(name, v.words.HasInput) {
			t.Errorf("%s: the server is not told apart: %q", role, name)
		}
		if name := v.find(idScreen + "notebook").Name; strings.Contains(name, v.words.HasInput) {
			t.Errorf("%s: notebook has no mouse and keyboard: %q", role, name)
		}
	}
}

func TestAScreenDraggedFarAwayIsSwitchedOff(t *testing.T) {
	t.Parallel()
	v := drawn(serverView("en", 1))
	dragBy(v, "notebook", 0, 400)
	if !v.drag.Desk.Apart("notebook") {
		t.Fatalf("notebook is still joined at %v", v.drag.Want)
	}
	if !v.drop() || !v.state.Desk.Apart("notebook") {
		t.Fatal("letting go far away switches the screen off")
	}
	drawn(v)
	off := v.tile("notebook")
	if !off.Apart || v.tileState(*off) != v.words.ScreenOff || v.takesFiles(*off) || v.visits(*off) {
		t.Errorf("a screen that is off takes nothing: %+v", off)
	}
	v.chosen = "notebook"
	if drawn(v).find(idSwitch) == nil {
		t.Fatal("a screen that is off can be switched on")
	}
	if !v.switchOff("notebook", false) || v.state.Desk.Apart("notebook") {
		t.Error("it did not come back")
	}
	if _, _, ok := v.state.Desk.Next("media", geom.Down, geom.Point{X: 960, Y: 1079}, func(string) bool { return true }); !ok {
		t.Errorf("notebook came back to %v, away from media", place(t, v, "notebook"))
	}
}

func TestOnlyTheOtherMachinesAreSwitchedOff(t *testing.T) {
	t.Parallel()
	v := drawn(serverView("en", 1))
	if v.switchOff("media", true) {
		t.Error("the machine with the mouse and keyboard stays on")
	}
	if !v.switchOff("office", true) || !v.state.Desk.Apart("office") || v.state.Desk.Apart("notebook") {
		t.Error("office should be the only one off")
	}
	if v.switchOff("office", true) {
		t.Error("it was already off")
	}
	client := drawn(clientView("en", 1))
	if client.switchOff("office", true) || client.edit("office") {
		t.Error("only the server arranges the desk")
	}
}

func TestTheNameOnTheDeskIsShown(t *testing.T) {
	t.Parallel()
	v := drawn(views("en", 1)["named"])
	tile := v.tile("notebook")
	if tile.Label != "Notebook of the meeting room" || !strings.Contains(v.tileName(*tile), "(notebook)") {
		t.Errorf("label %q, name %q", tile.Label, v.tileName(*tile))
	}
	if !v.tile("office").Apart {
		t.Error("office was put aside")
	}
}

func TestThePropertiesOfAMachine(t *testing.T) {
	t.Parallel()
	v := drawn(views("en", 1)["named"])
	if !v.edit("notebook") || v.editing.Draft.Hotkey != "ctrl+alt+2" {
		t.Fatalf("the sheet starts from what is saved: %+v", v.editing)
	}
	drawn(v)
	if field := v.find(idNameField); field == nil || field.Text != "Notebook of the meeting room" || field.Kind != textField {
		t.Errorf("the name is not there to be changed: %+v", field)
	}
	if v.find(idReachField) == nil || v.find(idRecord+jumpKey) == nil || v.find(idSaveProps) == nil {
		t.Error("the first tab has the address, the shortcut and the button to save")
	}
	if v.find(idScreen+"notebook") != nil {
		t.Error("the desk is out of reach while the sheet is open")
	}
	save := v.find(idSaveProps).Box
	v.editing.Tab = mouseTab
	drawn(v)
	if moved := v.find(idSaveProps).Box; moved != save {
		t.Errorf("the sheet jumps from one tab to the other: %v, then %v", save, moved)
	}
	if v.find(idNameField) != nil || v.find(fmt.Sprint(idChoose, idPointer, ":", nearest(0))) == nil || v.find(idReverse) == nil {
		t.Error("the second tab is about the mouse")
	}
	v.editing.Tab = keyboardTab
	if on := drawn(v).find(fmt.Sprint(idChoose, idSwap, ":1")); on == nil || !strings.HasSuffix(on.Name, v.words.On) {
		t.Errorf("the saved swap is the chosen one: %+v", on)
	}
	v.editing = nil
	if !v.edit("media") || drawn(v).find(fmt.Sprint(idChoose, idTab, ":1")) != nil || v.find(idNameField) == nil {
		t.Error("this machine only has a name to change")
	}
}

func TestSpeedsAreKeptAsChosen(t *testing.T) {
	t.Parallel()
	for i, s := range speeds {
		if got := nearest(chosenSpeed(i)); got != i {
			t.Errorf("%v came back as %v", s, speeds[got])
		}
	}
	if chosenSpeed(nearest(0)) != 0 || nearest(0.9) != nearest(1) || nearest(40) != len(speeds)-1 {
		t.Error("the usual speed is not written, and any other goes to the closest")
	}
	if names := serverView("pt-BR", 1).speedNames(); names[0] != "0,5×" || names[2] != "1×" {
		t.Errorf("got %v", names)
	}
}

func TestAskingForTheMouseAndKeyboard(t *testing.T) {
	t.Parallel()
	all := views("en", 1)
	asked := drawn(all["wanted"])
	if asked.find(idLeadYes) == nil || asked.find(idLeadNo) == nil || !asked.busy() {
		t.Error("the server is asked to allow or refuse")
	}
	if waiting := drawn(all["waiting"]); waiting.find(idLeadYes) != nil || waiting.find(idLeadNo) == nil {
		t.Error("who asked can only close and wait")
	}
	if passing := drawn(all["passing"]); passing.find(idLeadNo) != nil || !passing.busy() {
		t.Error("nothing to click while it is passing")
	}
	done := clientView("en", 1)
	done.status.Leading = Leading{Machine: "notebook", Phase: LeadDone}
	if text, bad := done.leadNote(); text != done.words.NowLeadsHere || bad || done.busy() {
		t.Errorf("got %q", text)
	}
	done.status.Leading = Leading{Machine: "media", Phase: LeadRefused}
	if text, bad := done.leadNote(); !strings.Contains(text, "media") || !bad {
		t.Errorf("got %q", text)
	}
}

func TestTheKeyboardLayoutIsNamed(t *testing.T) {
	t.Parallel()
	v := views("en", 1)["named"]
	if v.layoutName() != "Portuguese (Brazil ABNT2)" {
		t.Errorf("got %q", v.layoutName())
	}
	v.state.Layout = "0000040C"
	if v.layoutName() != "0000040C" {
		t.Errorf("a layout that is not installed keeps its number, got %q", v.layoutName())
	}
	if v.state.Layout = ""; v.layoutName() != v.words.Automatic {
		t.Errorf("got %q", v.layoutName())
	}
	v.page = settingsPage
	if drawn(v).find(idLayout) == nil || v.find(idDoubleTap) == nil || v.find(idWithCtrl) == nil || v.find(idLockTogether) == nil {
		t.Error("the server chooses its layout and how the mouse crosses")
	}
	client := clientView("en", 1)
	client.page = settingsPage
	if drawn(client).find(idLayout) != nil || client.find(idDoubleTap) != nil {
		t.Error("a client has none of that")
	}
}

func mixed(top, under colour) colour {
	a, r, g, b := top.channels()
	_, ur, ug, ub := under.channels()
	mix := func(t, u uint32) uint32 { return (t*a + u*(255-a) + 127) / 255 }
	return colour(0xFF000000 | mix(r, ur)<<16 | mix(g, ug)<<8 | mix(b, ub))
}

func light(c colour) float64 {
	_, r, g, b := c.channels()
	part := func(v uint32) float64 {
		f := float64(v) / 255
		if f <= 0.03928 {
			return f / 12.92
		}
		return math.Pow((f+0.055)/1.055, 2.4)
	}
	return 0.2126*part(r) + 0.7152*part(g) + 0.0722*part(b)
}

func contrast(a, b colour) float64 {
	la, lb := light(a), light(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

func TestTextIsReadableInBothThemes(t *testing.T) {
	for name, tone := range map[string]theme{"light": lightTheme(defaultLightAccent), "dark": darkTheme(defaultDarkAccent)} {
		card := mixed(tone.Card, tone.Window)
		for what, pair := range map[string][2]colour{
			"text on the window":       {tone.Text, tone.Window},
			"text on a card":           {tone.Text, card},
			"quiet text on the window": {mixed(tone.Quiet, tone.Window), tone.Window},
			"quiet text on a card":     {mixed(tone.Quiet, card), card},
		} {
			if c := contrast(pair[0], pair[1]); c < 4.5 {
				t.Errorf("%s theme: %s has a contrast of %.1f, and reading needs 4.5", name, what, c)
			}
		}
		v := serverView("en", 1)
		v.theme = tone
		for p := range allPages {
			v.page = p
			drawn(v)
			if len(v.hots) == 0 {
				t.Errorf("%s theme: page %d has nothing to click", name, p)
			}
		}
	}
}

func TestAClickFindsWhatIsUnderIt(t *testing.T) {
	for name, v := range views("pt-BR", 1) {
		drawn(v)
		for _, h := range v.hots {
			if h.Shown.empty() {
				continue
			}
			x, y := middle(h.Shown)
			if got := v.hotAt(x, y); got == nil || got.ID != h.ID {
				t.Errorf("%s: a click in the middle of %s finds %v", name, h.ID, got)
			}
		}
		if got := v.hotAt(-5, -5); got != nil {
			t.Errorf("%s: a click outside the window finds %s", name, got.ID)
		}
	}
}

func TestAScreenIsFoundUnderThePointer(t *testing.T) {
	v := drawn(serverView("en", 1))
	x, y := middle(v.find(idScreen + "notebook").Box)
	if got := v.tileAt(x, y); got != "notebook" {
		t.Errorf("over the notebook: %q", got)
	}
	if got := v.tileAt(v.desk.area.X+3, v.desk.area.Y+3); got != "" {
		t.Errorf("over the empty desk: %q", got)
	}
}

func TestALongPageHasAThumbToDrag(t *testing.T) {
	v := serverView("en", 1)
	v.page = settingsPage
	v.draw(newCanvas(leastWidth, leastHeight), 1)
	_, thumb := v.thumb()
	if thumb.empty() {
		t.Fatal("the settings do not fit in the smallest window, and nothing says so")
	}
	x, y := middle(thumb)
	if !v.overThumb(x, y) {
		t.Error("the pointer over the thumb does not find it")
	}
	v.page = screensPage
	if v.overThumb(x, y) {
		t.Error("the page of the screens does not roll, and has a thumb")
	}
}

func TestLeavingAPageStopsWaitingForAHotkey(t *testing.T) {
	v := serverView("en", 1)
	v.page, v.recording = settingsPage, "home"
	v.open(settingsPage)
	if v.recording != "home" {
		t.Error("opening the page that is already open forgot the hotkey being chosen")
	}
	v.open(aboutPage)
	if v.page != aboutPage || v.recording != "" {
		t.Errorf("on page %d, still waiting for %q", v.page, v.recording)
	}
}

func TestEveryPageHasANameInTheStatistics(t *testing.T) {
	if len(pageNames) != int(allPages) {
		t.Fatalf("%d pages, %d names", allPages, len(pageNames))
	}
	seen := map[stats.Page]bool{}
	for _, name := range pageNames {
		if name == "" || seen[name] {
			t.Errorf("the name %q is empty or used twice", name)
		}
		seen[name] = true
	}
}

func TestMeasuringTheOtherTabsPaintsNothing(t *testing.T) {
	v := drawn(views("en", 1)["mouse"])
	c := newCanvas(v.px(980), v.px(660))
	c.clear(0xFF123456)
	before := len(v.hots)
	for tab := range 3 {
		v.drawTab(c.unseen(), box{100, 100, 500, 300}, tab)
	}
	for i, p := range c.Pix {
		if p != 0xFF123456 {
			t.Fatalf("a tab that is not the one shown painted the point %d,%d", i%c.W, i/c.W)
		}
	}
	v.hots = v.hots[:before]
	if own := drawn(views("en", 1)["own"]); own.find(idNameField) == nil {
		t.Error("this machine has no field for its name")
	}
}
