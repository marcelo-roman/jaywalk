package mdns

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"time"
)

const lookEvery = 5 * time.Second

type keeper struct {
	every time.Duration
	where func() string
	start func() (io.Closer, error)
	again func(io.Closer)
	log   *slog.Logger
}

func Keep(ctx context.Context, s Server, log *slog.Logger) {
	keeper{
		every: lookEvery,
		where: whereabouts,
		start: func() (io.Closer, error) {
			a, err := Advertise(s, log)
			if err != nil {
				return nil, err
			}
			log.Info("advertising", "as", a.Server().String(), "service", Service)
			return a, nil
		},
		again: func(c io.Closer) { c.(*Announcer).joinMissing() },
		log:   log,
	}.run(ctx)
}

func (k keeper) run(ctx context.Context) {
	var up io.Closer
	var at, told string
	defer func() {
		if up != nil {
			up.Close()
		}
	}()
	tick := time.NewTicker(k.every)
	defer tick.Stop()
	for {
		now := k.where()
		if up != nil && now != at {
			up.Close()
			up = nil
		}
		if up != nil {
			k.again(up)
		} else if next, err := k.start(); err == nil {
			up, at, told = next, now, ""
		} else if err.Error() != told {
			told = err.Error()
			k.log.Warn("not advertising on the network yet", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func whereabouts() string {
	var b strings.Builder
	for _, ip := range localAddrs() {
		b.WriteString(ip.String())
		b.WriteByte(' ')
	}
	return b.String()
}
