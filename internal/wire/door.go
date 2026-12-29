package wire

import (
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"io"
	"net"
	"time"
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
	salt := saltFor(false, mine, theirs)
	c := newConn(nc, nil, nil)
	sealed, err := c.frame()
	if err != nil {
		return Visitor{}, err
	}
	for _, k := range known {
		send, recv, err := keys(k.Secret, salt, false)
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
	own, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	public := own.PublicKey().Bytes()
	if _, err := nc.Write(public); err != nil {
		return nil, err
	}
	other := make([]byte, len(public))
	if _, err := io.ReadFull(nc, other); err != nil {
		return nil, err
	}
	peer, err := ecdh.X25519().NewPublicKey(other)
	if err != nil {
		return nil, err
	}
	shared, err := own.ECDH(peer)
	if err != nil {
		return nil, err
	}
	said := [][]byte{theirs, mine, other, public}
	if dialer {
		said = [][]byte{mine, theirs, public, other}
	}
	h := sha256.New()
	h.Write([]byte("jaywalk pairing v1"))
	for _, part := range said {
		h.Write(part)
	}
	transcript := h.Sum(nil)
	send, recv, err := keys(shared, transcript, dialer)
	if err != nil {
		return nil, err
	}
	c := newConn(nc, send, recv)
	c.transcript = transcript
	return c, nil
}

func (c *Conn) Transcript() []byte { return c.transcript }
