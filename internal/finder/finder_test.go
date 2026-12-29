package finder

import (
	"context"
	"errors"
	"net"
	"reflect"
	"testing"
)

type zone map[string][]*net.SRV

func (z zone) LookupSRV(_ context.Context, service, proto, name string) (string, []*net.SRV, error) {
	if r, ok := z[service+"."+proto+"."+name]; ok {
		return name, r, nil
	}
	return "", nil, errors.New("no such host")
}

func (z zone) LookupHost(_ context.Context, host string) ([]string, error) {
	if host == "Desk.office.example" {
		return []string{"10.0.0.7"}, nil
	}
	return nil, errors.New("no such host")
}

func TestTheDNSOfTheCompanyKnowsTheServer(t *testing.T) {
	z := zone{"jaywalk.tcp.office.example": {{Target: "Desk.office.example.", Port: 24801}, {Target: ".", Port: 1}}}
	got := byDNS(context.Background(), z, []string{"nothing.example", "office.example"})
	want := []Found{{Name: "desk", Addrs: []string{"Desk.office.example:24801"}, ByDNS: true, numbers: []string{"10.0.0.7:24801"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
}

func TestTheSameServerFoundTwiceIsOne(t *testing.T) {
	got := merge([]Found{{Name: "Desk", Addrs: []string{"a:1"}}}, []Found{{Name: "desk", Addrs: []string{"a:1", "b:1"}, ByDNS: true}, {Name: "attic", Addrs: []string{"c:1"}}})
	want := []Found{{Name: "attic", Addrs: []string{"c:1"}}, {Name: "Desk", Addrs: []string{"a:1", "b:1"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
}

func TestAnotherNameForTheSameAddressIsTheSameServer(t *testing.T) {
	got := merge(
		[]Found{{Name: "roman-dell", Addrs: []string{"10.0.0.7:1"}}},
		[]Found{{Name: "desk", Addrs: []string{"desk.example:1"}, ByDNS: true, numbers: []string{"10.0.0.7:1"}}, {Name: "attic", Addrs: []string{"attic.example:1"}, numbers: []string{"10.0.0.8:1"}}})
	if len(got) != 2 || got[1].Name != "roman-dell" || len(got[1].Addrs) != 2 {
		t.Errorf("got %+v", got)
	}
}

func TestOne(t *testing.T) {
	a, b := Found{Name: "a"}, Found{Name: "b"}
	if _, err := One(nil, ""); !errors.Is(err, ErrNobody) {
		t.Errorf("got %v", err)
	}
	if f, err := One([]Found{a}, ""); err != nil || f.Name != "a" {
		t.Errorf("got %v %v", f, err)
	}
	if _, err := One([]Found{a, b}, ""); !errors.Is(err, ErrMany) {
		t.Errorf("got %v", err)
	}
	if f, err := One([]Found{a, b}, "B"); err != nil || f.Name != "b" {
		t.Errorf("got %v %v", f, err)
	}
	if _, err := One([]Found{a}, "c"); err == nil {
		t.Error("c did not answer")
	}
}

func TestWrittenAddresses(t *testing.T) {
	got := Written("desk, 10.0.0.2:9000;fe80::1 [::1]:7")
	want := []string{"desk:24801", "10.0.0.2:9000", "[fe80::1]:24801", "[::1]:7"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q", got)
	}
}
