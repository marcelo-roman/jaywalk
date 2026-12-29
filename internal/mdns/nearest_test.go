package mdns

import (
	"net"
	"testing"
)

func TestTheAddressThatAnsweredComesFirst(t *testing.T) {
	virtual, wifi := net.IPv4(192, 168, 77, 1), net.IPv4(192, 168, 15, 83)
	got := nearestFirst([]net.IP{virtual, wifi}, wifi)
	if len(got) != 2 || !got[0].Equal(wifi) || !got[1].Equal(virtual) {
		t.Errorf("got %v", got)
	}
	if got = nearestFirst([]net.IP{virtual, wifi}, net.IPv4(10, 0, 0, 1)); !got[0].Equal(virtual) {
		t.Errorf("got %v", got)
	}
}
