package mdns

import (
	"net"
	"testing"

	"golang.org/x/net/dns/dnsmessage"
)

func testServer() Server {
	return Server{
		Instance: "pc",
		Host:     HostFor("pc"),
		Port:     24801,
		Addrs:    []net.IP{net.IPv4(192, 168, 68, 50).To4()},
		Text:     map[string]string{"screen": "pc", "ver": "dev"},
	}
}

func askFor(t *testing.T, qname string, qtype dnsmessage.Type, unicast bool) []byte {
	t.Helper()
	n, err := dnsmessage.NewName(qname)
	if err != nil {
		t.Fatal(err)
	}
	class := dnsmessage.Class(classINET)
	if unicast {
		class |= unicastReply
	}
	b := dnsmessage.NewBuilder(nil, dnsmessage.Header{ID: 7})
	b.StartQuestions()
	if err := b.Question(dnsmessage.Question{Name: n, Type: qtype, Class: class}); err != nil {
		t.Fatal(err)
	}
	msg, err := b.Finish()
	if err != nil {
		t.Fatal(err)
	}
	return msg
}

func TestAnswersAServiceQuery(t *testing.T) {
	s := testServer()
	reply, _, err := answer(askFor(t, Service, dnsmessage.TypePTR, false), port, s)
	if err != nil {
		t.Fatal(err)
	}
	if reply == nil {
		t.Fatal("a server should answer a query for its own service")
	}

	got := parse(reply)
	if len(got) != 1 {
		t.Fatalf("the reply described %d servers, want 1", len(got))
	}
	if got[0].Instance != "pc" || got[0].Port != 24801 {
		t.Fatalf("got %+v", got[0])
	}
	if len(got[0].Addrs) != 1 || !got[0].Addrs[0].Equal(net.IPv4(192, 168, 68, 50)) {
		t.Fatalf("addresses came back as %v", got[0].Addrs)
	}
	if got[0].Text["screen"] != "pc" {
		t.Fatalf("text came back as %v", got[0].Text)
	}
}

func TestABrowsersQuestionIsUnderstood(t *testing.T) {
	msg, err := question(true)
	if err != nil {
		t.Fatal(err)
	}
	reply, unicast, err := answer(msg, 41234, testServer())
	if err != nil {
		t.Fatal(err)
	}
	if reply == nil {
		t.Fatal("the browser's own question went unanswered")
	}
	if !unicast {
		t.Fatal("a question from an ephemeral port must be answered directly")
	}
	if len(parse(reply)) != 1 {
		t.Fatal("the answer did not describe the server")
	}
}

func TestAnswersTheMetaQuery(t *testing.T) {
	reply, _, err := answer(askFor(t, metaQuery, dnsmessage.TypePTR, false), port, testServer())
	if err != nil {
		t.Fatal(err)
	}
	if reply == nil {
		t.Fatal("a server should say it has a flit service when asked what it has")
	}
}

func TestAnswersForItsOwnHost(t *testing.T) {
	reply, _, err := answer(askFor(t, HostFor("pc"), dnsmessage.TypeA, false), port, testServer())
	if err != nil {
		t.Fatal(err)
	}
	if reply == nil {
		t.Fatal("a server should answer for the host name it advertises")
	}
}

func TestKeepsQuietForEverybodyElse(t *testing.T) {
	s := testServer()
	for _, q := range []struct {
		name string
		typ  dnsmessage.Type
	}{
		{"_ssh._tcp.local.", dnsmessage.TypePTR},
		{"someone-else.local.", dnsmessage.TypeA},
		{"mac._flit._tcp.local.", dnsmessage.TypeSRV},
	} {
		reply, _, err := answer(askFor(t, q.name, q.typ, false), port, s)
		if err != nil {
			t.Fatal(err)
		}
		if reply != nil {
			t.Errorf("answered a question about %s, which is none of its business", q.name)
		}
	}
}

func TestKeepsQuietWhenSomebodyElseAnswers(t *testing.T) {
	msg, err := announcement(testServer(), false)
	if err != nil {
		t.Fatal(err)
	}
	reply, _, err := answer(msg, port, testServer())
	if err != nil {
		t.Fatal(err)
	}
	if reply != nil {
		t.Fatal("an answer is not a question and must not be replied to")
	}
}

func TestUnicastIsAskedForByTheQuestion(t *testing.T) {
	s := testServer()
	_, unicast, err := answer(askFor(t, Service, dnsmessage.TypePTR, false), port, s)
	if err != nil || unicast {
		t.Fatalf("a plain question from the mDNS port should be answered to the group (unicast=%v, err=%v)", unicast, err)
	}
	_, unicast, err = answer(askFor(t, Service, dnsmessage.TypePTR, true), port, s)
	if err != nil || !unicast {
		t.Fatalf("a question that asked for a direct answer should get one (unicast=%v, err=%v)", unicast, err)
	}
}

func TestGoodbyeExpiresEverything(t *testing.T) {
	msg, err := announcement(testServer(), true)
	if err != nil {
		t.Fatal(err)
	}
	var p dnsmessage.Parser
	if _, err := p.Start(msg); err != nil {
		t.Fatal(err)
	}
	p.SkipAllQuestions()
	answers, err := p.AllAnswers()
	if err != nil {
		t.Fatal(err)
	}
	if len(answers) == 0 {
		t.Fatal("a goodbye with no records says nothing")
	}
	for _, r := range answers {
		if r.Header.TTL != 0 {
			t.Errorf("%s still lives for %ds", r.Header.Name, r.Header.TTL)
		}
	}
}

func TestAnnouncementDescribesTheServer(t *testing.T) {
	msg, err := announcement(testServer(), false)
	if err != nil {
		t.Fatal(err)
	}
	got := parse(msg)
	if len(got) != 1 || got[0].Instance != "pc" || got[0].Port != 24801 {
		t.Fatalf("the announcement parsed back as %+v", got)
	}
}

func TestHalfAnAnswerIsNoAnswer(t *testing.T) {
	// A pointer with no address behind it is not something to dial.
	s := testServer()
	s.Addrs = nil
	rs, err := s.records()
	if err != nil {
		t.Fatal(err)
	}
	msg, err := build(0, nil, rs, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := parse(msg); len(got) != 0 {
		t.Fatalf("got %+v, want nothing usable", got)
	}
}
