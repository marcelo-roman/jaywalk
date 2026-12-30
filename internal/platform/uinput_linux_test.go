package platform

import (
	"slices"
	"testing"
	"unsafe"

	"github.com/marcelo-roman/jaywalk/internal/geom"
)

func TestStructuresHaveTheSizeTheKernelExpects(t *testing.T) {
	for name, c := range map[string]struct {
		got     uintptr
		request uintptr
	}{
		"uinput_setup":      {unsafe.Sizeof(uinputSetup{}), uiDevSetup},
		"uinput_abs_setup":  {unsafe.Sizeof(uinputAbsSetup{}), uiAbsSetup},
		"drm_mode_card_res": {unsafe.Sizeof(drmResources{}), drmGetResources},
		"drm_mode_crtc":     {unsafe.Sizeof(drmCrtc{}), drmGetCrtc},
	} {
		if want := c.request >> 16 & 0x3FFF; c.got != want {
			t.Errorf("%s has %d bytes, the kernel wants %d", name, c.got, want)
		}
	}
}

func TestEveryPixelOfTheScreenIsReached(t *testing.T) {
	for _, size := range []int32{800, 1080, 1280, 1920, 2560, 3840, 7680} {
		for at := range size {
			v := onAxis(at, size)
			if v < 0 || v > absLimit {
				t.Fatalf("pixel %d of %d is out of the axis: %d", at, size, v)
			}
			if back := int32(int64(v) * int64(size) / (absLimit + 1)); back != at {
				t.Fatalf("pixel %d of %d came back as %d", at, size, back)
			}
		}
	}
}

func TestTheWheelKeepsTheFineSteps(t *testing.T) {
	var w wheelSteps
	var whole []int32
	for range 4 {
		for _, e := range w.events(0, 60) {
			if e.Code == relWheel {
				whole = append(whole, e.Value)
			}
		}
	}
	if !slices.Equal(whole, []int32{1, 1}) {
		t.Errorf("four halves should be two whole steps, got %v", whole)
	}
	got := w.events(-240, 0)
	if len(got) != 2 || got[0].Code != relHWheelHiRes || got[0].Value != -240 || got[1].Code != relHWheel || got[1].Value != -2 {
		t.Errorf("got %+v", got)
	}
}

func TestMonitorsAreTakenAsSideBySide(t *testing.T) {
	got := sideBySide([]geom.Rect{{W: 1920, H: 1080}, {W: 2560, H: 1440}})
	if got != (geom.Rect{W: 4480, H: 1440}) {
		t.Errorf("got %v", got)
	}
}
