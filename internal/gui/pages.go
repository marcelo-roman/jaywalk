package gui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/client"
	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"github.com/marcelo-roman/jaywalk/internal/update"
)

func hotkeyName(s string) string {
	parts := strings.Split(s, "+")
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if p == "meta" {
			p = "win"
		}
		if p != "" {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "+")
}

type card struct {
	Glyph, Title, Detail string
	Width                int
	Draw                 func(b box)
	Stroke               colour
}

func (v *view) drawCards(c *canvas, b box, cards ...card) box {
	for _, k := range cards {
		tile, side := v.px(38), v.px(16)
		x := b.X + side + tile + v.px(14)
		whole := b.right() - side - x
		inside, below := whole, false
		if k.Width > 0 {
			if inside -= k.Width + side; inside < v.px(200) {
				inside, below = whole, true
			}
		}
		small := v.face(12, false)
		detail := lines(v.letters, k.Detail, small, inside)
		text := v.px(22) + len(detail)*v.px(16)
		if k.Detail == "" {
			detail, text = nil, v.px(20)
		}
		all := text
		if below {
			all += v.px(10) + v.px(32)
		}
		row := box{b.X, b.Y, b.W, max(v.px(68), all+v.px(28))}
		stroke := v.theme.CardStroke
		if k.Stroke != 0 {
			stroke = k.Stroke
		}
		v.drawCard(c, row, stroke)
		v.drawTinted(c, box{row.X + side, row.Y + v.px(15), tile, tile}, k.Glyph, 1)
		y := row.Y + (row.H-all)/2
		c.write(v.letters, k.Title, v.face(14, false), box{x, y, inside, v.px(20)}, v.theme.Text, left)
		for i, s := range detail {
			c.write(v.letters, s, small, box{x, y + v.px(22) + i*v.px(16), inside, v.px(16)}, v.theme.Quiet, left)
		}
		if k.Draw != nil {
			at := box{row.right() - side - k.Width, row.Y + (row.H-v.px(32))/2, k.Width, v.px(32)}
			if below {
				at = box{x, y + text + v.px(10), min(k.Width, whole), v.px(32)}
			}
			k.Draw(at)
		}
		b.Y += row.H + v.px(6)
	}
	return b
}

func (v *view) drawSection(c *canvas, b box, title string) box {
	if b.Y > v.bodyTop() {
		b.Y += v.px(14)
	}
	c.write(v.letters, title, v.face(14, true), box{b.X + v.px(2), b.Y, b.W, v.px(20)}, v.theme.Text, left)
	b.Y += v.px(28)
	return b
}

func (v *view) button(p push, c *canvas) (int, func(box)) {
	return v.buttonWidth(p.Glyph, p.Label), func(b box) { v.drawButton(c, p, b) }
}

func (v *view) pill(text string, c *canvas) (int, func(box)) {
	w := min(v.pillWidth(text), v.px(220))
	return w, func(b box) {
		h := v.px(24)
		v.drawPill(c, shorten(v.letters, text, v.face(12, false), b.W-v.px(12)), box{b.X, b.Y + (b.H-h)/2, b.W, h})
	}
}

type control struct {
	width int
	draw  func(box)
}

func (v *view) row(parts ...control) (int, func(box)) {
	all := 0
	for i, p := range parts {
		if all += p.width; i > 0 {
			all += v.px(10)
		}
	}
	return all, func(b box) {
		x := b.X
		for _, p := range parts {
			p.draw(box{x, b.Y, p.width, b.H})
			x += p.width + v.px(10)
		}
	}
}

func part(width int, draw func(box)) control { return control{width, draw} }

func (v *view) toggle(id, glyph, title, detail string, on bool, c *canvas) card {
	wide, _ := v.letters.size(v.words.Off, v.face(14, false))
	other, _ := v.letters.size(v.words.On, v.face(14, false))
	return card{Glyph: glyph, Title: title, Detail: detail, Width: max(wide, other) + v.px(66), Draw: func(b box) { v.drawSwitch(c, id, title, on, b) }}
}

