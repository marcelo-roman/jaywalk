package gui

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/marcelo-roman/jaywalk/internal/config"
)

type properties struct {
	Machine string
	Tab     int
	Draft   config.Machine
}

const (
	jumpKey     = "jump"
	generalTab  = 0
	mouseTab    = 1
	keyboardTab = 2
)

var (
	speeds = []float64{0.5, 0.75, 1, 1.5, 2, 3}
	swaps  = []string{"", config.SwapCtrlWin, config.SwapAltWin, config.SwapCtrlAlt}
)

func nearest(speed float64) int {
	if speed == 0 {
		speed = 1
	}
	best := 0
	for i, s := range speeds {
		if math.Abs(s-speed) < math.Abs(speeds[best]-speed) {
			best = i
		}
	}
	return best
}

func chosenSpeed(option int) float64 {
	if speeds[option] == 1 {
		return 0
	}
	return speeds[option]
}

func (v *view) speedNames() []string {
	var out []string
	for _, s := range speeds {
		out = append(out, strings.Replace(strconv.FormatFloat(s, 'f', -1, 64), ".", v.words.Decimal, 1)+"×")
	}
	return out
}

func (v *view) edit(screen string) bool {
	if v.tile(screen) == nil || !v.state.Server || v.busy() {
		return false
	}
	machine := v.machineOf(screen)
	v.editing = &properties{Machine: machine, Draft: v.state.Machines[machine]}
	v.chosen = screen
	return true
}

func (v *view) keyboardOf(machine string) string {
	for _, m := range v.status.Machines {
		if m.Name == machine {
			return m.Keyboard
		}
	}
	return ""
}

func (v *view) propertiesSheet() *sheet {
	w, e := v.words, v.editing
	tone := orange
	if t := v.tile(e.Machine); t != nil {
		tone = v.toneOf(*t)
	}
	return &sheet{glyph: glyphScreen, title: w.Properties + ": " + e.Machine, tone: tone, draw: v.drawProperties,
		buttons: []push{{ID: idCloseProps, Name: w.Cancel, Label: w.Cancel}, {ID: idSaveProps, Name: w.Save, Label: w.Save, Primary: true}}}
}

func (v *view) drawProperties(c *canvas, b box) box {
	w, e := v.words, v.editing
	if e.Machine == v.state.Name {
		return v.drawLines(c, b, v.rename(c))
	}
	tabs := []string{w.General, w.Mouse, w.Keyboard}
	v.drawChoice(c, idTab, w.Properties, tabs, e.Tab, box{b.X, b.Y, v.choiceWidth(tabs), v.px(32)})
	b.Y += v.px(32) + v.px(10)
	end := v.drawTab(c, b, e.Tab)
	unseen, shown := c.unseen(), len(v.hots)
	for tab := range tabs {
		end.Y = max(end.Y, v.drawTab(unseen, b, tab).Y)
	}
	v.hots = v.hots[:shown]
	return end
}

func (v *view) rename(c *canvas) card {
	w, e := v.words, v.editing
	name := part(v.px(220), func(at box) { v.drawFilled(c, idNameField, w.NameOnDesk, e.Draft.Label, at) })
	return card{Title: w.NameOnDesk, Detail: fmt.Sprintf(w.NameOnDeskDetail, e.Machine), Width: name.width, Draw: name.draw}
}

func (v *view) drawTab(c *canvas, b box, tab int) box {
	w, e := v.words, v.editing
	switch tab {
	case mouseTab:
		return v.drawLines(c, b,
			v.choice(idPointer, "", w.PointerSpeed, "", v.speedNames(), nearest(e.Draft.Pointer), c),
			v.choice(idWheel, "", w.WheelSpeed, "", v.speedNames(), nearest(e.Draft.Wheel), c),
			v.toggle(idReverse, "", w.ReverseWheel, "", e.Draft.Reverse, c),
		)
	case keyboardTab:
		detail, physical := w.TypingDetail, 0
		if there := v.keyboardOf(e.Machine); there != "" {
			detail += " " + fmt.Sprintf(w.KeyboardThere, there)
		}
		if !e.Draft.SameCharacters() {
			physical = 1
		}
		pairs := []string{w.NoSwap, "Ctrl ↔ Cmd", "Alt ↔ Cmd", "Ctrl ↔ Alt"}
		keys := part(v.px(300), func(at box) { v.drawFilled(c, idRemapField, "capslock = escape", e.Draft.Remap, at) })
		return v.drawLines(c, b,
			v.choice(idTyping, "", w.Typing, detail, []string{w.SameCharacters, w.SameKeys}, physical, c),
			v.choice(idSwap, "", w.SwapKeys, w.SwapKeysDetail, pairs, max(slices.Index(swaps, strings.ToLower(e.Draft.Swap)), 0), c),
			card{Title: w.Remap, Detail: w.RemapDetail, Width: keys.width, Draw: keys.draw},
		)
	}
	cue := w.AddressOf
	if e.Draft.Last != "" {
		cue = e.Draft.Last
	}
	reach := part(v.px(220), func(at box) { v.drawFilled(c, idReachField, cue, e.Draft.Address, at) })
	return v.drawLines(c, b, v.rename(c),
		v.hotkey(jumpKey, "", w.JumpKey, w.JumpKeyDetail, e.Draft.Hotkey, c),
		card{Title: w.AddressOf, Detail: w.AddressOfDetail, Width: reach.width, Draw: reach.draw},
	)
}

