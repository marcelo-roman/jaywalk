//go:build windows

package platform

import "testing"

func TestTheMonitorsCanBeAskedForeverWithoutEndingTheProgram(t *testing.T) {
	first := monitors()
	if len(first) == 0 {
		t.Fatal("this machine has no monitor")
	}
	for range 2500 {
		if got := monitors(); len(got) != len(first) || got[0] != first[0] {
			t.Fatalf("got %v, then %v", first, got)
		}
	}
}
