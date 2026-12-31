package gui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/marcelo-roman/jaywalk/internal/client"
	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"github.com/marcelo-roman/jaywalk/internal/update"
)

func TestEveryProblemSaysWhatToDo(t *testing.T) {
	t.Parallel()
	for _, tongue := range i18n.Tongues {
		seen := map[string]client.Problem{}
		for kind := client.Nobody; kind <= client.NameClash; kind++ {
			v := clientView(tongue.Tag, 1)
			v.status = Status{Link: Searching, Problem: kind, Found: v.status.Found}
			said := v.problem()
			if said == nil {
				t.Errorf("%s: problem %d has no message", tongue.Tag, kind)
				continue
			}
			if other, used := seen[said.title]; used {
				t.Errorf("%s: problems %d and %d have the same title", tongue.Tag, other, kind)
			}
			seen[said.title] = kind
			if len(said.steps) == 0 || slices.Contains(said.steps, "") {
				t.Errorf("%s: problem %d has steps %q", tongue.Tag, kind, said.steps)
			}
			if kind != client.Removed && len(said.buttons) == 0 {
				t.Errorf("%s: problem %d has nothing to click", tongue.Tag, kind)
			}
			drawn(v)
			for _, b := range said.buttons {
				if v.find(b.ID) == nil {
					t.Errorf("%s: problem %d does not show the button %s", tongue.Tag, kind, b.ID)
				}
			}
		}
	}
}

func TestThereIsNoProblemWhenConnected(t *testing.T) {
	t.Parallel()
	for name, v := range map[string]*view{"server": serverView("en", 1), "client": clientView("en", 1)} {
		v.status.Problem = client.Unreachable
		if got := v.problem(); got != nil {
			t.Errorf("%s: got %q", name, got.title)
		}
	}
}

func TestALostServerComesBeforeTheOtherMessages(t *testing.T) {
	t.Parallel()
	v := clientView("en", 1)
	v.status.CanCount, v.status.Link = true, Searching
	if got := drawn(v).island(); got == nil || got.title != v.words.Searching {
		t.Errorf("got %+v", got)
	}
	v.status.Link = Linked
	if got := drawn(v).island(); got == nil || got.title != v.words.StatisticsQuestion {
		t.Errorf("got %+v", got)
	}
}

func TestAPairedMachineThatIsRefusedWasRemoved(t *testing.T) {
	t.Parallel()
	v := clientView("en", 1)
	v.status = Status{Link: Searching, Problem: client.WrongSecret}
	if got := v.problem().title; got != v.words.ProblemSecret {
		t.Errorf("got %q", got)
	}
	v.state.Paired = "media"
	if got := v.problem().title; got != v.words.ProblemRemoved {
		t.Errorf("got %q", got)
	}
}

func TestOneOfSeveralServersIsChosenOnTheSpot(t *testing.T) {
	t.Parallel()
	v := clientView("en", 1)
	v.status = Status{Link: Searching, Problem: client.Several, Found: v.status.Found}
	drawn(v)
	if v.find(idUse+"media") == nil || v.find(idUse+"study") == nil {
		t.Errorf("got %+v", v.hots)
	}
}

func TestTheSettingsOpenAndCloseFromTheTop(t *testing.T) {
	t.Parallel()
	v := drawn(serverView("en", 1))
	for _, p := range []page{connectionPage, settingsPage} {
		if v.find(fmt.Sprint(idPages, int(p))) == nil {
			t.Errorf("page %d is out of reach", p)
		}
	}
	for p := connectionPage; p <= aboutPage; p++ {
		v.page = p
		drawn(v)
		for other := range aboutPage + 1 {
			if v.find(fmt.Sprint(idPages, int(other))) == nil {
				t.Errorf("page %d is out of reach from page %d", other, p)
			}
		}
	}
}

func TestTheKeyTabStartsAtTheTop(t *testing.T) {
	t.Parallel()
	v := drawn(serverView("en", 1))
	if first := v.hots[0].ID; first != fmt.Sprint(idPages, int(settingsPage)) {
		t.Errorf("the first is %s", first)
	}
}