func (v *view) choice(id, glyph, title, detail string, options []string, chosen int, c *canvas) card {
	return card{Glyph: glyph, Title: title, Detail: detail, Width: v.choiceWidth(options), Draw: func(b box) { v.drawChoice(c, id, title, options, chosen, b) }}
}

func (v *view) problem() string {
	w := v.words
	if v.status.Problem == client.Removed || v.status.Problem == client.WrongSecret && v.state.Paired != "" {
		return w.ProblemRemoved
	}
	return map[client.Problem]string{
		client.Nobody: w.ProblemNobody, client.Several: w.ProblemSeveral, client.Unreachable: w.ProblemUnreachable,
		client.WrongSecret: w.ProblemSecret, client.OtherVersion: w.ProblemVersion, client.NameClash: w.ProblemName,
	}[v.status.Problem]
}

func (v *view) drawConnection(c *canvas, b box) box {
	if v.status.Unpaired && !v.state.Server {
		b = v.drawWarning(c, b, v.words.ToBeAdded+". "+v.words.ToBeAddedHint)
	} else if !v.state.Server && v.status.Link == Searching {
		if text := v.problem(); text != "" {
			b = v.drawWarning(c, b, text)
		}
	}
	b = v.drawRoles(c, b)
	if v.state.Server {
		return v.drawServerSide(c, b)
	}
	return v.drawClientSide(c, b)
}

func (v *view) drawRoles(c *canvas, b box) box {
	w, gap, h := v.words, v.px(10), v.px(76)
	wide := (b.W - gap) / 2
	for i, r := range []struct {
		id, glyph, title, detail string
		on                       bool
	}{
		{idServerRole, glyphKeyboard, w.RoleServer, w.RoleServerDetail, v.state.Server},
		{idClientRole, glyphScreen, w.RoleClient, w.RoleClientDetail, !v.state.Server},
	} {
		at := box{b.X + i*(wide+gap), b.Y, wide, h}
		name := r.title
		if r.on {
			name += ": " + w.On
		}
		hot := v.add(r.id, name, pushButton, at)
		on, over := v.motion.fade("role "+r.id, r.on, calm), v.motion.fade("over "+r.id, v.hover == r.id, quick)
		radius := float64(v.px(8))
		v.drawCard(c, at, v.theme.CardStroke)
		c.fill(at, radius, v.theme.Hover.faded(over))
		c.fill(at, radius, v.theme.Accent.faded(0.08*on))
		c.outline(at, radius, v.px(2), v.theme.Accent.faded(on))
		tile := v.px(38)
		v.drawTinted(c, box{at.X + v.px(14), at.Y + (h-tile)/2, tile, tile}, r.glyph, 0.55+0.45*on)
		text := box{at.X + v.px(64), at.Y + v.px(18), at.W - v.px(64) - v.px(38), v.px(20)}
		c.write(v.letters, r.title, v.face(14, true), text, v.theme.Text, left)
		c.write(v.letters, r.detail, v.face(12, false), box{text.X, text.Y + v.px(21), text.W, v.px(16)}, v.theme.Quiet, left)
		dot := v.px(18)
		mark := box{at.right() - v.px(14) - dot, at.Y + (h-dot)/2, dot, dot}
		c.outline(mark, float64(dot)/2, max(1, v.px(1)), v.theme.SwitchStroke.faded(1-on))
		c.fill(mark, float64(dot)/2, v.theme.Accent.faded(on))
		core := int(float64(v.px(8)) * on)
		c.fill(mark.centered(core, core), float64(core)/2, v.theme.OnAccent)
		v.drawFocus(c, hot, radius)
	}
	b.Y += h + v.px(12)
	return b
}

