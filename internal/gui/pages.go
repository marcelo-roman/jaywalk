package gui

import (
	"fmt"
	"strings"
)

func hotkeyName(s string) string {
	parts := strings.Split(s, "+")
	for i, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "+")
}

type card struct {
	Glyph, Title, Detail string
	Width                int
	Draw                 func(b box)
}

func (v *view) drawCards(c *canvas, b box, cards []card) {
	for _, k := range cards {
		tile, side := v.px(38), v.px(16)
		inside := b.W - 2*side - tile - v.px(14)
		if k.Width > 0 {
			inside -= k.Width + side
		}
		small := v.face(12, false)
		detail := lines(v.letters, k.Detail, small, inside)
		text := v.px(20) + v.px(2) + len(detail)*v.px(16)
		row := box{b.X, b.Y, b.W, max(v.px(72), text+v.px(28))}
		v.drawCard(c, row, v.theme.CardStroke)
		v.drawTinted(c, box{row.X + side, row.Y + (row.H-tile)/2, tile, tile}, k.Glyph, 1)
		x, y := row.X+side+tile+v.px(14), row.Y+(row.H-text)/2
		c.write(v.letters, k.Title, v.face(14, false), box{x, y, inside, v.px(20)}, v.theme.Text, left)
		for i, s := range detail {
			c.write(v.letters, s, small, box{x, y + v.px(22) + i*v.px(16), inside, v.px(16)}, v.theme.Quiet, left)
		}
		if k.Draw != nil {
			k.Draw(box{row.right() - side - k.Width, row.Y + (row.H-v.px(32))/2, k.Width, v.px(32)})
		}
		b.Y += row.H + v.px(8)
	}
}

func (v *view) button(id, name, glyph, label string, c *canvas) (int, func(box)) {
	return v.buttonWidth(glyph, label), func(b box) { v.drawButton(c, id, name, glyph, label, b) }
}

func (v *view) pill(text string, c *canvas) (int, func(box)) {
	w := min(v.pillWidth(text), v.px(180))
	return w, func(b box) {
		h := v.px(22)
		v.drawPill(c, shorten(v.letters, text, v.face(12, false), b.W-v.px(12)), box{b.X, b.Y + (b.H-h)/2, b.W, h})
	}
}

func (v *view) drawConnection(c *canvas, b box) {
	b = v.drawHeader(c, b)
	w := v.words

	role := w.RoleClient
	if v.state.Server() {
		role = w.RoleServer
	}
	nameWidth, drawName := v.pill(v.state.Name, c)
	cards := []card{{Glyph: glyphMachine, Title: w.ThisMachine, Detail: role, Width: nameWidth, Draw: drawName}}

	if v.state.Server() {
		address := v.facts.Address
		if address == "" {
			address = w.NoAddress
		}
		pillWidth, drawAddress := v.pill(address, c)
		copyWidth, drawCopy := v.button(idCopyAddress, w.Copy+": "+w.Address, glyphCopy, w.Copy, c)
		k := card{Glyph: glyphConnection, Title: w.Address, Detail: w.AddressDetail, Width: pillWidth, Draw: drawAddress}
		if v.facts.Address != "" {
			k.Width = pillWidth + v.px(10) + copyWidth
			k.Draw = func(b box) {
				drawAddress(box{b.X, b.Y, pillWidth, b.H})
				drawCopy(box{b.right() - copyWidth, b.Y, copyWidth, b.H})
			}
		}
		cards = append(cards, k)
	} else {
		server := v.status.Server
		if server == "" {
			server = w.Searching
		}
		width, draw := v.pill(server, c)
		cards = append(cards, card{Glyph: glyphConnection, Title: w.Server, Detail: w.ServerFound, Width: width, Draw: draw})
	}

	if v.facts.HasSecret {
		width, draw := v.button(idCopySecret, w.Copy+": "+w.Secret, glyphCopy, w.Copy, c)
		cards = append(cards, card{Glyph: glyphKey, Title: w.Secret, Detail: w.SecretDetail, Width: width, Draw: draw})
	}
	v.drawCards(c, b, cards)
}

func (v *view) drawSettings(c *canvas, b box) {
	b = v.drawHeader(c, b)
	w := v.words

	wide, _ := v.letters.size(w.Off, v.face(14, false))
	other, _ := v.letters.size(w.On, v.face(14, false))
	cards := []card{{
		Glyph: glyphPower, Title: w.StartWithSystem, Detail: w.StartDetail, Width: max(wide, other) + v.px(66),
		Draw: func(b box) { v.drawSwitch(c, idAutostart, w.StartWithSystem, v.facts.Autostart, b) },
	}}
	if v.state.Server() && v.facts.Hotkey != "" {
		width, draw := v.pill(v.facts.Hotkey, c)
		cards = append(cards, card{Glyph: glyphKeyboard, Title: w.BringBack, Detail: w.BringBackDetail, Width: width, Draw: draw})
	}
	openWidth, drawOpen := v.button(idFolder, w.OpenIt+": "+w.Folder, "", w.OpenIt, c)
	siteWidth, drawSite := v.button(idSite, "GitHub", glyphGlobe, "GitHub", c)
	cards = append(cards,
		card{Glyph: glyphFolder, Title: w.Folder, Detail: w.FolderDetail, Width: openWidth, Draw: drawOpen},
		card{Glyph: glyphInfo, Title: fmt.Sprintf(w.About, v.facts.Version), Detail: w.AboutDetail, Width: siteWidth, Draw: drawSite},
	)
	v.drawCards(c, b, cards)
}
