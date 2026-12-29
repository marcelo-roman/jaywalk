package client

import (
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/platform"
)

const tellEvery = 50 * time.Millisecond

type Options struct {
	Name string

	Connect string

	Server    string
	Secret    []byte
	Reconnect time.Duration
	Swaps     map[hid.Usage]hid.Usage
	Version   string
	Log       *slog.Logger

	Injector platform.Injector
}

type Client struct {
	opts Options
	in   platform.Injector
	log  *slog.Logger

	here bool
	area geom.Rect
	mods hid.Modifier

	state       atomic.Value
	arrangement atomic.Value
	pointer     atomic.Bool

	received, applied, held int
	lastBefore, lastAfter   geom.Point
	measuredAt              time.Time
	toldAt                  time.Time
}

func (c *Client) Arrangement() string {
	if v, ok := c.arrangement.Load().(string); ok {
		return v
	}
	return ""
}

type Phase uint8

const (
	Starting Phase = iota
	Searching
	Connected
)

type status struct {
	phase  Phase
	server string
}

func (c *Client) Status() (Phase, string) {
	v, _ := c.state.Load().(status)
	return v.phase, v.server
}

func (c *Client) Here() bool { return c.pointer.Load() }

func (c *Client) now(p Phase, server string) { c.state.Store(status{p, server}) }

func New(opts Options) (*Client, error) {
	if opts.Log == nil {
		opts.Log = slog.Default()
	}
	if opts.Reconnect <= 0 {
		opts.Reconnect = 2 * time.Second
	}
	in := opts.Injector
	if in == nil {
		var err error
		if in, err = platform.NewInjector(); err != nil {
			return nil, err
		}
	}
	c := &Client{opts: opts, in: in, log: opts.Log}
	c.area = in.Bounds()
	return c, nil
}
