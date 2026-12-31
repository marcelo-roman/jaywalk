package gui

import "fmt"

const (
	idLockAll       = "lock all"
	idAdministrator = "administrator"
	idCopyInstall   = "copy install"
	idMore          = "more"
	installCommand  = "irm https://marceloroman.com.br/jaywalk/install.ps1 | iex"
	quickTall       = 38
)

type quickAction struct {
	push
	toggles, on bool
}

func (v *view) quickActions() []quickAction {
	w := v.words
	all := []quickAction{
		{push{ID: idClipboard, Name: w.Clipboard, Glyph: glyphClipboard, Label: w.QuickClipboard}, true, v.state.Clipboard},
		{push{ID: fmt.Sprint(idPages, int(filesPage)), Name: w.Files, Glyph: glyphFolder, Label: w.Files}, false, false},
	}
	if v.state.Server && len(v.status.Machines) > 0 {
		all = append(all, quickAction{push{ID: idLockAll, Name: w.LockAll, Glyph: glyphLock, Label: w.QuickLock}, false, false})
	}
	if v.status.Administrator != NeverAsks {
		all = append(all, quickAction{push{ID: idAdministrator, Name: w.ControlAdministrator, Glyph: glyphShield, Label: w.QuickAdministrator}, true, v.status.Administrator == Allowed})
	}
	return all
}

func (v *view) drawQuick(c *canvas, b box) {
	f, edge := v.face(13, false), v.px(4)
	actions := v.quickActions()
	widths, all := make([]int, len(actions)), 2*edge
	for i, a := range actions {
		wide, _ := v.letters.size(a.Label, f)
		widths[i] = wide + v.px(46)
		all += widths[i]
	}
	for i := range actions {
		if all <= b.W {
			break
		}
		all -= widths[i] - v.px(42)
		actions[i].Label, widths[i] = "", v.px(42)
	}
	tray := box{b.X + (b.W-all)/2, b.Y, all, v.px(quickTall)}
	round := float64(tray.H) / 2
	c.shadow(tray, round, v.px(12), 0.12)
	c.fill(tray, round, v.theme.Float)
	c.outline(tray, round, max(1, v.px(1)), v.theme.CardStroke)
	x := tray.X + edge
	for i, a := range actions {
		at := box{x, tray.Y + edge, widths[i], tray.H - 2*edge}
		x += widths[i]
		name := a.Name
		if a.toggles {
			name += ": " + map[bool]string{true: v.words.On, false: v.words.Off}[a.on]
		}
		h := v.add(a.ID, name, pushButton, at)
		v.hots[len(v.hots)-1].Tip = name
		on := v.motion.fade("quick "+a.ID, a.on, calm)
		radius := float64(at.H) / 2
		c.fill(at, radius, v.theme.Accent.faded(0.13*on))
		c.fill(at, radius, v.theme.Hover.faded(v.motion.fade("over "+a.ID, v.hover == a.ID, quick)))
		tone := toneOf(a.Glyph)
		if a.toggles {
			tone = mix(v.theme.Quiet, v.theme.Accent, on)
		}
		c.write(v.letters, a.Glyph, v.icon(14), box{at.X + v.px(12), at.Y, v.px(18), at.H}, tone, center)
		c.write(v.letters, a.Label, f, box{at.X + v.px(35), at.Y, at.W - v.px(42), at.H}, v.theme.Text, left)
		v.drawFocus(c, h, radius)
	}
	low := b.Y + tray.H + v.px(8)
	v.drawHints(c, box{b.X, low, b.W, b.bottom() - low})
}
