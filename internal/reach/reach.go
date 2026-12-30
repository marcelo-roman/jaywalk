package reach

import (
	"encoding/hex"
	"errors"
	"net"
	"net/netip"
	"strings"
)

type Way string

const (
	Desktop  Way = "desktop"
	Folders  Way = "folders"
	Terminal Way = "terminal"
	Wake     Way = "wake"
)

var (
	ErrAddress  = errors.New("no address")
	ErrHardware = errors.New("no hardware address")
)

const usable = "abcdefghijklmnopqrstuvwxyz0123456789.-_:"

func Usable(address string) bool {
	return address != "" && !strings.HasPrefix(address, "-") && strings.Trim(strings.ToLower(address), usable) == ""
}

func Open(way Way, address, hardware string) error {
	if way == Wake {
		return wake(hardware)
	}
	if !Usable(address) {
		return ErrAddress
	}
	return open(way, address)
}

func bracketed(address string) string {
	if ip, err := netip.ParseAddr(address); err == nil && ip.Is6() {
		return "[" + address + "]"
	}
	return address
}

func shared(address string) string {
	if ip, err := netip.ParseAddr(address); err == nil && ip.Is6() {
		return `\\` + strings.ReplaceAll(address, ":", "-") + ".ipv6-literal.net"
	}
	return `\\` + address
}

func packet(hardware string) ([]byte, error) {
	mac, err := hex.DecodeString(strings.NewReplacer(":", "", "-", "").Replace(hardware))
	if err != nil || len(mac) != 6 {
		return nil, ErrHardware
	}
	out := []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}
	for range 16 {
		out = append(out, mac...)
	}
	return out, nil
}

func wake(hardware string) error {
	body, err := packet(hardware)
	if err != nil {
		return err
	}
	c, err := net.ListenPacket("udp4", ":0")
	if err != nil {
		return err
	}
	defer c.Close()
	sent := false
	for _, to := range broadcasts() {
		_, failed := c.WriteTo(body, &net.UDPAddr{IP: to, Port: 9})
		if err = failed; failed == nil {
			sent = true
		}
	}
	if sent {
		return nil
	}
	return err
}

func broadcasts() []net.IP {
	out := []net.IP{net.IPv4bcast}
	all, _ := net.InterfaceAddrs()
	for _, a := range all {
		n, ok := a.(*net.IPNet)
		if !ok || n.IP.To4() == nil || !n.IP.IsPrivate() || len(n.Mask) != net.IPv4len {
			continue
		}
		last := make(net.IP, net.IPv4len)
		for i, b := range n.IP.To4() {
			last[i] = b | ^n.Mask[i]
		}
		out = append(out, last)
	}
	return out
}
