package client

import (
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/geom"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/platform"
	"github.com/marcelo-roman/jaywalk/internal/wire"
)

const (
	tellEvery  = 50 * time.Millisecond
	offerEvery = 150 * time.Millisecond
)

type Options struct {
	Name string

	Connect string

	Server    string
	Last      string
	Secret    []byte
	Reconnect time.Duration
	Swaps     map[hid.Usage]hid.Usage
	Version   string
	Log       *slog.Logger

	SameCharacters bool

	Injector platform.Injector
	Share    func(conn *wire.Conn)
	Removed  func()
	Refused  func()
	Lock     func()
	Moved    func(server, address string)
	Lead     func(server string, plan []byte) (port uint16, err error)
	Offered  func(side geom.Side, at geom.Point)
	Paired   bool
}

type Client struct {
	opts Options
	in   platform.Injector
	log  *slog.Logger

	typist    platform.Typist
	typed     map[hid.Usage]hid.Usage
	composing bool
	concealed hid.Modifier

	here bool
	area geom.Rect
	mods hid.Modifier

	state       atomic.Value
	arrangement atomic.Value
	pointer     atomic.Bool
	paused      atomic.Bool
	conn        atomic.Pointer[wire.Conn]
	allowed     atomic.Pointer[geom.Rect]

	received, applied, held int
	lastBefore, lastAfter   geom.Point
	measuredAt              time.Time
	toldAt                  time.Time

	server    string
	misses    int
	guessing  bool
	pulling   bool
	offeredAt time.Time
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

type Problem uint8

const (
	NoProblem Problem = iota
	Nobody
	Several
	Unreachable
	WrongSecret
	OtherVersion
	Removed
	NameClash
)

type status struct {
	phase   Phase
	server  string
	problem Problem
}

func (c *Client) Status() (Phase, string) {
	v, _ := c.state.Load().(status)
	return v.phase, v.server
}

func (c *Client) Problem() Problem {
	v, _ := c.state.Load().(status)
	return v.problem
}

func (c *Client) Pause(on bool) {
	if c.paused.Swap(on) == on {
		return
	}
	c.log.Info("sharing paused", "paused", on)
	if conn := c.conn.Load(); conn != nil {
		conn.Write(wire.State{Paused: on})
	}
}

func (c *Client) Ask() bool {
	conn := c.conn.Load()
	return conn != nil && conn.Write(wire.Ask{}) == nil
}

func (c *Client) Address() string {
	if conn := c.conn.Load(); conn != nil {
		return conn.RemoteAddr().String()
	}
	return ""
}

func (c *Client) Area() geom.Rect {
	if area := c.allowed.Load(); area != nil {
		return *area
	}
	return geom.Rect{}
}

func (c *Client) Here() bool { return c.pointer.Load() }

func (c *Client) now(p Phase, server string) { c.state.Store(status{phase: p, server: server}) }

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
	c := &Client{opts: opts, in: in, log: opts.Log, typed: map[hid.Usage]hid.Usage{}}
	if opts.SameCharacters {
		c.typist, _ = in.(platform.Typist)
	}
	c.area = in.Bounds()
	return c, nil
}