func (v *view) drawServerSide(c *canvas, b box) box {
	w := v.words
	address := v.facts.Address
	if address == "" {
		address = w.NoAddress
	}
	width, draw := v.pill(address, c)
	if v.facts.Address != "" {
		width, draw = v.row(part(width, draw), part(v.button(push{ID: idCopyAddress, Name: w.Copy + ": " + w.Address, Glyph: glyphCopy, Label: w.Copy}, c)))
	}
	b = v.drawCards(c, b,
		v.toggle(idAdvertise, glyphConnection, w.Advertise, w.AdvertiseDetail, v.state.Advertise, c),
		card{Glyph: glyphGlobe, Title: w.Address, Detail: fmt.Sprintf(w.AddressDetail, v.facts.Host), Width: width, Draw: draw},
	)
	if v.state.HasSecret {
		width, draw := v.button(push{ID: idCopySecret, Name: w.Copy + ": " + w.Secret, Glyph: glyphCopy, Label: w.Copy}, c)
		b = v.drawCards(c, b, card{Glyph: glyphKey, Title: w.Secret, Detail: w.SecretDetail, Width: width, Draw: draw})
	}
	return b
}

func (v *view) drawClientSide(c *canvas, b box) box {
	w := v.words
	auto := v.state.Discovers()
	b = v.drawCards(c, b, v.toggle(idAutoFind, glyphSearch, w.AutoFind, w.AutoFindDetail, auto, c))
	if auto {
		b = v.drawFound(c, b)
	}
	field := part(v.px(230), func(b box) { v.drawField(c, idAddressField, w.Manual, false, b) })
	width, draw := v.row(field, part(v.button(push{ID: idConnect, Name: w.Connect, Label: w.Connect}, c)))
	manual := card{Glyph: glyphGlobe, Title: w.Manual, Detail: w.ManualDetail, Width: width, Draw: draw}
	if !auto {
		manual.Stroke = v.theme.Accent.faded(0.6)
	}
	secret := part(v.px(230), func(b box) { v.drawField(c, idSecretField, w.SecretField, true, b) })
	width, draw = v.row(secret, part(v.button(push{ID: idSaveSecret, Name: w.Save + ": " + w.SecretField, Label: w.Save}, c)))
	return v.drawCards(c, b, manual, card{Glyph: glyphKey, Title: w.SecretField, Detail: w.SecretFieldDetail, Width: width, Draw: draw})
}

func (v *view) drawFound(c *canvas, b box) box {
	w := v.words
	line := v.px(48)
	rows := len(v.status.Found)
	want := float64(line * (rows + 1))
	h := int(v.motion.slide("found height", want, calm))
	list := box{b.X, b.Y - v.px(2), b.W, h}
	v.drawCard(c, list, v.theme.CardStroke)
	undo := c.within(list)
	defer undo()
	for i, f := range v.status.Found {
		row := box{list.X, list.Y + i*line, list.W, line}
		share := v.motion.appear("found "+f.Name, 9)
		inside := box{row.X + v.px(20), row.Y, row.W - 2*v.px(16), row.H}
		c.write(v.letters, glyphMachine, v.icon(18), box{inside.X, row.Y, v.px(30), row.H}, blue.faded(share), center)
		used := v.status.Link == Linked && strings.EqualFold(v.status.Server, f.Name)
		right := inside.right()
		if used {
			width := v.pillWidth(w.InUse)
			v.drawPill(c, w.InUse, box{right - width, row.Y + (line-v.px(24))/2, width, v.px(24)})
			right -= width
		} else if !v.status.Unpaired {
			width := v.buttonWidth("", w.Use)
			v.drawButton(c, push{ID: idUse + f.Name, Name: w.Use + ": " + f.Name, Label: w.Use}, box{right - width, row.Y + (line-v.px(30))/2, width, v.px(30)})
			right -= width
		}
		from := w.ByNetwork
		if f.ByDNS {
			from = w.ByDNS
		}
		text := box{inside.X + v.px(50), row.Y + v.px(6), right - v.px(12) - inside.X - v.px(50), v.px(20)}
		c.write(v.letters, f.Name, v.face(14, false), text, v.theme.Text.faded(share), left)
		first, _, _ := strings.Cut(strings.Join(f.Addrs, " "), " ")
		c.write(v.letters, from+"  ·  "+first, v.face(12, false), box{text.X, text.Y + v.px(19), text.W, v.px(16)}, v.theme.Quiet.faded(share), left)
		c.fill(box{row.X + v.px(16), row.bottom() - 1, row.W - 2*v.px(16), 1}, 0, v.theme.Divider)
	}
	row := box{list.X, list.Y + rows*line, list.W, line}
	v.drawRadar(c, row.X+v.px(35), row.Y+line/2)
	c.write(v.letters, w.LookingNow, v.face(12, false), box{row.X + v.px(70), row.Y, row.W - v.px(90), line}, v.theme.Quiet, left)
	b.Y += h + v.px(4)
	return b
}

