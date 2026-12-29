package client

import (
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/marcelo-roman/pointerdeck/internal/geom"
	"github.com/marcelo-roman/pointerdeck/internal/hid"
	"github.com/marcelo-roman/pointerdeck/internal/platform"
)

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

	received, applied, held int
	lastBefore, lastAfter   geom.Point
	measuredAt              time.Time
}

func (c *Client) Arrangement() string {
	if v, ok := c.arrangement.Load().(string); ok {
		return v
	}
	return ""
}

func (c *Client) Status() string {
	if v, ok := c.state.Load().(string); ok {
		return v
	}
	return "starting"
}

func (c *Client) says(text string) { c.state.Store(text) }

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