func (v *view) drawLines(c *canvas, b box, rows ...card) box {
	small, gap, control := v.face(12, false), v.px(16), v.px(32)
	for i, k := range rows {
		inside := b.W - k.Width - gap
		below := k.Width > 0 && (inside < v.px(150) || k.Detail != "" && len(lines(v.letters, k.Detail, small, inside)) > 2)
		if below || k.Width == 0 {
			inside = b.W
		}
		var detail []string
		if k.Detail != "" {
			detail = lines(v.letters, k.Detail, small, inside)
		}
		text := v.px(20) + len(detail)*v.px(16)
		all := text
		if below {
			all += v.px(8) + control
		}
		h := max(v.px(44), all+v.px(14))
		y := b.Y + (h-all)/2
		c.write(v.letters, k.Title, v.face(14, false), box{b.X, y, inside, v.px(20)}, v.theme.Text, left)
		for n, s := range detail {
			c.write(v.letters, s, small, box{b.X, y + v.px(20) + n*v.px(16), inside, v.px(16)}, v.theme.Quiet, left)
		}
		if k.Draw != nil {
			at := box{b.right() - k.Width, b.Y + (h-control)/2, k.Width, control}
			if below {
				at = box{b.X, y + text + v.px(8), min(k.Width, b.W), control}
			}
			k.Draw(at)
		}
		b.Y += h
		if i < len(rows)-1 {
			c.fill(box{b.X, b.Y - 1, b.W, 1}, 0, v.theme.Divider)
		}
	}
	return b
}

func (v *view) leads() bool {
	p := v.status.Leading.Phase
	return p == LeadAsked || p == LeadWaiting || p == LeadMoving
}

func (v *view) leadSheet() *sheet {
	w, l := v.words, v.status.Leading
	name := v.labelOf(l.Machine)
	switch l.Phase {
	case LeadAsked:
		return &sheet{glyph: glyphKeyboard, title: fmt.Sprintf(w.WantsToLead, name), tone: blue,
			buttons: []push{{ID: idLeadNo, Name: w.Refuse, Label: w.Refuse}, {ID: idLeadYes, Name: w.Allow + ": " + name, Label: w.Allow, Primary: true}},
			draw:    func(c *canvas, b box) box { return v.paragraph(c, b, fmt.Sprintf(w.LeadDetail, name), v.theme.Text) }}
	case LeadWaiting:
		return &sheet{glyph: glyphKeyboard, title: fmt.Sprintf(w.AskingFor, name), tone: blue,
			buttons: []push{{ID: idLeadNo, Name: w.Close, Label: w.Close}},
			draw: func(c *canvas, b box) box {
				return v.waitingLine(c, v.picture(c, b, seeking), fmt.Sprintf(w.AllowThere, name))
			}}
	}
	return &sheet{glyph: glyphKeyboard, title: fmt.Sprintf(w.PassingTo, name), tone: blue,
		draw: func(c *canvas, b box) box { return v.waitingLine(c, v.picture(c, b, seeking), w.PassingDetail) }}
}

func (v *view) leadNote() (text string, bad bool) {
	w, l := v.words, v.status.Leading
	name := v.labelOf(l.Machine)
	switch l.Phase {
	case LeadDone:
		if l.Machine == v.state.Name {
			return w.NowLeadsHere, false
		}
		return fmt.Sprintf(w.NowLeads, name), false
	case LeadRefused:
		return fmt.Sprintf(w.LeadRefused, name), true
	case LeadFailed:
		return fmt.Sprintf(w.LeadFailed, name), true
	}
	return "", false
}

func (v *view) layoutName() string {
	for _, k := range v.facts.Keyboards {
		if strings.EqualFold(k.ID, v.state.Layout) && k.Name != "" {
			return k.Name
		}
	}
	if v.state.Layout != "" {
		return v.state.Layout
	}
	return v.words.Automatic
}