func (v *view) drawRadar(c *canvas, x, y int) { v.drawWaves(c, x, y, v.theme.Accent) }

func (v *view) drawWaves(c *canvas, x, y int, col colour) {
	cx, cy := float64(x), float64(y)
	t := v.motion.loop(2.4)
	for i := range 3 {
		wave := t + float64(i)/3
		if wave >= 1 {
			wave--
		}
		c.ring(cx, cy, 2+wave*float64(v.px(15)), float64(v.px(1.5)), col.faded((1-wave)*0.8), 0, 1)
	}
	size := v.px(6)
	c.fill(box{x - size/2, y - size/2, size, size}, float64(size)/2, col)
}

var (
	delays      = []time.Duration{0, 150 * time.Millisecond, 300 * time.Millisecond, 600 * time.Millisecond}
	updateModes = []string{config.UpdatesAuto, config.UpdatesNotify, config.UpdatesOff}
)

func (v *view) hotkey(id, glyph, title, detail, keys string, c *canvas) card {
	w := v.words
	name := hotkeyName(keys)
	if name == "" {
		name = w.NoKey
	}
	p := push{ID: idRecord + id, Name: title + ": " + name, Glyph: glyphKeyboard, Label: name}
	if v.recording == id {
		p.Label, p.Primary = w.PressKeys, true
	}
	width, draw := v.button(p, c)
	return card{Glyph: glyph, Title: title, Detail: detail, Width: width, Draw: draw}
}

