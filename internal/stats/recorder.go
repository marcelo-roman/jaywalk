package stats

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"strconv"
	"sync"
	"time"
)

type Sender interface {
	Available() bool
	Send(ctx context.Context, events []Event) (done bool)
}

const (
	largestBatch = 25
	longestQueue = 200
	sendEvery    = time.Minute
	longestPause = time.Hour
	oldestEvent  = 20 * time.Hour
	day          = 24 * time.Hour
	mostMachines = 5
)

type Recorder struct {
	sender Sender
	now    func() time.Time

	mu       sync.Mutex
	allowed  bool
	role     string
	opened   bool
	waiting  []Event
	session  string
	last     time.Time
	usedLast time.Time
	problem  Problem
}

func New(sender Sender) *Recorder { return &Recorder{sender: sender, now: time.Now} }

func (r *Recorder) Available() bool { return r.sender.Available() }

func (r *Recorder) Allow(answer *bool, server bool) {
	if !r.Available() {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.role = "client"
	if server {
		r.role = "server"
	}
	if r.allowed = answer != nil && *answer; !r.allowed {
		r.waiting = nil
		return
	}
	if !r.opened {
		r.opened = true
		r.count("app_opened", map[string]string{"role": r.role})
	}
}

func (r *Recorder) Viewed(p Page) { r.add("page_opened", map[string]string{"page": string(p)}) }

func (r *Recorder) Did(a Action, o Outcome) {
	r.add("action", map[string]string{"action": string(a), "outcome": string(o)})
}

func (r *Recorder) Met(p Problem) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p == r.problem {
		return
	}
	if r.problem = p; p != "" {
		r.count("problem", map[string]string{"problem": string(p)})
	}
}

func (r *Recorder) InUse(machines int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if machines == 0 || r.now().Sub(r.usedLast) < day {
		return
	}
	if r.count("in_use", map[string]string{"machines": strconv.Itoa(min(machines, mostMachines))}) {
		r.usedLast = r.now()
	}
}

func (r *Recorder) add(name string, details map[string]string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.count(name, details)
}

func (r *Recorder) count(name string, details map[string]string) bool {
	if !r.allowed || len(r.waiting) >= longestQueue {
		return false
	}
	now := r.now()
	if r.session == "" || now.Sub(r.last) > longestPause {
		r.session = newSession(now)
	}
	r.last = now
	r.waiting = append(r.waiting, Event{At: now, Session: r.session, Name: name, Details: details})
	return true
}

func newSession(now time.Time) string {
	n, _ := rand.Int(rand.Reader, big.NewInt(100_000_000))
	return fmt.Sprintf("%d%08d", now.Unix(), n)
}

func (r *Recorder) Run(ctx context.Context) {
	if !r.Available() {
		return
	}
	t := time.NewTicker(sendEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			r.flush(ctx)
		}
	}
}

func (r *Recorder) flush(ctx context.Context) {
	events := r.take()
	if len(events) == 0 || r.sender.Send(ctx, events) {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.allowed {
		r.waiting = append(events, r.waiting...)
	}
}

func (r *Recorder) take() []Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	var fresh []Event
	for _, e := range r.waiting {
		if now.Sub(e.At) <= oldestEvent {
			fresh = append(fresh, e)
		}
	}
	n := min(len(fresh), largestBatch)
	r.waiting = append([]Event(nil), fresh[n:]...)
	return fresh[:n:n]
}
