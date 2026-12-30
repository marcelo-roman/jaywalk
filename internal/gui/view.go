package gui

import (
	"fmt"
	"math"
	"strings"

	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"github.com/marcelo-roman/jaywalk/internal/setup"
	"github.com/marcelo-roman/jaywalk/internal/stats"
)

type page uint8

const (
	screensPage page = iota
	connectionPage
	settingsPage
	aboutPage
)

var pageNames = [...]stats.Page{stats.Screens, stats.Connection, stats.Settings, stats.About}

type kind uint8

const (
	pushButton kind = iota
	screenTile
	textField
)

type hot struct {
	ID     string
	Name   string
	Kind   kind
	Box    box
	Shown  box
	Rolls  bool
	Secret bool
	Text   string
}

const (
	idPages        = "page:"
	idScreen       = "screen:"
	idUse          = "use:"
	idCancelSend   = "cancel:"
	idRecord       = "record:"
	idChoose       = "choose:"
	idPause        = "pause"
	idRemove       = "remove"
	idSend         = "send"
	idVisit        = "visit"
	idCopySecret   = "copy secret"
	idCopyAddress  = "copy address"
	idServerRole   = "server role"
	idClientRole   = "client role"
	idAdvertise    = "advertise"
	idAutoFind     = "auto find"
	idAddressField = "address field"
	idConnect      = "connect"
	idSecretField  = "secret field"
	idSaveSecret   = "save secret"
	idAutostart    = "autostart"
	idLanguage     = "language"
	idClipboard    = "clipboard"
	idTakeFiles    = "take files"
	idPickFolder   = "pick folder"
	idOpenFiles    = "open files"
	idDelay        = "delay"
	idCorners      = "corners"
	idCharacters   = "characters"
	idFolder       = "folder"
	idUpdates      = "updates"
	idStatistics   = "statistics"
	idShareUse     = "share use"
	idShareNothing = "share nothing"
	idPrivacy      = "privacy"
	idCheck        = "check"
	idInstall      = "install"
	idSeeVersion   = "see version"
	idSite         = "site"
	idReport       = "report"
	idLicense      = "license"
	idThumb        = "thumb"
	idDoubleTap    = "double tap"
	idWithCtrl     = "with ctrl"
	idLockTogether = "lock together"
	idLayout       = "layout"
	idSwitch       = "switch"
	idNameField    = "name field"
	idReachField   = "reach field"
	idRemapField   = "remap field"
	idSaveProps    = "save properties"
	idCloseProps   = "close properties"
	idReverse      = "reverse wheel"
	idTab          = "tab"
	idPointer      = "pointer speed"
	idWheel        = "wheel speed"
	idTyping       = "typing"
	idSwap         = "swap"
	idJump         = "jump"
	idLeadYes      = "lead yes"
	idLeadNo       = "lead no"
)

type facts struct {
	Autostart bool
	Packaged  bool
	Address   string
	Host      string
	Version   string
	Downloads string
	Keyboards []keyboard
}

type keyboard struct{ ID, Name string }

type view struct {
	words   *i18n.Words
	theme   theme
	letters letters
	scale   float64

	state  setup.State
	status Status
	facts  facts

	page      page
	hover     string
	pressed   string
	focus     string
	keyboard  bool
	recording string

	desk   desk
	chosen string
	drag   *drag
	held   bool
	over   string

	adding   bool
	removing string
	editing  *properties
	listAt   int
	tall     int

	body   box
	scroll [aboutPage + 1]int
	reach  [aboutPage + 1]int
	shift  int

	note     string
	noteBad  bool
	lastNote string

	motion motion
	hots   []hot
	limit  box

	behind    *canvas
	behindFor behind
	table     *canvas
	tableFor  table
}

type table struct {
	behind behind
	at     box
}

type behind struct {
	w, h, pane int
	page       page
	theme      theme
	scale      float64
}

func (v *view) px(dip float64) int { return int(math.Round(dip * v.scale)) }

func (v *view) face(size float64, bold bool) face {
	return face{Family: textFamily, Size: size * v.scale, Bold: bold}
}

func (v *view) title() face { return face{Family: displayFamily, Size: 28 * v.scale, Bold: true} }

func (v *view) icon(size float64) face { return face{Family: iconFamily, Size: size * v.scale} }

