package setup

import (
	"testing"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/config"
)

func TestTheInvitationWaitsAndStopsAfterTwoRefusals(t *testing.T) {
	var c config.Config
	day := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	invites := func(days int) bool {
		s := State{InviteOn: c.InviteOn, Invited: c.Invited}
		return s.Invites(day.AddDate(0, 0, days))
	}
	if invites(1000) {
		t.Error("invites before the first connection")
	}
	StartInvitation(&c, day)
	StartInvitation(&c, day.AddDate(0, 0, 5))
	if invites(6) || !invites(7) {
		t.Errorf("the first invitation is on %s", c.InviteOn)
	}
	PostponeInvitation(&c, day.AddDate(0, 0, 7))
	if invites(36) || !invites(37) {
		t.Errorf("the second invitation is on %s", c.InviteOn)
	}
	PostponeInvitation(&c, day.AddDate(0, 0, 37))
	if invites(1000) {
		t.Error("invites after two refusals")
	}
}

func TestTheInvitationEndsWhenItIsAccepted(t *testing.T) {
	c := config.Config{InviteOn: "2027-01-01"}
	EndInvitation(&c)
	s := State{InviteOn: c.InviteOn, Invited: c.Invited}
	if s.Invites(time.Date(2028, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Error("invites again")
	}
}
