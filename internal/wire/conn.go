package wire

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"sync"
	"time"
)

const (
	Version = 1

	nonceLen         = 16
	tagLen           = 16
	maxFrame         = 1 << 16
	handshakeSz      = 4 + 1 + nonceLen
	handshakeTimeout = 10 * time.Second
	readAhead        = 4096
)

var (
	magic    = [4]byte{'P', 'D', 'C', 'K'}
	stranger = [4]byte{'J', 'W', 'P', 'R'}
)

var (
	ErrVersion = errors.New("wire: protocol version mismatch")
	ErrSecret  = errors.New("wire: decrypt failed, secrets do not match")
)

type Conn struct {
	net  net.Conn
	send cipher.AEAD
	recv cipher.AEAD

	mu      sync.Mutex
	sendCtr uint64
	recvCtr uint64

	in  *bufio.Reader
	hdr []byte
	buf []byte

	transcript []byte
}

func newConn(nc net.Conn, send, recv cipher.AEAD) *Conn {
	return &Conn{
		net:  nc,
		in:   bufio.NewReaderSize(nc, readAhead),
		hdr:  make([]byte, 4),
		buf:  make([]byte, maxFrame),
		send: send,
		recv: recv,
	}
}

func Dial(addr string, secret []byte, timeout time.Duration) (*Conn, error) {
	nc, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return nil, err
	}
	c, err := Client(nc, secret)
	if err != nil {
		nc.Close()
		return nil, err
	}
	return c, nil
}

func Client(nc net.Conn, secret []byte) (*Conn, error) { return handshake(nc, secret, true) }

func Server(nc net.Conn, secret []byte) (*Conn, error) { return handshake(nc, secret, false) }

func handshake(nc net.Conn, secret []byte, isClient bool) (*Conn, error) {
	if len(secret) == 0 {
		return nil, errors.New("wire: empty secret")
	}
	defer hurry(nc)()
	mine, theirs, err := greet(nc, magic, magic)
	if err != nil {
		return nil, err
	}
	send, recv, err := keys(secret, saltFor(isClient, mine, theirs), isClient)
	if err != nil {
		return nil, err
	}
	return newConn(nc, send, recv), nil
}

func hurry(nc net.Conn) (done func()) {
	if tc, ok := nc.(*net.TCPConn); ok {
		tc.SetNoDelay(true)
	}
	nc.SetDeadline(time.Now().Add(handshakeTimeout))
	return func() { nc.SetDeadline(time.Time{}) }
}

func greet(nc net.Conn, as [4]byte, welcome ...[4]byte) (mine, theirs []byte, err error) {
	mine = make([]byte, handshakeSz)
	copy(mine, as[:])
	mine[4] = Version
	if _, err := rand.Read(mine[5:]); err != nil {
		return nil, nil, err
	}
	if _, err := nc.Write(mine); err != nil {
		return nil, nil, err
	}
	theirs = make([]byte, handshakeSz)
	if _, err := io.ReadFull(nc, theirs); err != nil {
		return nil, nil, fmt.Errorf("wire: handshake: %w", err)
	}
	if err := checkGreeting(theirs, welcome); err != nil {
		return nil, nil, err
	}
	return mine, theirs, nil
}

func checkGreeting(theirs []byte, welcome [][4]byte) error {
	if !slices.Contains(welcome, [4]byte(theirs)) {
		return errors.New("wire: not a Jaywalk peer")
	}
	if theirs[4] != Version {
		return fmt.Errorf("%w: peer speaks v%d, this build speaks v%d", ErrVersion, theirs[4], Version)
	}
	return nil
}

func saltFor(isClient bool, mine, theirs []byte) []byte {
	first, second := theirs[5:], mine[5:]
	if isClient {
		first, second = mine[5:], theirs[5:]
	}
	salt := make([]byte, 2*nonceLen)
	copy(salt, first)
	copy(salt[nonceLen:], second)
	return salt
}

func keys(secret, salt []byte, isClient bool) (send, recv cipher.AEAD, err error) {
	c2s, err := aead(secret, salt, "jaywalk v1 client to server")
	if err != nil {
		return nil, nil, err
	}
	s2c, err := aead(secret, salt, "jaywalk v1 server to client")
	if err != nil {
		return nil, nil, err
	}
	if isClient {
		return c2s, s2c, nil
	}
	return s2c, c2s, nil
}

func aead(secret, salt []byte, info string) (cipher.AEAD, error) {
	key, err := hkdf.Key(sha256.New, secret, salt, info, 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func nonceFor(ctr uint64) []byte {
	var n [12]byte
	binary.BigEndian.PutUint64(n[4:], ctr)
	return n[:]
}

func (c *Conn) Write(m Message) error {
	plain := Encode(m)
	c.mu.Lock()
	defer c.mu.Unlock()
	nonce := nonceFor(c.sendCtr)
	c.sendCtr++
	out := make([]byte, 4, 4+len(plain)+c.send.Overhead())
	out = c.send.Seal(out, nonce, plain, nil)
	body := len(out) - 4
	if body > maxFrame {
		return errors.New("wire: frame too large")
	}
	binary.BigEndian.PutUint32(out, uint32(body))
	_, err := c.net.Write(out)
	return err
}

func (c *Conn) Read() (Message, error) {
	sealed, err := c.frame()
	if err != nil {
		return nil, err
	}
	nonce := nonceFor(c.recvCtr)
	c.recvCtr++
	plain, err := c.recv.Open(sealed[:0], nonce, sealed, nil)
	if err != nil {
		return nil, ErrSecret
	}
	return Decode(plain)
}

func (c *Conn) frame() ([]byte, error) {
	if _, err := io.ReadFull(c.in, c.hdr); err != nil {
		return nil, err
	}
	n := int(binary.BigEndian.Uint32(c.hdr))
	if n < tagLen || n > maxFrame {
		return nil, fmt.Errorf("wire: bad frame size %d", n)
	}
	if _, err := io.ReadFull(c.in, c.buf[:n]); err != nil {
		return nil, err
	}
	return c.buf[:n:n], nil
}

func (c *Conn) Waiting() bool {
	n := c.in.Buffered()
	if n < len(c.hdr) {
		return false
	}
	size, _ := c.in.Peek(len(c.hdr))
	return n-len(c.hdr) >= int(binary.BigEndian.Uint32(size))
}

func (c *Conn) SetReadDeadline(t time.Time) error { return c.net.SetReadDeadline(t) }

func (c *Conn) RemoteAddr() net.Addr { return c.net.RemoteAddr() }

func (c *Conn) Close() error { return c.net.Close() }