func (v *view) add(id, name string, k kind, b box) hot {
	h := hot{ID: id, Name: name, Kind: k, Box: b, Shown: b.meet(v.limit), Rolls: v.limit.Y > 0}
	v.hots = append(v.hots, h)
	return h
}

const (
	paneWidth    = 236
	compactPane  = 48
	compactBelow = 840
	margin       = 32
)

func (v *view) draw(c *canvas, now float64) {
	v.motion.begin(now)
	defer v.motion.end()
	v.hots = v.hots[:0]
	v.limit, v.tall = box{0, 0, c.W, c.H}, c.H
	pane := v.px(paneWidth)
	compact := c.W < v.px(compactBelow)
	if compact {
		pane = v.px(compactPane)
	}
	side := v.px(6)
	at := box{pane + 2*side, 0, c.W - pane - 2*side + v.px(16), c.H + v.px(16)}
	v.drawBehind(c, at)
	v.drawPane(c, box{side, v.px(4), pane, c.H - v.px(14)}, compact)

	inside := box{at.X + v.px(margin), v.px(20), c.W - at.X - 2*v.px(margin), c.H - v.px(20)}
	v.body = v.drawHeader(c, inside)
	enter := 1 - v.motion.appear("page "+fmt.Sprint(v.page), quick*0.7)
	if v.page == screensPage {
		b := v.body
		b.H -= v.px(20)
		v.drawScreens(c, b)
	} else {
		v.drawScrolled(c, enter)
	}
	if enter > 0 {
		c.veil(box{at.X, v.body.Y - v.px(4), c.W - at.X, c.H}, v.behind, 1-enter)
	}
	v.drawSheet(c)
	v.drawNote(c, box{at.X, 0, c.W - at.X, c.H})
}

func (v *view) bodyTop() int { return v.body.Y - v.shift }

func (v *view) drawScrolled(c *canvas, enter float64) {
	p := v.page
	v.scroll[p] = min(max(v.scroll[p], 0), max(v.reach[p]-v.body.H, 0))
	v.shift = int(math.Round(v.motion.slide(fmt.Sprint("scroll ", p), float64(v.scroll[p]), quick)))
	frame := box{v.body.X - v.px(6), v.body.Y - v.px(4), v.body.W + v.px(12), v.body.H + v.px(4)}
	undo := c.within(frame)
	v.limit = frame
	b := box{v.body.X, v.body.Y - v.shift + int(enter*float64(v.px(14))), v.body.W, v.body.H}
	top := b.Y
	switch p {
	case connectionPage:
		b = v.drawConnection(c, b)
	case settingsPage:
		b = v.drawSettings(c, b)
	case aboutPage:
		b = v.drawAbout(c, b)
	}
	v.reach[p] = b.Y - top + v.px(18)
	undo()
	v.limit = box{0, 0, c.W, c.H}
	v.drawThumb(c)
}

func (v *view) thumb() (track, thumb box) {
	reach := v.reach[v.page]
	if v.page == screensPage || reach <= v.body.H {
		return
	}
	track = box{v.body.right() + v.px(12), v.body.Y, v.px(12), v.body.H - v.px(12)}
	h := max(track.H*v.body.H/reach, v.px(28))
	thumb = box{track.X, track.Y + (track.H-h)*v.shift/max(reach-v.body.H, 1), track.W, h}
	return track, thumb
}

func (v *view) drawThumb(c *canvas) {
	track, thumb := v.thumb()
	if track.empty() {
		return
	}
	wide := float64(v.px(3)) + float64(v.px(3))*v.motion.fade("thumb", v.hover == idThumb || v.pressed == idThumb, quick)
	bar := box{thumb.right() - v.px(3) - int(wide), thumb.Y, int(wide), thumb.H}
	c.fill(bar, wide/2, v.theme.SwitchStroke.faded(0.6))
}

func (v *view) scrollBy(px int) bool {
	if v.busy() {
		v.listAt += min(max(px, -1), 1)
		return true
	}
	before := v.scroll[v.page]
	v.scroll[v.page] = min(max(before+px, 0), max(v.reach[v.page]-v.body.H, 0))
	return v.scroll[v.page] != before
}

