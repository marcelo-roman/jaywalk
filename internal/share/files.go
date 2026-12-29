package share

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

type item struct {
	Path string    `json:"path"`
	Size int64     `json:"size,omitempty"`
	Dir  bool      `json:"dir,omitempty"`
	Time time.Time `json:"time"`

	source string
}

const (
	mostItems       = 100_000
	largestManifest = 32 << 20
	spare           = 256 << 20
)

type bounds struct {
	size    int64
	most    int64
	checked bool
}

var ErrTooBig = errors.New("too big for the clipboard")

func gather(paths []string, limit int64) ([]item, int64, error) {
	var items []item
	total := int64(0)
	taken := map[string]bool{}
	for _, root := range paths {
		top := filepath.Base(filepath.Clean(root))
		if top == "." || top == string(filepath.Separator) || strings.HasSuffix(top, ":") || taken[strings.ToLower(top)] {
			return nil, 0, fmt.Errorf("%s cannot be sent", root)
		}
		taken[strings.ToLower(top)] = true
		err := filepath.WalkDir(root, func(at string, e fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			info, err := e.Info()
			if err != nil {
				return err
			}
			if !info.IsDir() && !info.Mode().IsRegular() {
				if at == root {
					return fmt.Errorf("%s is not a file", root)
				}
				return nil
			}
			rel, err := filepath.Rel(root, at)
			if err != nil {
				return err
			}
			it := item{Path: path.Join(top, filepath.ToSlash(rel)), Dir: info.IsDir(), Time: info.ModTime(), source: at}
			if !it.Dir {
				it.Size = info.Size()
				total += it.Size
			}
			if limit > 0 && total > limit {
				return ErrTooBig
			}
			if items = append(items, it); len(items) > mostItems {
				return fmt.Errorf("more than %d files", mostItems)
			}
			return nil
		})
		if err != nil {
			return nil, 0, err
		}
	}
	return items, total, nil
}

type packer struct {
	head  *bytes.Reader
	items []item
	file  *os.File
	left  int64
}

func pack(items []item) (*packer, error) {
	manifest, err := json.Marshal(items)
	if err != nil {
		return nil, err
	}
	head := binary.BigEndian.AppendUint32(nil, uint32(len(manifest)))
	return &packer{head: bytes.NewReader(append(head, manifest...)), items: items}, nil
}

func (p *packer) Read(b []byte) (int, error) {
	if p.head.Len() > 0 {
		return p.head.Read(b)
	}
	for p.file == nil {
		if len(p.items) == 0 {
			return 0, io.EOF
		}
		next := p.items[0]
		p.items = p.items[1:]
		if next.Dir || next.Size == 0 {
			continue
		}
		f, err := os.Open(next.source)
		if err != nil {
			return 0, err
		}
		p.file, p.left = f, next.Size
	}
	n, err := p.file.Read(b[:min(int64(len(b)), p.left)])
	p.left -= int64(n)
	if p.left == 0 {
		p.file.Close()
		p.file = nil
		return n, nil
	}
	if err == io.EOF {
		err = fmt.Errorf("%s changed while it was sent", p.file.Name())
	}
	return n, err
}

func (p *packer) Close() {
	if p.file != nil {
		p.file.Close()
	}
}

type unpacker struct {
	folder  string
	staging string
	root    *os.Root

	head  []byte
	items []item
	ready bool

	file   *os.File
	left   int64
	bounds bounds
	moved  func(int64)
	done   func(paths []string, failure error)
}

func unpack(folder string, within bounds, moved func(int64), done func([]string, error)) (*unpacker, error) {
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return nil, err
	}
	staging := filepath.Join(folder, ".jaywalk-"+rand.Text()[:12])
	if err := os.Mkdir(staging, 0o700); err != nil {
		return nil, err
	}
	hide(staging)
	root, err := os.OpenRoot(staging)
	if err != nil {
		os.Remove(staging)
		return nil, err
	}
	return &unpacker{folder: folder, staging: staging, root: root, bounds: within, moved: moved, done: done}, nil
}

var errManifest = errors.New("the list of files makes no sense")

