package mdns

import (
	"net"
	"strings"

	"golang.org/x/net/dns/dnsmessage"
)

// answer builds the reply this server owes a query, if any. It reports
// whether the reply must go straight back to the asker rather than to the
// group: either the question asked for that, or the asker is not on the mDNS
// port and so is a one-off resolver.
func answer(query []byte, srcPort int, s Server) (reply []byte, unicast bool, err error) {
	var p dnsmessage.Parser
	h, err := p.Start(query)
	if err != nil {
		return nil, false, err
	}
	if h.Response {
		return nil, false, nil
	}
	questions, err := p.AllQuestions()
	if err != nil {
		return nil, false, err
	}

	mine, err := s.records()
	if err != nil {
		return nil, false, err
	}
	var answers, extra []record
	unicast = srcPort != port
	for _, q := range questions {
		if q.Class&unicastReply != 0 {
			unicast = true
		}
		a, x := s.match(q, mine)
		answers = append(answers, a...)
		extra = append(extra, x...)
	}
	if len(answers) == 0 {
		return nil, false, nil
	}

	// A one-off resolver expects its question mirrored back; the group does
	// not, and repeating it there would only be noise.
	echo := questions
	if !unicast || srcPort == port {
		echo = nil
	}
	msg, err := build(h.ID, echo, answers, dedupe(extra, answers))
	return msg, unicast, err
}

// match picks the records that answer one question.
func (s Server) match(q dnsmessage.Question, mine []record) (answers, extra []record) {
	want := strings.ToLower(q.Name.String())
	any := q.Type == dnsmessage.TypeALL

	switch want {
	case metaQuery:
		if q.Type == dnsmessage.TypePTR || any {
			answers = append(answers, pick(mine, dnsmessage.TypePTR)...)
		}
	case Service:
		if q.Type == dnsmessage.TypePTR || any {
			answers = append(answers, pick(mine, dnsmessage.TypePTR)...)
			extra = append(extra, pick(mine, dnsmessage.TypeSRV, dnsmessage.TypeTXT, dnsmessage.TypeA)...)
		}
	case strings.ToLower(s.fqdn()):
		if q.Type == dnsmessage.TypeSRV || any {
			answers = append(answers, pick(mine, dnsmessage.TypeSRV)...)
			extra = append(extra, pick(mine, dnsmessage.TypeA)...)
		}
		if q.Type == dnsmessage.TypeTXT || any {
			answers = append(answers, pick(mine, dnsmessage.TypeTXT)...)
		}
	case strings.ToLower(s.Host):
		if q.Type == dnsmessage.TypeA || any {
			answers = append(answers, pick(mine, dnsmessage.TypeA)...)
		}
	}
	return answers, extra
}

func pick(rs []record, types ...dnsmessage.Type) []record {
	var out []record
	for _, r := range rs {
		for _, t := range types {
			if r.header.Type == t {
				out = append(out, r)
				break
			}
		}
	}
	return out
}

// dedupe drops from extra whatever is already being sent as an answer.
func dedupe(extra, answers []record) []record {
	var out []record
	for _, e := range extra {
		seen := false
		for _, a := range answers {
			if a.header.Type == e.header.Type && a.header.Name == e.header.Name {
				seen = true
				break
			}
		}
		if !seen {
			out = append(out, e)
		}
	}
	return out
}

// announcement is what a server shouts when it arrives, and, with goodbye,
// what it shouts on the way out so nobody keeps a dead address.
func announcement(s Server, goodbye bool) ([]byte, error) {
	rs, err := s.records()
	if err != nil {
		return nil, err
	}
	if goodbye {
		for i := range rs {
			rs[i].header.TTL = 0
		}
	}
	return build(0, nil, rs, nil)
}

// question is the packet a client sends to find the servers on the network.
func question(unicast bool) ([]byte, error) {
	n, err := name(Service)
	if err != nil {
		return nil, err
	}
	class := dnsmessage.Class(classINET)
	if unicast {
		class |= unicastReply
	}
	b := dnsmessage.NewBuilder(nil, dnsmessage.Header{RecursionDesired: false})
	b.EnableCompression()
	if err := b.StartQuestions(); err != nil {
		return nil, err
	}
	if err := b.Question(dnsmessage.Question{Name: n, Type: dnsmessage.TypePTR, Class: class}); err != nil {
		return nil, err
	}
	return b.Finish()
}

