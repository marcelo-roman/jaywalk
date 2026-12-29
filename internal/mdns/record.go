package mdns

import (
	"fmt"
	"net"
	"sort"
	"strings"

	"golang.org/x/net/dns/dnsmessage"
)

const (
	Service = "_pointerdeck._tcp.local."

	metaQuery = "_services._dns-sd._udp.local."

	ttlShared = 4500
	ttlUnique = 120

	cacheFlush   = 0x8000
	unicastReply = 0x8000

	classINET = 1
)

type Server struct {
	Instance string

	Host  string
	Port  int
	Addrs []net.IP
	Text  map[string]string
}

func HostFor(instance string) string {
	return "pointerdeck-" + strings.ToLower(instance) + ".local."
}

func (s Server) fqdn() string { return s.Instance + "." + Service }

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