func (u *unpacker) Write(b []byte) (int, error) {
	size := len(b)
	if u.moved != nil {
		u.moved(int64(size))
	}
	if !u.ready {
		u.head = append(u.head, b...)
		if len(u.head) < 4 {
			return size, nil
		}
		want := int(binary.BigEndian.Uint32(u.head))
		if want > largestManifest {
			return 0, errManifest
		}
		if len(u.head) < 4+want {
			return size, nil
		}
		if err := json.Unmarshal(u.head[4:4+want], &u.items); err != nil {
			return 0, errManifest
		}
		if err := u.fits(); err != nil {
			return 0, err
		}
		b, u.head, u.ready = u.head[4+want:], nil, true
		if err := u.next(); err != nil {
			return 0, err
		}
	}
	for len(b) > 0 {
		if u.file == nil {
			return 0, errManifest
		}
		n, err := u.file.Write(b[:min(int64(len(b)), u.left)])
		if err != nil {
			return 0, err
		}
		b, u.left = b[n:], u.left-int64(n)
		if u.left == 0 {
			if err := u.next(); err != nil {
				return 0, err
			}
		}
	}
	return size, nil
}

func (u *unpacker) fits() error {
	if len(u.items) > mostItems {
		return fmt.Errorf("%w: more than %d files", errManifest, mostItems)
	}
	total := int64(0)
	for _, it := range u.items {
		if !safe(it.Path) || it.Size < 0 || it.Dir && it.Size != 0 {
			return fmt.Errorf("%w: %q", errManifest, it.Path)
		}
		if total += it.Size; total < 0 {
			return errManifest
		}
	}
	switch free, known := room(u.staging); {
	case u.bounds.checked && total != u.bounds.size:
		return fmt.Errorf("%w: %d bytes were announced and %d are listed", errManifest, u.bounds.size, total)
	case u.bounds.most > 0 && total > u.bounds.most:
		return ErrTooBig
	case known && total > free-spare:
		return ErrNoRoom
	}
	return nil
}

func safe(name string) bool {
	return name != "" && name == path.Clean(name) && !strings.ContainsAny(name, "\\:*?\"<>|\x00") && filepath.IsLocal(filepath.FromSlash(name))
}

func (u *unpacker) closeFile() error {
	if u.file == nil {
		return nil
	}
	err := u.file.Close()
	u.file = nil
	it := u.items[0]
	u.items = u.items[1:]
	return errors.Join(err, u.root.Chtimes(filepath.FromSlash(it.Path), it.Time, it.Time))
}

func (u *unpacker) next() error {
	if err := u.closeFile(); err != nil {
		return err
	}
	for len(u.items) > 0 {
		it := u.items[0]
		name := filepath.FromSlash(it.Path)
		if it.Dir {
			if err := u.root.MkdirAll(name, 0o700); err != nil {
				return err
			}
			u.items = u.items[1:]
			continue
		}
		if parent := filepath.Dir(name); parent != "." {
			if err := u.root.MkdirAll(parent, 0o700); err != nil {
				return err
			}
		}
		f, err := u.root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return err
		}
		u.file, u.left = f, it.Size
		if it.Size > 0 {
			return nil
		}
		if err := u.closeFile(); err != nil {
			return err
		}
	}
	return nil
}

func (u *unpacker) Close(failure error) error {
	if failure == nil && (!u.ready || len(u.items) > 0) {
		failure = errors.New("the files ended too early")
	}
	if u.file != nil {
		u.file.Close()
	}
	u.root.Close()
	var out []string
	if failure == nil {
		out, failure = u.deliver()
	}
	os.RemoveAll(u.staging)
	if u.done != nil {
		u.done(out, failure)
	}
	return failure
}

func (u *unpacker) deliver() ([]string, error) {
	entries, err := os.ReadDir(u.staging)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		to := unused(u.folder, e.Name(), e.IsDir())
		if err := os.Rename(filepath.Join(u.staging, e.Name()), to); err != nil {
			return out, err
		}
		out = append(out, to)
	}
	return out, nil
}

func unused(folder, name string, dir bool) string {
	stem, ext := name, ""
	if !dir {
		ext = filepath.Ext(name)
		if stem = strings.TrimSuffix(name, ext); stem == "" {
			stem, ext = name, ""
		}
	}
	at := filepath.Join(folder, name)
	for n := 2; ; n++ {
		if _, err := os.Lstat(at); errors.Is(err, fs.ErrNotExist) {
			return at
		}
		at = filepath.Join(folder, fmt.Sprintf("%s (%d)%s", stem, n, ext))
	}
}