func (v *view) reveal(id string) {
	for _, h := range v.hots {
		if h.ID != id || !h.Rolls {
			continue
		}
		if low := h.Box.bottom() + v.px(24) - v.body.bottom(); low > 0 {
			v.scrollBy(low)
		} else if high := v.body.Y + v.px(24) - h.Box.Y; high > 0 {
			v.scrollBy(-high)
		}
	}
}

func (v *view) drawBehind(c *canvas, at box) {
	want := behind{c.W, c.H, at.X, v.page, v.theme, v.scale}
	if v.behind == nil || v.behindFor != want {
		b := newCanvas(c.W, c.H)
		b.clear(v.theme.Window)
		radius := float64(v.px(8))
		b.fill(at, radius, v.theme.Page)
		b.glow(at, radius, v.px(260), toneOf(v.pageGlyph(v.page)), 0.14)
		b.outline(at, radius, max(1, v.px(1)), v.theme.CardStroke)
		v.behind, v.behindFor = b, want
	}
	copy(c.Pix, v.behind.Pix)
}

func (v *view) pageGlyph(p page) string {
	return [...]string{glyphScreen, glyphConnection, glyphSettings, glyphInfo}[p]
}

func (v *view) pageName(p page) string {
	return [...]string{v.words.Screens, v.words.Connection, v.words.Settings, v.words.About}[p]
}

func (v *view) drawPane(c *canvas, pane box, compact bool) {
	height, gap := v.px(36), v.px(2)
	line := box{pane.X, pane.bottom() - v.px(20), pane.W, v.px(20)}
	tops := [...]int{pane.Y, pane.Y + height + gap, line.Y - v.px(10) - 2*height - gap, line.Y - v.px(10) - height}
	radius := float64(v.px(4))

	y := int(v.motion.slide("pane", float64(tops[v.page]), quick*0.8))
	c.fill(box{pane.X, y, pane.W, height}, radius, v.theme.Hover)
	c.fill(box{pane.X, y + (height-v.px(16))/2, v.px(3), v.px(16)}, 1.5*v.scale, v.theme.Accent)
	for i, top := range tops {
		p := page(i)
		id := fmt.Sprint(idPages, i)
		h := v.add(id, v.pageName(p), pushButton, box{pane.X, top, pane.W, height})
		c.fill(h.Box, radius, v.theme.Hover.faded(v.motion.fade("over "+id, v.hover == id && v.page != p, quick)))
		glyph := v.pageGlyph(p)
		c.write(v.letters, glyph, v.icon(18), box{pane.X + v.px(9), top, v.px(26), height}, toneOf(glyph), center)
		if !compact {
			c.write(v.letters, v.pageName(p), v.face(14, false), box{pane.X + v.px(46), top, pane.W - v.px(54), height}, v.theme.Text, left)
		}
		v.drawFocus(c, h, radius)
	}

	text, on := v.statusText()
	dot := mix(inactiveDot, activeDot, v.motion.fade("linked", on, calm))
	if v.status.Paused {
		dot = warningMark
	}
	size := v.px(8)
	c.fill(box{line.X + v.px(18), line.Y + (line.H-size)/2, size, size}, float64(size)/2, dot)
	if !compact {
		c.write(v.letters, text, v.face(12, false), box{line.X + v.px(46), line.Y, line.W - v.px(50), line.H}, v.theme.Quiet, left)
	}
}

func (v *view) statusText() (string, bool) {
	s := v.status
	switch {
	case s.Link == NotRunning:
		return v.words.NotRunning, false
	case s.Paused:
		return v.words.Paused, false
	case s.Link == Starting:
		return v.words.Starting, false
	case s.Unpaired:
		return v.words.ToBeAdded, false
	case v.state.Server:
		return v.machines(), len(s.Machines) > 0
	case s.Link == Linked:
		return v.linkedTo(), true
	}
	return v.words.Searching, false
}

func (v *view) asks() bool { return v.status.CanCount && v.state.Counts == nil }

func (v *view) counts() bool { return v.status.CanCount && v.state.Counts != nil && *v.state.Counts }

func (v *view) machines() string {
	switch n := len(v.status.Machines); n {
	case 0:
		return v.words.Waiting
	case 1:
		return v.words.OneMachine
	default:
		return fmt.Sprintf(v.words.ManyMachines, n)
	}
}

func (v *view) linkedTo() string {
	if v.status.Server == "" {
		return v.words.LinkedToSome
	}
	return fmt.Sprintf(v.words.LinkedTo, v.status.Server)
}

