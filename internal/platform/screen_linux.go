package platform

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"github.com/marcelo-roman/jaywalk/internal/geom"
)

const (
	drmGetResources = 0xC04064A0
	drmGetCrtc      = 0xC06864A1

	screenEvery = 2 * time.Second
)

type drmResources struct {
	Fbs, Crtcs, Connectors, Encoders                     uint64
	CountFbs, CountCrtcs, CountConnectors, CountEncoders uint32
	MinWidth, MaxWidth, MinHeight, MaxHeight             uint32
}

type drmCrtc struct {
	Connectors      uint64
	CountConnectors uint32
	ID, Fb          uint32
	X, Y            uint32
	Gamma           uint32
	Valid           uint32
	Clock           uint32
	Width           uint16
	_               [4]uint16
	Height          uint16
	_               [4]uint16
	Refresh         uint32
	Flags, Kind     uint32
	Name            [32]byte
}

type screenSize struct {
	mu    sync.Mutex
	last  geom.Rect
	asked time.Time
}

func (s *screenSize) now() geom.Rect {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.last.W > 0 && time.Since(s.asked) < screenEvery {
		return s.last
	}
	s.asked = time.Now()
	if r := sideBySide(readScreens()); r.W > 0 {
		s.last = r
	} else if s.last.W == 0 {
		s.last = DeclaredScreen
	}
	return s.last
}

func sideBySide(screens []geom.Rect) geom.Rect {
	var all geom.Rect
	for _, s := range screens {
		all.W += s.W
		all.H = max(all.H, s.H)
	}
	return all
}

func readScreens() []geom.Rect {
	cards, _ := filepath.Glob("/dev/dri/card*")
	var out []geom.Rect
	for _, card := range cards {
		f, err := os.OpenFile(card, os.O_RDWR, 0)
		if err != nil {
			continue
		}
		out = append(out, readCard(f)...)
		f.Close()
	}
	return out
}

func readCard(f *os.File) []geom.Rect {
	var res drmResources
	if ioctlAt(f, drmGetResources, unsafe.Pointer(&res)) != nil || res.CountCrtcs == 0 {
		return nil
	}
	ids := make([]uint32, res.CountCrtcs)
	var pin runtime.Pinner
	pin.Pin(&ids[0])
	defer pin.Unpin()
	res = drmResources{Crtcs: uint64(uintptr(unsafe.Pointer(&ids[0]))), CountCrtcs: uint32(len(ids))}
	if ioctlAt(f, drmGetResources, unsafe.Pointer(&res)) != nil {
		return nil
	}
	var out []geom.Rect
	for _, id := range ids[:min(int(res.CountCrtcs), len(ids))] {
		crtc := drmCrtc{ID: id}
		if ioctlAt(f, drmGetCrtc, unsafe.Pointer(&crtc)) == nil && crtc.Valid != 0 && crtc.Width > 0 {
			out = append(out, geom.Rect{W: int32(crtc.Width), H: int32(crtc.Height)})
		}
	}
	return out
}
