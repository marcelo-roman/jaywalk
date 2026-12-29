package gui

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/marcelo-roman/jaywalk/internal/setup"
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
		v.draw(c)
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
		for p := range settingsPage + 1 {
			v := serverView("pt-BR", 1.5)
			v.theme, v.page = tone, p
			save(fmt.Sprintf("%s-%d", mode, p), v, 984, 660)
		}
		v := clientView("en", 1.5)
		v.theme = tone
		save(mode+"-empty", withScreens(v), 984, 660)
		v = serverView("pt-BR", 1.5)
		v.theme = tone
		v.draw(newCanvas(v.px(984), v.px(660)))
		x, y := middle(v.cell(3, 1))
		v.take("oficina", x, y)
		x, y = middle(v.cell(2, 0))
		v.pull(x+v.px(20), y+v.px(12))
		v.say(v.words.KeepTogether, true)
		save(mode+"-drag", v, 984, 660)
		v = serverView("pt-BR", 1)
		v.theme, v.keyboard, v.focus = tone, true, idScreen+"mesa"
		v.status.Others = "escritorio (192.168.100.12:24800)"
		save(mode+"-small", v, leastWidth-16, leastHeight-40)
	}
}

func withScreens(v *view, s ...setup.Screen) *view {
	v.state.Screens = s
	return v
}
