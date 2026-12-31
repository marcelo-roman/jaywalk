package setup

import (
	"time"

	"github.com/marcelo-roman/jaywalk/internal/config"
)

const (
	inviteAfter = 7
	inviteAgain = 30
	mostInvites = 2
)

func StartInvitation(c *config.Config, now time.Time) {
	if c.InviteOn == "" {
		c.InviteOn = now.AddDate(0, 0, inviteAfter).Format(time.DateOnly)
	}
}

func PostponeInvitation(c *config.Config, now time.Time) {
	c.Invited++
	c.InviteOn = now.AddDate(0, 0, inviteAgain).Format(time.DateOnly)
}

func EndInvitation(c *config.Config) { c.Invited = mostInvites }

func (s *State) Invites(now time.Time) bool {
	return s.InviteOn != "" && s.Invited < mostInvites && now.Format(time.DateOnly) >= s.InviteOn
}
