package clipboard

import (
	"context"
	"errors"
)

const (
	Text  = "text"
	Image = "image"
)

const Largest = 96 << 20

var ErrUnsupported = errors.New("the clipboard is not shared on this system yet")

type Format struct {
	Name string
	Data []byte
}

type Content struct {
	Formats []Format
	Files   []string
}

func (c Content) Empty() bool { return len(c.Formats) == 0 && len(c.Files) == 0 }

type Board interface {
	Watch(ctx context.Context, changed func())
	Read() (Content, error)
	Write(c Content) error
}

func New() (Board, error) { return open() }
