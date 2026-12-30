package stats

import (
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type fakeSender struct {
	missing, down bool
	sent          []Event
}

func (f *fakeSender) Available() bool { return !f.missing }

func (f *fakeSender) Send(_ context.Context, events []Event) bool {
	if f.down {
		return false
	}
	f.sent = append(f.sent, events...)
	return true
}

func (f *fakeSender) said() []string {
	var out []string
	for _, e := range f.sent {
		var details []string
		for k, v := range e.Details {
			details = append(details, k+"="+v)
		}
		slices.Sort(details)
		out = append(out, strings.Join(append([]string{e.Name}, details...), " "))
	}
	return out
}

func start(t *testing.T) (*Recorder, *fakeSender, *time.Time) {
	t.Helper()
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	f := &fakeSender{}
	r := New(f)
	r.now = func() time.Time { return now }
	return r, f, &now
}

func everything(r *Recorder) {
	r.Viewed(Settings)
	r.Did(FilesSent, Cancelled)
	r.Met(NoServer)
	r.InUse(2)
}

var yes, no = true, false

func TestNothingIsKeptWithoutAYes(t *testing.T) {
	for _, answer := range []*bool{nil, &no} {
		r, f, _ := start(t)
		r.Allow(answer, true)
		everything(r)
		r.flush(t.Context())
		if len(f.sent) != 0 {
			t.Fatalf("sent %v", f.said())
		}
		r.Allow(&yes, true)
		r.flush(t.Context())
		if got := f.said(); !slices.Equal(got, []string{"app_opened role=server"}) {
			t.Errorf("after the yes it sent %v", got)
		}
	}
}

func TestABuildWithoutAKeySendsNothing(t *testing.T) {
	r, f, _ := start(t)
	f.missing = true
	r.Allow(&yes, true)
	everything(r)
	r.flush(t.Context())
	if len(f.sent) != 0 {
		t.Errorf("sent %v", f.said())
	}
	for _, key := range []string{"", "A-XX-123", "A-EU-", "EU-123", "A-EU-1-2"} {
		if NewAptabase(key, System{}).Available() {
			t.Errorf("%q was taken as a key", key)
		}
	}
	if !NewAptabase("A-EU-123", System{}).Available() {
		t.Error("a good key was refused")
	}
}

func TestEverythingIsSentOnce(t *testing.T) {
	r, f, now := start(t)
	r.Allow(&yes, false)
	r.Allow(&yes, false)
	everything(r)
	everything(r)
	r.Met("")
	r.Met(NoServer)
	r.InUse(0)
	r.flush(t.Context())
	want := []string{
		"app_opened role=client",
		"page_opened page=settings", "action action=files_sent outcome=cancelled", "problem problem=no_server", "in_use machines=2",
		"page_opened page=settings", "action action=files_sent outcome=cancelled", "problem problem=no_server",
	}
	if got := f.said(); !slices.Equal(got, want) {
		t.Errorf("got  %v\nwant %v", got, want)
	}
	f.sent = nil
	*now = now.Add(25 * time.Hour)
	r.InUse(40)
	r.flush(t.Context())
	if got := f.said(); !slices.Equal(got, []string{"in_use machines=5"}) {
		t.Errorf("on the next day it sent %v", got)
	}
}

func TestEventsWaitForTheNetworkAndLeaveWithANo(t *testing.T) {
	r, f, now := start(t)
	r.Allow(&yes, true)
	f.down = true
	r.flush(t.Context())
	r.Viewed(About)
	f.down = false
	r.flush(t.Context())
	if got := f.said(); !slices.Equal(got, []string{"app_opened role=server", "page_opened page=about"}) {
		t.Errorf("sent %v", got)
	}
	r.Viewed(About)
	r.Allow(&no, true)
	r.Allow(&yes, true)
	r.flush(t.Context())
	if len(f.sent) != 2 {
		t.Errorf("a no did not discard what was waiting: %v", f.said())
	}
	r.Viewed(Screens)
	*now = now.Add(21 * time.Hour)
	r.flush(t.Context())
	if len(f.sent) != 2 {
		t.Errorf("an old event was sent: %v", f.said())
	}
}

func TestEventsGoInSmallGroups(t *testing.T) {
	r, f, now := start(t)
	r.Allow(&yes, true)
	for range 300 {
		r.Viewed(Screens)
	}
	r.flush(t.Context())
	if len(f.sent) != largestBatch {
		t.Errorf("%d in the first group", len(f.sent))
	}
	for range 20 {
		r.flush(t.Context())
	}
	if len(f.sent) != longestQueue {
		t.Errorf("%d in all", len(f.sent))
	}
	*now = now.Add(2 * time.Hour)
	r.Viewed(Screens)
	r.flush(t.Context())
	if first, last := f.sent[0].Session, f.sent[len(f.sent)-1].Session; first == last {
		t.Error("a long pause did not start another session")
	}
}

func TestTheServiceGetsItsFormat(t *testing.T) {
	for status, done := range map[int]bool{200: true, 400: true, 408: false, 429: false, 502: false} {
		var got []map[string]any
		var key, path string
		service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key, path = r.Header.Get("App-Key"), r.URL.Path
			body, _ := io.ReadAll(r.Body)
			json.Unmarshal(body, &got)
			w.WriteHeader(status)
		}))
		a := NewAptabase("A-EU-123", System{Name: "Windows", Version: "10.0.26100", Language: func() string { return "pt-BR" }, App: "1.0.0"})
		a.host = service.URL
		at := time.Date(2026, 12, 29, 9, 5, 7, 123456789, time.FixedZone("", -3*3600))
		if a.Send(t.Context(), []Event{{At: at, Session: "1", Name: "page_opened", Details: map[string]string{"page": "about"}}}) != done {
			t.Errorf("wrong answer for %d", status)
		}
		service.Close()
		want := "[map[eventName:page_opened props:map[page:about] sessionId:1 systemProps:map[appVersion:1.0.0 isDebug:false locale:pt-BR osName:Windows osVersion:10.0.26100 sdkVersion:jaywalk@1.0.0] timestamp:2026-12-29T12:05:07.123Z]]"
		if fmt.Sprint(got) != want || key != "A-EU-123" || path != "/api/v0/events" {
			t.Errorf("sent %v with %s to %s", got, key, path)
		}
	}
	a := NewAptabase("A-EU-123", System{Language: func() string { return "" }})
	a.host = "http://127.0.0.1:1"
	if a.Send(t.Context(), []Event{{}}) {
		t.Error("with no network it said that it was sent")
	}
}

func TestThePrivacyPagesListEverything(t *testing.T) {
	names := []string{"app_opened", "page_opened", "action", "problem", "in_use", "role", "page", "outcome", "machines"}
	file, err := parser.ParseFile(token.NewFileSet(), "event.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(file, func(n ast.Node) bool {
		if v, ok := n.(*ast.ValueSpec); ok {
			for _, x := range v.Values {
				text, _ := strconv.Unquote(x.(*ast.BasicLit).Value)
				names = append(names, text)
			}
		}
		return true
	})
	if len(names) < 30 {
		t.Fatalf("only %d names were found in event.go", len(names))
	}
	for _, page := range []string{"privacy.md", "privacy.pt-BR.md", "privacy.es.md"} {
		text, err := os.ReadFile(filepath.Join("..", "..", "docs", page))
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range names {
			if !strings.Contains(string(text), "`"+name+"`") {
				t.Errorf("%s does not mention %s", page, name)
			}
		}
	}
}