func build(id uint16, questions []dnsmessage.Question, answers, extra []record) ([]byte, error) {
	b := dnsmessage.NewBuilder(nil, dnsmessage.Header{
		ID:            id,
		Response:      true,
		Authoritative: true,
	})
	b.EnableCompression()
	if len(questions) > 0 {
		if err := b.StartQuestions(); err != nil {
			return nil, err
		}
		for _, q := range questions {
			// The cache flush and unicast bits share a place; a mirrored
			// question must go back in its plain form.
			q.Class &^= unicastReply
			if err := b.Question(q); err != nil {
				return nil, err
			}
		}
	}
	if err := b.StartAnswers(); err != nil {
		return nil, err
	}
	for _, r := range answers {
		if err := addRecord(&b, r); err != nil {
			return nil, err
		}
	}
	if len(extra) > 0 {
		if err := b.StartAdditionals(); err != nil {
			return nil, err
		}
		for _, r := range extra {
			if err := addRecord(&b, r); err != nil {
				return nil, err
			}
		}
	}
	return b.Finish()
}

func addRecord(b *dnsmessage.Builder, r record) error {
	switch v := r.body.(type) {
	case *dnsmessage.PTRResource:
		return b.PTRResource(r.header, *v)
	case *dnsmessage.SRVResource:
		return b.SRVResource(r.header, *v)
	case *dnsmessage.TXTResource:
		return b.TXTResource(r.header, *v)
	case *dnsmessage.AResource:
		return b.AResource(r.header, *v)
	}
	return nil
}

// parse reads the servers described by a response, wherever in the packet
// their records happen to sit.
func parse(msg []byte) []Server {
	var p dnsmessage.Parser
	h, err := p.Start(msg)
	if err != nil || !h.Response {
		return nil
	}
	if err := p.SkipAllQuestions(); err != nil {
		return nil
	}
	var rs []dnsmessage.Resource
	if answers, err := p.AllAnswers(); err == nil {
		rs = append(rs, answers...)
	}
	if err := p.SkipAllAuthorities(); err == nil {
		if extra, err := p.AllAdditionals(); err == nil {
			rs = append(rs, extra...)
		}
	}

	found := map[string]*Server{}
	hosts := map[string][]net.IP{}
	var order []string

	for _, r := range rs {
		switch v := r.Body.(type) {
		case *dnsmessage.PTRResource:
			if !strings.EqualFold(r.Header.Name.String(), Service) {
				continue
			}
			key := strings.ToLower(v.PTR.String())
			if _, ok := found[key]; !ok {
				found[key] = &Server{Instance: instanceOf(v.PTR.String())}
				order = append(order, key)
			}
		case *dnsmessage.AResource:
			host := strings.ToLower(r.Header.Name.String())
			hosts[host] = append(hosts[host], net.IP(v.A[:]))
		}
	}

	for _, r := range rs {
		key := strings.ToLower(r.Header.Name.String())
		s, ok := found[key]
		if !ok {
			continue
		}
		switch v := r.Body.(type) {
		case *dnsmessage.SRVResource:
			s.Port = int(v.Port)
			s.Host = v.Target.String()
		case *dnsmessage.TXTResource:
			s.Text = parseText(v.TXT)
		}
	}

	out := make([]Server, 0, len(order))
	for _, key := range order {
		s := found[key]
		if s.Port == 0 {
			continue
		}
		s.Addrs = hosts[strings.ToLower(s.Host)]
		if len(s.Addrs) == 0 {
			continue
		}
		out = append(out, *s)
	}
	return out
}

// instanceOf strips the service type off "pc._flit._tcp.local.".
func instanceOf(fqdn string) string {
	if i := strings.Index(fqdn, "."+Service); i > 0 {
		return fqdn[:i]
	}
	return strings.TrimSuffix(fqdn, ".")
}

func parseText(txt []string) map[string]string {
	out := map[string]string{}
	for _, entry := range txt {
		k, v, ok := strings.Cut(entry, "=")
		if ok {
			out[k] = v
		}
	}
	return out
}
