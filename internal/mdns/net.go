package mdns

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sort"
	"strconv"
	"sync"
	"time"

	"golang.org/x/net/ipv4"
)

const port = 5353

var group = net.IPv4(224, 0, 0, 251)

var groupAddr = &net.UDPAddr{IP: group, Port: port}

// Announcer keeps saying, whenever asked, where this server is.
type Announcer struct {
	server Server
	conn   *net.UDPConn
	log    *slog.Logger

	once sync.Once
	done chan struct{}
}

// Advertise starts answering for a server on every interface that can carry
// multicast. It is not fatal for the whole program if this fails: a client
// can always be given an address by hand.
func Advertise(s Server, log *slog.Logger) (*Announcer, error) {
	if s.Instance == "" || s.Port == 0 {
		return nil, fmt.Errorf("mdns: a server needs a name and a port to be advertised")
	}
	if s.Host == "" {
		s.Host = HostFor(s.Instance)
	}
	if len(s.Addrs) == 0 {
		s.Addrs = localAddrs()
	}
	if len(s.Addrs) == 0 {
		return nil, fmt.Errorf("mdns: this machine has no address to advertise")
	}

	conn, joined, err := listen(log)
	if err != nil {
		return nil, err
	}
	log.Info("mdns: listening", "interfaces", joined)

	a := &Announcer{server: s, conn: conn, log: log, done: make(chan struct{})}
	go a.serve()
	go a.announce()
	return a, nil
}

// Server is what this announcer is telling the network about.
func (a *Announcer) Server() Server { return a.server }

func (a *Announcer) serve() {
	buf := make([]byte, 9000)
	for {
		n, src, err := a.conn.ReadFromUDP(buf)
		if err != nil {
			select {
			case <-a.done:
			default:
				a.log.Debug("mdns: stopped listening", "err", err)
			}
			return
		}
		a.log.Debug("mdns: heard", "from", src.String(), "bytes", n)
		reply, unicast, err := answer(buf[:n], src.Port, a.server)
		if err != nil || reply == nil {
			continue
		}
		to := groupAddr
		if unicast {
			to = src
		}
		if _, err := a.conn.WriteToUDP(reply, to); err != nil {
			a.log.Debug("mdns: could not reply", "to", to.String(), "err", err)
		}
	}
}

// announce shouts the records a few times on the way in, which is what makes
// a client that is already looking notice the server at once.
func (a *Announcer) announce() {
	msg, err := announcement(a.server, false)
	if err != nil {
		a.log.Debug("mdns: cannot build the announcement", "err", err)
		return
	}
	for i, wait := range []time.Duration{0, time.Second, 2 * time.Second} {
		select {
		case <-a.done:
			return
		case <-time.After(wait):
		}
		if _, err := a.conn.WriteToUDP(msg, groupAddr); err != nil {
			a.log.Debug("mdns: cannot announce", "attempt", i, "err", err)
			return
		}
	}
}

// Close says goodbye, so nobody keeps looking for a server that left.
func (a *Announcer) Close() error {
	a.once.Do(func() {
		close(a.done)
		if msg, err := announcement(a.server, true); err == nil {
			a.conn.WriteToUDP(msg, groupAddr)
		}
		a.conn.Close()
	})
	return nil
}

// listen opens the mDNS port and subscribes to the group. The socket is bound
// to the wildcard rather than to the group address on purpose: binding to the
// group makes Windows refuse the membership on a real network card whenever a
// virtual switch is in the way, and a server nobody can hear is worse than no
// server at all.
func listen(log *slog.Logger) (*net.UDPConn, []string, error) {
	lc := net.ListenConfig{Control: reuse}
	p, err := lc.ListenPacket(context.Background(), "udp4", ":"+strconv.Itoa(port))
	if err != nil {
		return nil, nil, fmt.Errorf("mdns: cannot listen on the mDNS port: %w", err)
	}
	conn, ok := p.(*net.UDPConn)
	if !ok {
		p.Close()
		return nil, nil, fmt.Errorf("mdns: the mDNS port did not come back as UDP")
	}
	pc := ipv4.NewPacketConn(conn)
	pc.SetMulticastLoopback(true)
	joined := joinAll(pc, log)
	if len(joined) == 0 {
		conn.Close()
		return nil, nil, fmt.Errorf("mdns: no interface would join the multicast group")
	}
	return conn, joined, nil
}

