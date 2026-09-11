// Package mdns lets a flit server say where it is, and a client find one,
// without anybody having to type an address.
//
// It speaks just enough DNS-SD to advertise and browse one service type, and
// it lives next to whatever responder the machine already runs: it only ever
// answers for names under _flit._tcp.
package mdns

import (
	"fmt"
	"net"
	"sort"
	"strings"

	"golang.org/x/net/dns/dnsmessage"
)

const (
	// Service is the DNS-SD type every flit server answers for.
	Service = "_flit._tcp.local."
	// metaQuery is how a browser asks a machine which service types it has.
	metaQuery = "_services._dns-sd._udp.local."

	// ttlShared is for records several machines may hold at once, ttlUnique
	// for the ones a single machine owns.
	ttlShared = 4500
	ttlUnique = 120

	// cacheFlush tells listeners to replace what they had for a unique record.
	// unicastReply is the same bit in a question: answer me directly.
	cacheFlush   = 0x8000
	unicastReply = 0x8000

	classINET = 1
)

// Server is one flit server as it appears on the network.
type Server struct {
	// Instance is the screen name, which is what a person recognises.
	Instance string
	// Host is the name the address records are held under. It is ours alone,
	// so it never argues with the name the machine already has.
	Host  string
	Port  int
	Addrs []net.IP
	Text  map[string]string
}

// HostFor builds the host name a screen advertises its addresses under.
func HostFor(instance string) string {
	return "flit-" + strings.ToLower(instance) + ".local."
}

// fqdn is the full service instance name, "pc._flit._tcp.local.".
func (s Server) fqdn() string { return s.Instance + "." + Service }

// Addr is the address a client should dial.
func (s Server) Addr() string {
	if len(s.Addrs) == 0 {
		return ""
	}
	return net.JoinHostPort(s.Addrs[0].String(), fmt.Sprint(s.Port))
}

func (s Server) String() string {
	return fmt.Sprintf("%s at %s", s.Instance, s.Addr())
}

func name(s string) (dnsmessage.Name, error) { return dnsmessage.NewName(s) }

// records lists everything this server is willing to say about itself. The
// pointer record is shared, the rest are ours to overwrite.
func (s Server) records() ([]record, error) {
	fq, err := name(s.fqdn())
	if err != nil {
		return nil, err
	}
	svc, err := name(Service)
	if err != nil {
		return nil, err
	}
	host, err := name(s.Host)
	if err != nil {
		return nil, err
	}
	out := []record{
		{hdr(svc, dnsmessage.TypePTR, ttlShared, false), &dnsmessage.PTRResource{PTR: fq}},
		{hdr(fq, dnsmessage.TypeSRV, ttlUnique, true), &dnsmessage.SRVResource{
			Port: uint16(s.Port), Target: host,
		}},
		{hdr(fq, dnsmessage.TypeTXT, ttlUnique, true), &dnsmessage.TXTResource{TXT: s.txt()}},
	}
	for _, ip := range s.Addrs {
		v4 := ip.To4()
		if v4 == nil {
			continue
		}
		out = append(out, record{
			hdr(host, dnsmessage.TypeA, ttlUnique, true),
			&dnsmessage.AResource{A: [4]byte(v4)},
		})
	}
	return out, nil
}

func (s Server) txt() []string {
	keys := make([]string, 0, len(s.Text))
	for k := range s.Text {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, k+"="+s.Text[k])
	}
	if len(out) == 0 {
		out = []string{""}
	}
	return out
}

type record struct {
	header dnsmessage.ResourceHeader
	body   dnsmessage.ResourceBody
}

func hdr(n dnsmessage.Name, t dnsmessage.Type, ttl uint32, unique bool) dnsmessage.ResourceHeader {
	class := dnsmessage.Class(classINET)
	if unique {
		class |= cacheFlush
	}
	return dnsmessage.ResourceHeader{Name: n, Type: t, Class: class, TTL: ttl}
}