func (v *view) drawSettings(c *canvas, b box) box {
	w, s := v.words, v.state
	tongues, spoken := []string{w.Automatic}, 0
	for i, t := range i18n.Tongues {
		tongues = append(tongues, t.Name)
		if s.Language != "" && i18n.For(s.Language) == i18n.For(t.Tag) {
			spoken = i + 1
		}
	}
	b = v.drawSection(c, b, w.General)
	b = v.drawCards(c, b,
		v.toggle(idAutostart, glyphPower, w.StartWithSystem, w.StartDetail, v.facts.Autostart, c),
		v.choice(idLanguage, glyphLanguage, w.Language, w.LanguageDetail, tongues, spoken, c),
	)
	if v.status.CanCount {
		b = v.drawCards(c, b, v.toggle(idStatistics, glyphChart, w.Statistics, w.StatisticsDetail, v.counts(), c))
	}

	b = v.drawSection(c, b, w.Sharing)
	folder := v.facts.Downloads
	if s.Folder != "" {
		folder = config.Expand(s.Folder)
	}
	width, draw := v.row(part(v.button(push{ID: idPickFolder, Name: w.Change + ": " + w.FilesFolder, Label: w.Change}, c)),
		part(v.button(push{ID: idOpenFiles, Name: w.OpenIt + ": " + w.FilesFolder, Label: w.OpenIt}, c)))
	b = v.drawCards(c, b,
		v.toggle(idClipboard, glyphClipboard, w.Clipboard, w.ClipboardDetail, s.Clipboard, c),
		v.toggle(idTakeFiles, glyphReceive, w.TakeFiles, w.TakeFilesDetail, s.Files, c),
		card{Glyph: glyphFolder, Title: w.FilesFolder, Detail: folder, Width: width, Draw: draw},
	)

	if s.Server {
		waits := []string{w.NoDelay}
		for _, d := range delays[1:] {
			waits = append(waits, fmt.Sprintf("%d ms", d.Milliseconds()))
		}
		b = v.drawSection(c, b, w.Crossing)
		b = v.drawCards(c, b,
			v.choice(idDelay, glyphEdge, w.EdgeDelay, w.EdgeDelayDetail, waits, slices.Index(delays, s.EdgeDelay), c),
			v.toggle(idDoubleTap, glyphEdge, w.DoubleTap, w.DoubleTapDetail, s.DoubleTap, c),
			v.toggle(idWithCtrl, glyphKeyboard, w.WithCtrl, w.WithCtrlDetail, s.WithCtrl, c),
			v.toggle(idCorners, glyphMouse, w.GuardCorners, w.GuardCornersDetail, s.GuardCorners, c),
		)
		b = v.drawSection(c, b, w.KeysSection)
		name := shorten(v.letters, v.layoutName(), v.face(14, false), v.px(200))
		width, draw := v.button(push{ID: idLayout, Name: w.KeyboardLayout + ": " + v.layoutName(), Glyph: glyphLetters, Label: name}, c)
		b = v.drawCards(c, b,
			card{Glyph: glyphLetters, Title: w.KeyboardLayout, Detail: w.KeyboardLayoutDetail, Width: width, Draw: draw},
			v.hotkey("home", glyphHome, w.BringBack, w.BringBackDetail, s.Hotkeys.Home, c),
			v.hotkey("pause", glyphPause, w.PauseKey, w.PauseKeyDetail, s.Hotkeys.Pause, c),
			v.hotkey("lock", glyphLock, w.LockKey, w.LockKeyDetail, s.Hotkeys.Lock, c),
			v.toggle(idLockTogether, glyphLock, w.LockTogether, w.LockTogetherDetail, s.LockTogether, c),
		)
	} else {
		b = v.drawSection(c, b, w.MouseAndKeyboard)
		b = v.drawCards(c, b, v.toggle(idCharacters, glyphLetters, w.SameCharacters, w.SameCharactersDetail, s.SameCharacters, c))
	}
	b.Y += v.px(8)
	width, draw = v.button(push{ID: idFolder, Name: w.OpenIt + ": " + w.Folder, Label: w.OpenIt}, c)
	return v.drawCards(c, b, card{Glyph: glyphFolder, Title: w.Folder, Detail: w.FolderDetail, Width: width, Draw: draw})
}

