package finder

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/mdns"
)

type Found struct {
	Name    string
	Addrs   []string
	Version string
	ByDNS   bool

	numbers []string
}

func (f Found) String() string { return f.Name + " (" + strings.Join(f.Addrs, ", ") + ")" }

type resolver interface {
	LookupSRV(ctx context.Context, service, proto, name string) (string, []*net.SRV, error)
	LookupHost(ctx context.Context, host string) ([]string, error)
}

func Find(ctx context.Context, wait time.Duration, log *slog.Logger) []Found {
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	var near, far []Found
	var both sync.WaitGroup
	both.Go(func() {
		servers, err := mdns.Browse(ctx, wait, log)
		if err != nil {
			log.Debug("cannot ask the network", "err", err)
		}
		for _, s := range servers {
			f := Found{Name: s.Instance, Version: s.Text["version"]}
			for _, ip := range s.Addrs {
				f.Addrs = append(f.Addrs, net.JoinHostPort(ip.String(), strconv.Itoa(s.Port)))
			}
			near = append(near, f)
		}
	})
	both.Go(func() { far = byDNS(ctx, net.DefaultResolver, suffixes()) })
	both.Wait()
	return merge(near, far)
}

func byDNS(ctx context.Context, r resolver, domains []string) []Found {
	var out []Found
	for _, domain := range domains {
		_, records, err := r.LookupSRV(ctx, "jaywalk", "tcp", domain)
		if err != nil {
			continue
		}
		for _, srv := range records {
			host := strings.TrimSuffix(srv.Target, ".")
			if host == "" {
				continue
			}
			name, _, _ := strings.Cut(strings.ToLower(host), ".")
			port := strconv.Itoa(int(srv.Port))
			f := Found{Name: name, Addrs: []string{net.JoinHostPort(host, port)}, ByDNS: true}
			ips, _ := r.LookupHost(ctx, host)
			for _, ip := range ips {
				f.numbers = append(f.numbers, net.JoinHostPort(ip, port))
			}
			out = append(out, f)
		}
	}
	return out
}

func (f Found) is(other Found) bool {
	return strings.EqualFold(f.Name, other.Name) ||
		slices.ContainsFunc(other.numbers, func(a string) bool { return slices.Contains(f.Addrs, a) || slices.Contains(f.numbers, a) })
}

func merge(lists ...[]Found) []Found {
	var out []Found
	for _, list := range lists {
		for _, f := range list {
			i := slices.IndexFunc(out, func(o Found) bool { return o.is(f) })
			if i < 0 {
				out = append(out, f)
				continue
			}
			for _, a := range f.Addrs {
				if !slices.Contains(out[i].Addrs, a) {
					out[i].Addrs = append(out[i].Addrs, a)
				}
			}
		}
	}
	slices.SortFunc(out, func(a, b Found) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}

func One(all []Found, name string) (Found, error) {
	if name != "" {
		for _, f := range all {
			if strings.EqualFold(f.Name, name) {
				return f, nil
			}
		}
		return Found{}, fmt.Errorf("no Jaywalk server called %q answered", name)
	}
	switch len(all) {
	case 0:
		return Found{}, ErrNobody
	case 1:
		return all[0], nil
	}
	return Found{}, fmt.Errorf("%w: %v", ErrMany, all)
}

func Written(text string) []string {
	var out []string
	for _, part := range strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ';' || r == ' ' }) {
		if _, _, err := net.SplitHostPort(part); err != nil {
			part = net.JoinHostPort(strings.Trim(part, "[]"), config.DefaultPort)
		}
		out = append(out, part)
	}
	return out
}