func (v *view) drawHeader(c *canvas, b box) box {
	size := v.px(46)
	glyph := v.pageGlyph(v.page)
	v.drawVivid(c, box{b.X, b.Y, size, size}, glyph)
	name := box{b.X + size + v.px(14), b.Y, b.W - size - v.px(14), size}
	if v.status.Link != NotRunning {
		p := push{ID: idPause, Name: v.words.Pause, Glyph: glyphPause, Label: v.words.Pause}
		if v.status.Paused {
			p.Name, p.Glyph, p.Label, p.Primary = v.words.Resume, glyphResume, v.words.Resume, true
		}
		width := v.buttonWidth(p.Glyph, p.Label)
		v.drawButton(c, p, box{b.right() - width, b.Y + (size-v.px(32))/2, width, v.px(32)})
		name.W -= width + v.px(8)
	}
	if v.state.Server && v.page == screensPage && v.status.Link == Linked {
		p := v.addButton()
		width := v.buttonWidth(p.Glyph, p.Label)
		v.drawButton(c, p, box{name.right() - width, b.Y + (size-v.px(32))/2, width, v.px(32)})
		name.W -= width + v.px(8)
	}
	c.write(v.letters, v.pageName(v.page), v.title(), name, v.theme.Text, left)
	used := size + v.px(18)
	return box{b.X, b.Y + used, b.W, b.H - used}
}

func (v *view) addButton() push {
	return push{ID: idAdd, Name: v.words.AddMachine, Glyph: glyphAdd, Label: v.words.AddMachine, Primary: len(v.state.Desk.Names()) <= 1}
}

func (v *view) drawVivid(c *canvas, b box, glyph string) {
	from := toneOf(glyph)
	c.gradient(b, 0.24*float64(b.W), from, from.darker(0.72), 1)
	c.write(v.letters, glyph, face{Family: iconFamily, Size: float64(b.W) / 2}, b, 0xFFFFFFFF, center)
}

func (v *view) drawTinted(c *canvas, b box, glyph string, share float64) {
	v.drawBadge(c, b, glyph, toneOf(glyph).faded(share))
}

func (v *view) drawBadge(c *canvas, b box, glyph string, tone colour) {
	c.fill(b, 0.24*float64(b.W), tone.faded(0.14))
	c.write(v.letters, glyph, face{Family: iconFamily, Size: float64(b.W) / 2}, b, tone, center)
}

func (v *view) drawCard(c *canvas, b box, stroke colour) {
	radius := float64(v.px(8))
	c.fill(b, radius, v.theme.Card)
	c.outline(b, radius, max(1, v.px(1)), stroke)
}

func (v *view) drawWarning(c *canvas, b box, message string) box {
	text := v.face(14, false)
	parts := lines(v.letters, message, text, b.W-v.px(64))
	card := box{b.X, b.Y, b.W, len(parts)*v.px(20) + v.px(24)}
	v.drawCard(c, card, warningMark)
	c.write(v.letters, glyphWarning, v.icon(16), box{card.X + v.px(14), card.Y, v.px(20), card.H}, warningMark, center)
	for i, s := range parts {
		c.write(v.letters, s, text, box{card.X + v.px(46), card.Y + v.px(12) + i*v.px(20), b.W - v.px(64), v.px(20)}, v.theme.Text, left)
	}
	used := card.H + v.px(12)
	return box{b.X, b.Y + used, b.W, b.H - used}
}

func (v *view) drawFocus(c *canvas, h hot, radius float64) {
	if v.keyboard && v.focus == h.ID {
		c.outline(h.Box, radius, v.px(2), v.theme.Text)
	}
}

type push struct {
	ID, Name, Glyph, Label string
	Primary                bool
	Tone                   colour
}

func (v *view) buttonWidth(glyph, label string) int {
	w, _ := v.letters.size(label, v.face(14, false))
	w += v.px(24)
	if glyph != "" {
		w += v.px(22)
	}
	return w
}

