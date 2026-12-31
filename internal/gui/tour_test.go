package gui

import (
	"fmt"
	"slices"
	"testing"

	"github.com/marcelo-roman/jaywalk/internal/config"
)

func freshView() *view {
	v := views("en", 1)["alone"]
	v.state.HasSecret = false
	return v
}

func TestTheTourWelcomesOnlyWhoHasNotSetUpYet(t *testing.T) {
	t.Parallel()
	v := freshView()
	if !v.welcomes() {
		t.Error("a new machine does not see the tour")
	}
	if v.state.TourSeen = true; v.welcomes() {
		t.Error("the tour opens again after it was closed")
	}
	if serverView("en", 1).welcomes() {
		t.Error("the tour interrupts a server that has machines")
	}
	if c := clientView("en", 1); c.welcomes() != (c.state.Paired == "" && !c.state.HasSecret) {
		t.Error("the tour does not follow the pairing of the client")
	}
}

func TestTheTourGoesToTheEndAndBack(t *testing.T) {
	t.Parallel()
	v := freshView()
	v.startTour()
	last := len(v.steps()) - 1
	for i := range last {
		if drawn(v); v.find(idTourNext) == nil || v.find(idTourSkip) == nil || (v.find(idTourBack) != nil) != (i > 0) {
			t.Fatalf("step %d has the wrong buttons", i)
		}
		v.turnTo(i + 1)
	}
	if drawn(v); v.find(idAdd) == nil || v.find(idServerRole) == nil || v.find(idClientRole) == nil {
		t.Error("the last step does not set up the machine")
	}
	v.state.Server = false
	if drawn(v); v.find(idAdd) != nil || v.find(idTourNext) == nil {
		t.Error("a client is asked to add a machine")
	}
	if v.turnTo(99); v.tour.at != last {
		t.Errorf("the tour went to step %d of %d", v.tour.at, last)
	}
	if v.turnTo(-1); v.tour.at != 0 {
		t.Errorf("the tour went to step %d", v.tour.at)
	}
}

func TestTheTourLeavesOutWhatThisMachineDoesNotHave(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	if slices.Contains(v.steps(), roleStep) || slices.Contains(v.steps(), administratorStep) {
		t.Errorf("got %v", v.steps())
	}
	v.status.Administrator = Asks
	v.state.Hotkeys = config.Hotkeys{}
	if !slices.Contains(v.steps(), administratorStep) || slices.Contains(v.steps(), keysStep) {
		t.Errorf("got %v", v.steps())
	}
}

func TestOnlyTheTourAnswersWhileItIsOpen(t *testing.T) {
	t.Parallel()
	v := serverView("en", 1)
	v.startTour()
	if drawn(v); v.find(idPause) != nil || v.find(idScreen+"media") != nil {
		t.Error("the window behind the tour still answers")
	}
	v.status.Pairing = pairing(3, true)
	if drawn(v); v.find(idTourNext) != nil {
		t.Error("the tour covers the question of another machine")
	}
}

func TestEveryMomentOfTheTourIsDrawn(t *testing.T) {
	t.Parallel()
	v := freshView()
	v.status.Administrator, v.motion.still = Asks, false
	c := newCanvas(v.px(leastWidth-16), v.px(leastHeight-40))
	v.startTour()
	for i := range v.steps() {
		v.turnTo(i)
		for range 70 {
			v.draw(c, v.motion.clock+0.1)
		}
	}
}

func TestTheQuickActionsFollowTheMachine(t *testing.T) {
	t.Parallel()
	server, client := drawn(serverView("en", 1)), drawn(clientView("en", 1))
	if server.find(idLockAll) == nil || server.find(idAdministrator) != nil {
		t.Error("the server has the wrong actions")
	}
	if client.find(idLockAll) != nil || client.find(idClipboard) == nil || client.find(fmt.Sprint(idPages, int(filesPage))) == nil {
		t.Error("the client has the wrong actions")
	}
	client.status.Administrator = Asks
	if drawn(client); client.find(idAdministrator) == nil {
		t.Error("the client cannot allow the administrator windows")
	}
}

func BenchmarkTour(b *testing.B) {
	v := freshView()
	v.scale, v.motion.still = 1.5, false
	v.startTour()
	c := newCanvas(1500, 1000)
	for b.Loop() {
		v.draw(c, v.motion.clock+0.016)
	}
}