func (v *view) drawAbout(c *canvas, b box) box {
	w := v.words
	hero := box{b.X, b.Y, b.W, v.px(150)}
	v.drawCard(c, hero, v.theme.CardStroke)
	demo := v.px(230)
	if hero.W < v.px(560) {
		demo = 0
	}
	if demo > 0 {
		v.drawDemo(c, box{hero.right() - demo - v.px(20), hero.Y + v.px(38), demo, v.px(74)})
	}
	text := box{hero.X + v.px(24), hero.Y + v.px(30), hero.W - demo - v.px(60), v.px(34)}
	c.write(v.letters, "Jaywalk", face{Family: displayFamily, Size: 26 * v.scale, Bold: true}, text, v.theme.Text, left)
	c.write(v.letters, fmt.Sprintf(w.VersionOf, v.facts.Version), v.face(14, false), box{text.X, text.bottom(), text.W, v.px(22)}, v.theme.Quiet, left)
	y := text.bottom() + v.px(26)
	for _, s := range lines(v.letters, w.Tagline, v.face(14, false), text.W) {
		c.write(v.letters, s, v.face(14, false), box{text.X, y, text.W, v.px(20)}, v.theme.Text, left)
		y += v.px(20)
	}
	b.Y += hero.H + v.px(6)

	b = v.drawSection(c, b, w.Updates)
	if v.facts.Packaged {
		b = v.drawCards(c, b, card{Glyph: glyphUpdate, Title: w.FromTheStore, Detail: w.FromTheStoreDetail})
	} else {
		modes := []string{w.UpdateAuto, w.UpdateNotify, w.UpdateOff}
		b = v.drawUpdate(c, b)
		b = v.drawCards(c, b, v.choice(idUpdates, glyphPower, w.HowToUpdate, w.UpdatesDetail, modes, slices.Index(updateModes, v.state.Updates), c))
	}

	b = v.drawSection(c, b, w.Links)
	link := func(id, glyph, title, detail string) card {
		width, draw := v.button(push{ID: id, Name: w.OpenIt + ": " + title, Glyph: glyphGlobe, Label: w.OpenIt}, c)
		return card{Glyph: glyph, Title: title, Detail: detail, Width: width, Draw: draw}
	}
	return v.drawCards(c, b,
		link(idSite, glyphCode, w.SourceCode, "github.com/marcelo-roman/jaywalk"),
		link(idReport, glyphReport, w.ReportProblem, "github.com/marcelo-roman/jaywalk/issues"),
		link(idPrivacy, glyphShield, w.Privacy, w.PrivacyDetail),
		link(idLicense, glyphLicense, w.License, "© 2026 Marcelo Roman"),
	)
}

func (v *view) drawUpdate(c *canvas, b box) box {
	w, u := v.words, v.status.Update
	check := push{ID: idCheck, Name: w.CheckNow, Glyph: glyphUpdate, Label: w.CheckNow}
	install := push{ID: idInstall, Name: w.InstallNow, Glyph: glyphReceive, Label: w.InstallNow, Primary: true}
	if u.ByHand {
		install = push{ID: idSeeVersion, Name: w.SeeVersion, Glyph: glyphGlobe, Label: w.SeeVersion, Primary: true}
	}
	title, act, busy := w.NeverChecked, &check, false
	detail := ""
	if u.ByHand {
		detail = w.PortableUpdate
	}
	switch u.Phase {
	case update.Checking:
		title, act, busy = w.Checking, nil, true
	case update.Newest:
		title = w.UpToDate
	case update.Unpublished:
		title = w.Unpublished
	case update.Found:
		title, act = fmt.Sprintf(w.VersionFound, u.Version), &install
	case update.Downloading:
		title, act, busy = fmt.Sprintf(w.DownloadingIt, u.Version), nil, true
	case update.Ready:
		title, act = fmt.Sprintf(w.ReadyToInstall, u.Version), &install
	case update.Installing:
		title, act, busy = fmt.Sprintf(w.InstallingIt, u.Version), nil, true
	case update.Failed:
		title, detail = w.Updates, fmt.Sprintf(w.UpdateFailed, u.Err)
	}
	k := card{Glyph: glyphUpdate, Title: title, Detail: detail}
	switch {
	case act != nil:
		k.Width, k.Draw = v.button(*act, c)
	case busy:
		k.Width = v.px(32)
		k.Draw = func(b box) {
			size := float64(v.px(10))
			x, y := float64(b.X)+float64(b.W)/2, float64(b.Y)+float64(b.H)/2
			if u.Phase == update.Downloading {
				done := v.motion.glide("download", 0, u.Share, calm, 0.003)
				c.ring(x, y, size, float64(v.px(3)), v.theme.Hover, 0, 1)
				c.ring(x, y, size, float64(v.px(3)), v.theme.Accent, 0, done)
				return
			}
			turn := v.motion.loop(1.1)
			c.ring(x, y, size, float64(v.px(3)), v.theme.Accent, turn, turn+0.75)
		}
	}
	return v.drawCards(c, b, k)
}