// Browse asks the network which flit servers are around and collects the
// answers for as long as it is given.
//
// The question goes out of every interface from a socket bound to that
// interface's own address. Choosing the interface with a socket option alone
// is not enough on a machine full of virtual switches, where the routing table
// sends multicast somewhere no other screen can hear.
func Browse(ctx context.Context, wait time.Duration, log *slog.Logger) ([]Server, error) {
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	msg, err := question(true)
	if err != nil {
		return nil, err
	}
	probes := openProbes(log)
	if len(probes) == 0 {
		return nil, fmt.Errorf("mdns: no interface would carry the question")
	}
	defer func() {
		for _, p := range probes {
			p.Close()
		}
	}()

	deadline := time.Now().Add(wait)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}

	found := make(chan Server, 64)
	var wg sync.WaitGroup
	for _, p := range probes {
		wg.Add(1)
		go func(c *net.UDPConn) {
			defer wg.Done()
			buf := make([]byte, 9000)
			c.SetReadDeadline(deadline)
			for {
				n, _, err := c.ReadFromUDP(buf)
				if err != nil {
					return
				}
				for _, s := range parse(buf[:n]) {
					select {
					case found <- s:
					default:
					}
				}
			}
		}(p)
	}

	go func() {
		for _, after := range []time.Duration{0, 250 * time.Millisecond, time.Second} {
			select {
			case <-ctx.Done():
				return
			case <-time.After(after):
			}
			for _, p := range probes {
				p.WriteToUDP(msg, groupAddr)
			}
		}
	}()

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()

	servers := map[string]Server{}
	for {
		select {
		case s := <-found:
			if _, seen := servers[s.Instance]; !seen {
				servers[s.Instance] = s
			}
		case <-done:
			return sorted(servers), nil
		case <-ctx.Done():
			return sorted(servers), nil
		}
	}
}

func sorted(m map[string]Server) []Server {
	out := make([]Server, 0, len(m))
	for _, s := range m {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Instance < out[j].Instance })
	return out
}

// openProbes gives one socket per interface that has an address, plus one that
// follows the routing table, so no path is left untried.
func openProbes(log *slog.Logger) []*net.UDPConn {
	var out []*net.UDPConn
	for _, ifi := range multicastInterfaces() {
		addrs, err := ifi.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			n, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			v4 := n.IP.To4()
			if v4 == nil || v4.IsLoopback() || v4.IsLinkLocalUnicast() {
				continue
			}
			conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: v4, Port: 0})
			if err != nil {
				log.Debug("mdns: cannot ask from this interface", "interface", ifi.Name, "err", err)
				continue
			}
			pc := ipv4.NewPacketConn(conn)
			pc.SetMulticastInterface(&ifi)
			pc.SetMulticastTTL(255)
			pc.SetMulticastLoopback(true)
			log.Debug("mdns: asking from", "interface", ifi.Name, "address", v4.String())
			out = append(out, conn)
			break
		}
	}
	if conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0}); err == nil {
		pc := ipv4.NewPacketConn(conn)
		pc.SetMulticastTTL(255)
		pc.SetMulticastLoopback(true)
		out = append(out, conn)
	}
	return out
}

// Lookup finds one server by name, or the only one there is when no name is
// given.
func Lookup(ctx context.Context, instance string, wait time.Duration, log *slog.Logger) (Server, error) {
	servers, err := Browse(ctx, wait, log)
	if err != nil {
		return Server{}, err
	}
	if instance != "" {
		for _, s := range servers {
			if s.Instance == instance {
				return s, nil
			}
		}
		return Server{}, fmt.Errorf("mdns: no flit server called %q answered", instance)
	}
	switch len(servers) {
	case 0:
		return Server{}, fmt.Errorf("mdns: no flit server answered on this network")
	case 1:
		return servers[0], nil
	}
	names := make([]string, len(servers))
	for i, s := range servers {
		names[i] = s.String()
	}
	return Server{}, fmt.Errorf("mdns: several servers answered (%v), say which one with connect: <name>", names)
}

func joinAll(pc *ipv4.PacketConn, log *slog.Logger) []string {
	var joined []string
	for _, ifi := range multicastInterfaces() {
		if err := pc.JoinGroup(&ifi, groupAddr); err != nil {
			log.Debug("mdns: interface refused the group", "interface", ifi.Name, "err", err)
			continue
		}
		joined = append(joined, ifi.Name)
	}
	return joined
}

func multicastInterfaces() []net.Interface {
	all, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []net.Interface
	for _, ifi := range all {
		if ifi.Flags&net.FlagUp == 0 || ifi.Flags&net.FlagMulticast == 0 {
			continue
		}
		if ifi.Flags&net.FlagLoopback != 0 {
			continue
		}
		out = append(out, ifi)
	}
	return out
}

// localAddrs lists the addresses worth telling other machines about.
func localAddrs() []net.IP {
	var out []net.IP
	for _, ifi := range multicastInterfaces() {
		addrs, err := ifi.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			n, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			v4 := n.IP.To4()
			if v4 == nil || v4.IsLoopback() || v4.IsLinkLocalUnicast() {
				continue
			}
			out = append(out, v4)
		}
	}
	return out
}