func (v *view) drawButton(c *canvas, p push, b box) {
	h := v.add(p.ID, p.Name, pushButton, b)
	radius := float64(v.px(4))
	over := v.motion.fade("over "+p.ID, v.hover == p.ID, quick)
	down := v.motion.fade("down "+p.ID, v.pressed == p.ID && v.hover == p.ID, quick)
	main := v.motion.fade("main "+p.ID, p.Primary, calm)
	text, tone := mix(v.theme.Text, v.theme.OnAccent, main), v.theme.Accent
	if p.Tone != 0 {
		text, tone = 0xFFFFFFFF, p.Tone
	}

	c.fill(b, radius, v.theme.Button.faded(1-main))
	c.fill(b, radius, v.theme.Hover.faded(over*(1-main)))
	c.fill(b, radius, tone.faded(main*(1-0.1*over-0.12*down)))
	thin := max(1, v.px(1))
	c.outline(b, radius, thin, v.theme.ButtonStroke)
	c.fill(box{b.X + v.px(3), b.bottom() - thin, b.W - 2*v.px(3), thin}, 0, v.theme.ButtonLip.faded(1-down))
	spare := max(b.W-v.buttonWidth(p.Glyph, p.Label), 0) / 2
	inside := box{b.X + v.px(12) + spare, b.Y, b.W - 2*v.px(12) - spare, b.H}
	text = text.faded(1 - 0.25*down)
	if p.Glyph != "" {
		c.write(v.letters, p.Glyph, v.icon(14), box{inside.X, inside.Y, v.px(16), inside.H}, text, left)
		inside.X += v.px(22)
		inside.W -= v.px(22)
	}
	c.write(v.letters, p.Label, v.face(14, false), inside, text, left)
	v.drawFocus(c, h, radius)
}

func (v *view) drawSwitch(c *canvas, id, name string, on bool, b box) {
	word := v.words.Off
	if on {
		word = v.words.On
	}
	h := v.add(id, name+": "+word, pushButton, b)
	track := box{b.right() - v.px(40) - v.px(4), b.Y + (b.H-v.px(20))/2, v.px(40), v.px(20)}
	c.write(v.letters, word, v.face(14, false), box{b.X + v.px(4), b.Y, track.X - b.X - v.px(14), b.H}, v.theme.Text, right)

	share := v.motion.fade("switch "+id, on, calm*1.3)
	size, round := v.px(12+2*v.motion.fade("over "+id, v.hover == id, quick)), float64(track.H)/2
	c.fill(track, round, v.theme.Hover.faded(1-share))
	c.outline(track, round, max(1, v.px(1)), v.theme.SwitchStroke.faded(1-share))
	c.fill(track, round, v.theme.Accent.faded(share))
	edge := (track.H - size) / 2
	x := float64(track.X+edge) + share*float64(track.W-2*edge-size)
	c.fill(box{int(math.Round(x)), track.Y + edge, size, size}, float64(size)/2, mix(v.theme.Quiet, v.theme.OnAccent, share))
	v.drawFocus(c, h, float64(v.px(4)))
}

func (v *view) optionWidth(text string) int {
	w, _ := v.letters.size(text, v.face(13, false))
	return w + v.px(22)
}

func (v *view) choiceWidth(options []string) int {
	all := v.px(6)
	for _, o := range options {
		all += v.optionWidth(o)
	}
	return all
}

func (v *view) drawChoice(c *canvas, id, name string, options []string, chosen int, b box) {
	radius := float64(v.px(6))
	c.fill(b, radius, v.theme.Hover)
	c.outline(b, radius, max(1, v.px(1)), v.theme.CardStroke)
	edge := v.px(3)
	x := b.X + edge
	var spots []box
	for _, o := range options {
		width := v.optionWidth(o)
		spots = append(spots, box{x, b.Y + edge, width, b.H - 2*edge})
		x += width
	}
	if chosen >= 0 && chosen < len(spots) {
		at := spots[chosen]
		at.X = b.X + int(v.motion.slide("choice "+id, float64(at.X-b.X), calm*1.2))
		at.W = int(v.motion.slide("choice width "+id, float64(at.W), calm*1.2))
		c.fill(at, float64(v.px(4)), v.theme.Accent)
	}
	for i, o := range options {
		hotID := fmt.Sprint(idChoose, id, ":", i)
		title := name + ": " + o
		if i == chosen {
			title += ", " + v.words.On
		}
		h := v.add(hotID, title, pushButton, spots[i])
		on := v.motion.fade("chosen "+hotID, i == chosen, calm*1.2)
		c.fill(spots[i], float64(v.px(4)), v.theme.Hover.faded(v.motion.fade("over "+hotID, v.hover == hotID && i != chosen, quick)))
		c.write(v.letters, o, v.face(13, false), spots[i], mix(v.theme.Text, v.theme.OnAccent, on), center)
		v.drawFocus(c, h, float64(v.px(4)))
	}
}

