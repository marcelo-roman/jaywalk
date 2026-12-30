package wire

import (
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"
	"net"
	"slices"
	"time"
)

const (
	sessionLabel = "jaywalk session v2"
	pairingLabel = "jaywalk pairing v2"
)

type Known struct {
	Machine string
	Secret  []byte
}

type Visitor struct {
	Conn     *Conn
	First    Message
	Key      string
	Stranger bool
}

func Accept(nc net.Conn, known []Known) (Visitor, error) {
	defer hurry(nc)()
	mine, theirs, err := greet(nc, magic, magic, stranger)
	if err != nil {
		return Visitor{}, err
	}
	if [4]byte(theirs) == stranger {
		c, err := meet(nc, mine, theirs, false)
		return Visitor{Conn: c, Stranger: true}, err
	}
	shared, transcript, err := exchange(nc, mine, theirs, false, sessionLabel)
	if err != nil {
		return Visitor{}, err
	}
	c := newConn(nc, nil, nil)
	sealed, err := c.frame()
	if err != nil {
		return Visitor{}, err
	}
	for _, k := range known {
		if len(k.Secret) == 0 {
			continue
		}
		send, recv, err := keys(slices.Concat(shared, k.Secret), transcript, false)
		if err != nil {
			return Visitor{}, err
		}
		plain, err := recv.Open(nil, nonceFor(0), sealed, nil)
		if err != nil {
			continue
		}
		c.send, c.recv, c.recvCtr = send, recv, 1
		first, err := Decode(plain)
		return Visitor{Conn: c, First: first, Key: k.Machine}, err
	}
	return Visitor{}, ErrSecret
}

func Knock(addr string, timeout time.Duration) (*Conn, error) {
	nc, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return nil, err
	}
	defer hurry(nc)()
	mine, theirs, err := greet(nc, stranger, magic)
	if err == nil {
		var c *Conn
		if c, err = meet(nc, mine, theirs, true); err == nil {
			return c, nil
		}
	}
	nc.Close()
	return nil, err
}

func meet(nc net.Conn, mine, theirs []byte, dialer bool) (*Conn, error) {
	shared, transcript, err := exchange(nc, mine, theirs, dialer, pairingLabel)
	if err != nil {
		return nil, err
	}
	send, recv, err := keys(shared, transcript, dialer)
	if err != nil {
		return nil, err
	}
	c := newConn(nc, send, recv)
	c.transcript = transcript
	return c, nil
}

func exchange(nc net.Conn, mine, theirs []byte, dialer bool, label string) (shared, transcript []byte, err error) {
	own, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	public := own.PublicKey().Bytes()
	if _, err := nc.Write(public); err != nil {
		return nil, nil, err
	}
	other := make([]byte, len(public))
	if _, err := io.ReadFull(nc, other); err != nil {
		return nil, nil, fmt.Errorf("wire: handshake: %w", err)
	}
	peer, err := ecdh.X25519().NewPublicKey(other)
	if err != nil {
		return nil, nil, err
	}
	if shared, err = own.ECDH(peer); err != nil {
		return nil, nil, err
	}
	said := [][]byte{theirs, mine, other, public}
	if dialer {
		said = [][]byte{mine, theirs, public, other}
	}
	h := sha256.New()
	h.Write([]byte(label))
	for _, part := range said {
		h.Write(part)
	}
	return shared, h.Sum(nil), nil
}

func (c *Conn) Transcript() []byte { return c.transcript }
