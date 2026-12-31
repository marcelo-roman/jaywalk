package gui

import (
	"testing"
	"time"
)

func TestTheSecondHalfOfADoubleClickDoesNotReachAnotherButton(t *testing.T) {
	t.Parallel()
	start := time.Now()
	first := press{idLater, 100, 100, start}
	for name, c := range map[string]struct {
		next   press
		strays bool
	}{
		"another button in the same place": {press{idLockAll, 102, 99, start.Add(200 * time.Millisecond)}, true},
		"the same button":                  {press{idLater, 100, 100, start.Add(200 * time.Millisecond)}, false},
		"later":                            {press{idLockAll, 100, 100, start.Add(time.Second)}, false},
		"in another place":                 {press{idLockAll, 160, 100, start.Add(200 * time.Millisecond)}, false},
	} {
		if got := c.next.strays(first, 6); got != c.strays {
			t.Errorf("%s: got %v", name, got)
		}
	}
	if (press{idLockAll, 0, 0, start}).strays(press{}, 6) {
		t.Error("the first press is lost")
	}
}