func (v *view) drawFilled(c *canvas, id, name, text string, b box) {
	v.drawField(c, id, name, false, b)
	v.hots[len(v.hots)-1].Text = text
}

func (v *view) drawField(c *canvas, id, name string, secret bool, b box) {
	radius := float64(v.px(4))
	on := v.motion.fade("field "+id, v.focus == id, quick)
	c.fill(b, radius, v.theme.Field)
	c.outline(b, radius, max(1, v.px(1)), v.theme.ButtonLip)
	thick := max(1, v.px(1)) + int(math.Round(on*float64(v.px(1))))
	c.fill(box{b.X + v.px(2), b.bottom() - thick, b.W - 2*v.px(2), thick}, 0, mix(v.theme.SwitchStroke, v.theme.Accent, on))
	line := v.px(20)
	h := v.add(id, name, textField, box{b.X + v.px(9), b.Y + (b.H-line)/2, b.W - 2*v.px(9), line})
	v.hots[len(v.hots)-1].Secret = secret
	if h.Shown != h.Box {
		v.hots[len(v.hots)-1].Shown = box{}
	}
}

func (v *view) pillWidth(text string) int {
	w, _ := v.letters.size(text, v.face(12, false))
	return w + v.px(18)
}

func (v *view) drawPill(c *canvas, text string, b box) {
	c.fill(b, float64(v.px(4)), v.theme.Hover)
	c.write(v.letters, text, v.face(12, false), b.inset(v.px(2)), v.theme.Quiet, center)
}

func (v *view) drawNote(c *canvas, b box) {
	if v.note != "" {
		v.lastNote = v.note
	}
	share := v.motion.glide("note", 0, map[bool]float64{true: 1}[v.note != ""], calm, 0.004)
	if share == 0 || v.lastNote == "" {
		return
	}
	text := v.face(14, false)
	longest := min(v.px(620), b.W-v.px(40)) - v.px(60)
	parts := lines(v.letters, v.lastNote, text, longest)
	widest := 0
	for _, s := range parts {
		w, _ := v.letters.size(s, text)
		widest = max(widest, w)
	}
	line := v.px(20)
	size := box{W: min(widest, longest) + v.px(60), H: len(parts)*line + v.px(22)}
	at := box{b.X + (b.W-size.W)/2, b.bottom() - size.H - v.px(20) + int((1-smooth(share))*float64(v.px(24))), size.W, size.H}
	radius := float64(v.px(8))
	c.shadow(at, radius, v.px(18), 0.22*share)
	c.fill(at, radius, v.theme.Float.faded(share))
	c.outline(at, radius, max(1, v.px(1)), v.theme.CardStroke)
	glyph, tone := glyphSuccess, activeDot
	if v.noteBad {
		glyph, tone = glyphWarning, warningMark
	}
	c.write(v.letters, glyph, v.icon(16), box{at.X + v.px(14), at.Y, v.px(20), at.H}, tone.faded(share), center)
	for i, s := range parts {
		c.write(v.letters, s, text, box{at.X + v.px(44), at.Y + v.px(11) + i*line, longest, line}, v.theme.Text.faded(share), left)
	}
}

func (v *view) hotAt(x, y int) *hot {
	for i := len(v.hots) - 1; i >= 0; i-- {
		if v.hots[i].Shown.contains(x, y) {
			return &v.hots[i]
		}
	}
	return nil
}

func (v *view) overThumb(x, y int) bool {
	_, thumb := v.thumb()
	return !v.busy() && thumb.contains(x, y)
}

func (v *view) open(p page) {
	if p != v.page {
		v.page, v.recording = p, ""
	}
}

func choiceOf(id string) (what string, option int, ok bool) {
	rest, ok := strings.CutPrefix(id, idChoose)
	if !ok {
		return "", 0, false
	}
	i := strings.LastIndex(rest, ":")
	_, err := fmt.Sscan(rest[i+1:], &option)
	return rest[:i], option, err == nil
}
