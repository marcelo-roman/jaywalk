package stats

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

var hosts = map[string]string{"EU": "https://eu.aptabase.com", "US": "https://us.aptabase.com"}

type System struct {
	Name     string
	Version  string
	Language func() string
	App      string
}

type Aptabase struct {
	key    string
	host   string
	system System
	web    *http.Client
}

func NewAptabase(key string, system System) *Aptabase {
	a := &Aptabase{key: key, system: system, web: &http.Client{Timeout: 10 * time.Second}}
	if parts := strings.Split(key, "-"); len(parts) == 3 && parts[0] == "A" && parts[2] != "" {
		a.host = hosts[parts[1]]
	}
	return a
}

func (a *Aptabase) Available() bool { return a.host != "" }

type sentEvent struct {
	Timestamp string            `json:"timestamp"`
	Session   string            `json:"sessionId"`
	Name      string            `json:"eventName"`
	System    sentSystem        `json:"systemProps"`
	Details   map[string]string `json:"props,omitempty"`
}

type sentSystem struct {
	Debug   bool   `json:"isDebug"`
	Name    string `json:"osName"`
	Version string `json:"osVersion"`
	Locale  string `json:"locale"`
	App     string `json:"appVersion"`
	SDK     string `json:"sdkVersion"`
}

func (a *Aptabase) Send(ctx context.Context, events []Event) bool {
	system := sentSystem{Name: a.system.Name, Version: a.system.Version, Locale: a.system.Language(), App: a.system.App, SDK: "jaywalk@" + a.system.App}
	all := make([]sentEvent, len(events))
	for i, e := range events {
		all[i] = sentEvent{e.At.UTC().Format("2006-01-02T15:04:05.000Z"), e.Session, e.Name, system, e.Details}
	}
	body, err := json.Marshal(all)
	if err != nil {
		return true
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.host+"/api/v0/events", bytes.NewReader(body))
	if err != nil {
		return true
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("App-Key", a.key)
	req.Header.Set("User-Agent", "jaywalk")
	res, err := a.web.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	io.Copy(io.Discard, io.LimitReader(res.Body, 64<<10))
	return res.StatusCode != http.StatusRequestTimeout && res.StatusCode != http.StatusTooManyRequests && res.StatusCode < 500
}
