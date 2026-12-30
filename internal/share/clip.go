package share

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"io"

	"github.com/marcelo-roman/jaywalk/internal/clipboard"
)

func squeeze(formats []clipboard.Format) ([]byte, error) {
	var out bytes.Buffer
	w, err := flate.NewWriter(&out, flate.BestSpeed)
	if err != nil {
		return nil, err
	}
	for _, f := range formats {
		head := append([]byte{byte(len(f.Name))}, f.Name...)
		if _, err := w.Write(binary.BigEndian.AppendUint32(head, uint32(len(f.Data)))); err != nil {
			return nil, err
		}
		if _, err := w.Write(f.Data); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

var errClip = errors.New("the clipboard that arrived makes no sense")

func expand(body []byte) ([]clipboard.Format, error) {
	r := io.LimitReader(flate.NewReader(bytes.NewReader(body)), clipboard.Largest+4096)
	var out []clipboard.Format
	for {
		var size [1]byte
		if _, err := io.ReadFull(r, size[:]); err == io.EOF {
			return out, nil
		} else if err != nil {
			return nil, errClip
		}
		head := make([]byte, int(size[0])+4)
		if _, err := io.ReadFull(r, head); err != nil {
			return nil, errClip
		}
		want := binary.BigEndian.Uint32(head[size[0]:])
		if want > clipboard.Largest {
			return nil, errClip
		}
		data, err := io.ReadAll(io.LimitReader(r, int64(want)))
		if err != nil || len(data) != int(want) {
			return nil, errClip
		}
		out = append(out, clipboard.Format{Name: string(head[:size[0]]), Data: data})
	}
}