func TestAServerAloneHasThePlaceOfTheNextMachine(t *testing.T) {
	t.Parallel()
	v := drawn(views("en", 1)["alone"])
	mine, next := v.find(idScreen+"media"), v.find(idAdd)
	if next == nil || next.Box.X < mine.Box.right() || next.Box.H != mine.Box.H {
		t.Fatalf("mine %+v, next %+v", mine, next)
	}
	if v = drawn(serverView("en", 1)); v.find(idAdd).Box.Y > v.px(topHeight) {
		t.Error("with other machines the button is at the top")
	}
}

func TestAButtonWithoutALabelHasATip(t *testing.T) {
	t.Parallel()
	for name, v := range views("en", 1) {
		for _, h := range drawn(v).hots {
			if h.Kind == pushButton && h.Box.W == h.Box.H && h.Tip == "" {
				t.Errorf("%s: %s has no tip", name, h.ID)
			}
		}
	}
}

func TestTheTipIsDrawnOverTheButton(t *testing.T) {
	t.Parallel()
	v := drawn(serverView("en", 1))
	gear := *v.find(fmt.Sprint(idPages, int(settingsPage)))
	x, y := gear.Box.X, gear.Box.bottom()+v.px(6)+v.px(tipHeight)/2
	look := func() uint32 {
		c := newCanvas(v.px(980), v.px(660))
		v.draw(c, 1)
		return c.Pix[y*c.W+x]
	}
	before := look()
	v.hover = gear.ID
	if look() == before {
		t.Error("nothing shows up under the button")
	}
}

func TestAnUpdateMarksTheSettings(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	mark := func() uint32 {
		c := newCanvas(v.px(980), v.px(660))
		v.draw(c, 1)
		gear := v.find(fmt.Sprint(idPages, int(settingsPage))).Box
		return c.Pix[(gear.Y+v.px(8))*c.W+gear.right()-v.px(8)]
	}
	before := mark()
	v.status.Update.Phase = update.Ready
	if mark() == before {
		t.Error("an update that is ready is not shown")
	}
}

func TestMessagesOfErrorsHaveADetail(t *testing.T) {
	t.Parallel()
	for _, tongue := range i18n.Tongues {
		w := i18n.For(tongue.Tag)
		for _, text := range []string{w.CannotSave, w.CannotCopy, w.CannotChange, w.CannotOpen, w.AddressInvalid, w.SecretShort, w.KeyNeedsModifier,
			w.TransferFailed, w.TooBigToPaste, w.StartRefused, w.NoAddressOf, w.NoHardwareOf, w.LeadFailed, w.RemapUnknown, w.RemapInvalid,
			w.PairGone, w.PairLate, w.PairTaken, w.PairFailed, w.ItRefused} {
			if head, body := headAndBody(text); head == "" || body == "" || strings.Contains(body, "\n") {
				t.Errorf("%s: %q", tongue.Tag, text)
			}
		}
	}
}

func TestTheAnimationsStopWithTheConnection(t *testing.T) {
	t.Parallel()
	v := clientView("en", 1)
	v.motion.still = false
	v.status = Status{Link: Searching, Problem: client.Nobody}
	if drawn(v); !v.motion.loops {
		t.Error("the search is not animated")
	}
	other := clientView("en", 1)
	v.status = other.status
	for range 300 {
		drawn(v)
	}
	if v.motion.loops || v.motion.moving {
		t.Error("connected, and the window is still drawn all the time")
	}
}

func TestTheLeastSecretFitsInItsMessage(t *testing.T) {
	t.Parallel()
	if got := fmt.Sprintf(i18n.For("en").SecretShort, config.LeastSecret); !strings.Contains(got, fmt.Sprint(config.LeastSecret)) {
		t.Errorf("got %q", got)
	}
}

func TestTheButtonsAtTheTopStayInPlace(t *testing.T) {
	t.Parallel()
	v := drawn(serverView("en", 1))
	pause, gear := v.find(idPause).Box, v.find(fmt.Sprint(idPages, int(settingsPage))).Box
	v.page = settingsPage
	drawn(v)
	if got := v.find(idPause).Box; got != pause {
		t.Errorf("pause went from %v to %v", pause, got)
	}
	if got := v.find(fmt.Sprint(idPages, int(screensPage), ":")); got == nil || got.Box != gear {
		t.Errorf("the button that opened the settings does not close them: %+v", got)
	}
}
