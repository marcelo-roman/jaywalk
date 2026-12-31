package gui

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLook(t *testing.T) {
	dir := os.Getenv("JAYWALK_LOOK")
	if dir == "" {
		t.Skip("JAYWALK_LOOK is not set")
	}
	l := newLetters()
	defer l.close()
	save := func(name string, v *view, w, h float64) {
		v.letters = l
		c := newCanvas(v.px(w), v.px(h))
		v.draw(c, 1)
		img := image.NewNRGBA(image.Rect(0, 0, c.W, c.H))
		for i, p := range c.Pix {
			img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = uint8(p>>16), uint8(p>>8), uint8(p), 255
		}
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
	}
	for _, dark := range []bool{false, true} {
		tone, mode := lightTheme(defaultLightAccent), "light"
		if dark {
			tone, mode = darkTheme(defaultDarkAccent), "dark"
		}
		for name, v := range views("pt-BR", 1.5) {
			v.theme = tone
			save(mode+"-screens-"+name, v, 984, 660)
			if slices.Contains([]string{"server", "client", "lost", "counting", "store", "healthy", "sick", "scanning", "invited", "invited store", "files"}, name) {
				for p := connectionPage; p < allPages; p++ {
					v.page = p
					save(fmt.Sprintf("%s-page%d-%s", mode, p, name), v, 984, 660)
				}
			}
		}
		v := serverView("pt-BR", 1.5)
		v.theme = tone
		v.letters = l
		v.draw(newCanvas(v.px(984), v.px(660)), 1)
		x, y := middle(v.find(idScreen + "notebook").Box)
		v.take("notebook", x, y)
		v.pull(x-v.px(120), y-v.px(150))
		save(mode+"-drag", v, 984, 660)
		v = serverView("es", 1)
		v.theme, v.keyboard, v.focus = tone, true, idScreen+"media"
		v.status.Others = []string{"entrance (192.168.100.12:24801)"}
		save(mode+"-small", v, leastWidth-16, leastHeight-40)
		v.page = screensPage
		for i := range 6 {
			v.tour = &tour{at: i}
			save(fmt.Sprint(mode, "-small-tour", i), v, leastWidth-16, leastHeight-40)
		}
		v.tour, v.page = nil, settingsPage
		save(mode+"-small-settings", v, leastWidth-16, leastHeight-40)
	}
}
