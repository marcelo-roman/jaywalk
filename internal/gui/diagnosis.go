package gui

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/client"
	"github.com/marcelo-roman/jaywalk/internal/finder"
	"github.com/marcelo-roman/jaywalk/internal/pair"
	"github.com/marcelo-roman/jaywalk/internal/setup"
)

type Wall uint8

const (
	WallUnknown Wall = iota
	WallOpen
	WallClosed
	WallBlocked
)

type Scan struct {
	Running  bool
	At       time.Time
	System   string
	Address  string
	Firewall Wall
	Held     bool
	Found    []finder.Found
}

const (
	idScan       = "scan"
	idCopyReport = "copy report"
	idFirewall   = "firewall"
	idRefuse     = "not now"
	scanAgain    = time.Minute
	siteOfIssues = "https://github.com/marcelo-roman/jaywalk/issues/new"
)

type level uint8

const (
	fine level = iota
	attention
	failing
)

type finding struct {
	key           string
	level         level
	glyph         string
	title, detail string
	button        push
}

func (v *view) findings() []finding {
	w, s := v.words, v.status
	var out []finding
	add := func(key string, l level, glyph, text string, button push, args ...any) {
		if len(args) > 0 {
			text = fmt.Sprintf(text, args...)
		}
		title, detail := headAndBody(text)
		out = append(out, finding{key, l, glyph, title, detail, button})
	}
	none := push{}
	if s.Link == NotRunning {
		add("stopped", failing, glyphPower, w.CheckStopped, v.toPage(connectionPage, w.SetUp, ""))
	}
	if s.Scan.Address == "" {
		add("no network", failing, glyphGlobe, w.CheckNoNetwork, none)
	} else {
		add("network", fine, glyphGlobe, w.CheckNetwork, none, s.Scan.Address)
	}
	allow := push{ID: idFirewall, Name: w.Allow + ": " + w.Firewall, Label: w.Allow, Primary: true}
	switch s.Scan.Firewall {
	case WallOpen:
		add("firewall", fine, glyphLock, w.CheckFirewall, none)
	case WallClosed:
		add("no firewall rule", attention, glyphLock, w.CheckNoRule, allow)
	case WallBlocked:
		add("blocked by the firewall", failing, glyphLock, w.CheckBlocked, allow)
	}
	out = append(out, v.connections()...)
	if len(s.Others) > 0 && v.state.Server {
		add("other servers", attention, glyphMachine, w.CheckOthers, none, strings.Join(s.Others, ", "))
	}
	if s.Scan.Held {
		add("pointer held", attention, glyphMouse, w.CheckHeld, none)
	}
	switch s.Administrator {
	case Allowed:
		add("administrator windows", fine, glyphShield, w.CheckAdministrator, none)
	case Asks:
		add("administrator windows not allowed", attention, glyphShield, w.CheckNoAdministrator, push{ID: idAdministrator, Name: w.Allow + ": " + w.QuickAdministrator, Label: w.Allow})
	}
	return out
}

func (v *view) connections() []finding {
	w, s := v.words, v.status
	if !v.state.Server {
		setUp := v.toPage(connectionPage, w.SetUp, "")
		switch t := v.problem(); {
		case s.Unpaired:
			return []finding{{"not added", attention, glyphConnection, w.ToBeAdded, fmt.Sprintf(w.CheckNotAdded, v.state.Name), push{}}}
		case t != nil:
			detail := ""
			if len(t.steps) > 0 {
				detail = t.steps[0]
			}
			return []finding{{"no connection: " + problemKey(s.Problem), failing, glyphConnection, t.title, detail, setUp}}
		case s.Link == Linked:
			return []finding{{"connected", fine, glyphConnection, v.linkedTo(), w.CheckConnected, push{}}}
		}
		return nil
	}
	online := map[string]Machine{}
	for _, m := range s.Machines {
		online[m.Name] = m
	}
	var out []finding
	seen := map[string]bool{v.state.Name: true}
	for _, name := range v.state.Desk.Names() {
		name = v.machineOf(name)
		if seen[name] {
			continue
		}
		seen[name] = true
		m, ok := online[name]
		label := v.labelOf(name)
		if !ok {
			title, detail := headAndBody(fmt.Sprintf(w.CheckOffline, label))
			out = append(out, finding{"machine disconnected", attention, glyphMachine, title, detail, push{}})
			continue
		}
		if theirs := strings.TrimPrefix(m.Version, "v"); theirs != "" && v.facts.Version != "" && theirs != v.facts.Version {
			title, detail := headAndBody(fmt.Sprintf(w.CheckVersion, label, theirs, v.facts.Version))
			out = append(out, finding{"machine with another version", attention, glyphUpdate, title, detail, push{}})
			continue
		}
		title, detail := headAndBody(fmt.Sprintf(w.CheckOnline, label, m.Address, max(m.Delay.Milliseconds(), 1)))
		out = append(out, finding{"machine connected", fine, glyphMachine, title, detail, push{}})
	}
	if len(out) == 0 {
		title, detail := headAndBody(w.CheckAlone)
		out = append(out, finding{"no machines", attention, glyphMachine, title, detail, push{ID: idAdd, Name: w.AddMachine, Label: w.AddMachine}})
	}
	return out
}

func problemKey(p client.Problem) string {
	keys := map[client.Problem]string{
		client.Nobody: "no server", client.Several: "many servers", client.Unreachable: "server silent", client.WrongSecret: "wrong secret",
		client.OtherVersion: "other version", client.NameClash: "name clash", client.Removed: "removed",
	}
	if k, ok := keys[p]; ok {
		return k
	}
	return "searching"
}

func (v *view) drawDiagnosis(c *canvas, b box) box {
	w, scan := v.words, v.status.Scan
	ready := !scan.At.IsZero()
	var all []finding
	wrong := 0
	if ready {
		all = v.findings()
		for _, f := range all {
			if f.level != fine {
				wrong++
			}
		}
	}
	title, tone, glyph := w.AllGood, green, glyphSuccess
	switch {
	case scan.Running || !ready:
		title, tone, glyph = w.CheckingNow, v.theme.Accent, glyphSearch
	case wrong == 1:
		title, tone, glyph = w.OneToCheck, amber, glyphWarning
	case wrong > 1:
		title, tone, glyph = fmt.Sprintf(w.ManyToCheck, wrong), amber, glyphWarning
	}
	again := push{ID: idScan, Name: w.CheckAgain, Glyph: glyphUpdate, Label: w.CheckAgain, Primary: true}
	report := push{ID: idCopyReport, Name: w.CopyReport, Glyph: glyphCopy, Label: w.CopyReport}
	width, draw := v.button(again, c)
	if ready {
		width, draw = v.row(part(v.button(report, c)), part(v.button(again, c)))
	}
	b = v.drawVerdict(c, b, glyph, tone, title, width, draw, scan.Running || !ready)
	if !ready {
		return b
	}
	for _, want := range []level{failing, attention, fine} {
		for _, f := range all {
			if f.level == want {
				b = v.drawFinding(c, b, f)
			}
		}
	}
	return v.drawPresent(c, b)
}

func (v *view) drawVerdict(c *canvas, b box, glyph string, tone colour, title string, width int, draw func(box), running bool) box {
	side, size := v.px(20), v.px(52)
	inside := b.W - 2*side - size - v.px(16)
	below := inside-width-v.px(12) < v.px(190)
	tall := v.px(92)
	if below {
		tall += v.px(44)
	}
	at := box{b.X, b.Y, b.W, tall}
	v.drawCard(c, at, v.theme.CardStroke)
	c.fill(at, float64(v.px(8)), tone.faded(0.07))
	badge := box{at.X + side, at.Y + v.px(20), size, size}
	if running {
		v.drawRadar(c, badge.X+size/2, badge.Y+size/2)
	} else {
		c.fill(badge, float64(size)/2, tone.faded(0.18))
		c.write(v.letters, glyph, v.icon(24), badge, tone, center)
	}
	text := box{badge.right() + v.px(16), badge.Y + v.px(3), inside, v.px(26)}
	if !below {
		text.W -= width + v.px(12)
	}
	c.write(v.letters, shorten(v.letters, title, v.face(18, true), text.W), v.face(18, true), text, v.theme.Text, left)
	detail := shorten(v.letters, v.words.CheckHint, v.face(12, false), text.W)
	c.write(v.letters, detail, v.face(12, false), box{text.X, text.bottom() + v.px(2), text.W, v.px(18)}, v.theme.Quiet, left)
	spot := box{at.right() - side - width, badge.Y + (size-v.px(32))/2, width, v.px(32)}
	if below {
		spot = box{text.X, badge.bottom() + v.px(12), width, v.px(32)}
		if width > inside {
			spot.X = at.X + side
		}
	}
	draw(spot)
	b.Y += at.H + v.px(10)
	return b
}

func (v *view) drawFinding(c *canvas, b box, f finding) box {
	k := card{Glyph: f.glyph, Title: f.title, Detail: f.detail}
	mark, tone := glyphSuccess, green
	switch f.level {
	case attention:
		mark, tone, k.Stroke = glyphWarning, amber, amber.faded(0.6)
	case failing:
		mark, tone, k.Stroke = glyphRemove, red, red.faded(0.6)
	}
	size := v.px(22)
	k.Width, k.Draw = size, func(at box) {
		spot := box{at.right() - size, at.Y + (at.H-size)/2, size, size}
		c.fill(spot, float64(size)/2, tone.faded(0.18))
		c.write(v.letters, mark, v.icon(11), spot, tone, center)
	}
	if f.button.ID != "" {
		k.Width, k.Draw = v.button(f.button, c)
	}
	return v.drawCards(c, b, k)
}

func (v *view) drawPresent(c *canvas, b box) box {
	w := v.words
	type place struct{ name, address, role string }
	var all []place
	seen := map[string]bool{v.state.Name: true}
	add := func(name, address, role string) {
		if !seen[name] {
			seen[name] = true
			all = append(all, place{name, address, role})
		}
	}
	for _, f := range v.status.Scan.Found {
		add(f.Name, strings.Join(f.Addrs, ", "), w.RoleServer)
	}
	for _, m := range v.status.Machines {
		add(m.Name, m.Address, w.RoleClient)
	}
	for _, p := range v.status.Nearby {
		add(p.Name, p.Address, w.ToBeAdded)
	}
	b = v.drawSection(c, b, w.OnTheNetwork)
	if len(all) == 0 {
		return v.drawCards(c, b, card{Glyph: glyphSearch, Title: w.NobodyElse, Detail: w.AddHint})
	}
	for _, p := range all {
		b = v.drawCards(c, b, card{Glyph: glyphMachine, Title: p.name, Detail: p.role + " · " + p.address})
	}
	return b
}

func (v *view) report() string {
	role := "client"
	if v.state.Server {
		role = "server"
	}
	edition := "installer"
	if v.facts.Packaged {
		edition = "Microsoft Store"
	}
	out := fmt.Sprintf("Jaywalk %s (%s, %s)\n%s\n", v.facts.Version, role, edition, v.status.Scan.System)
	for _, f := range v.findings() {
		out += "- " + [...]string{"ok", "attention", "error"}[f.level] + ": " + f.key + "\n"
	}
	return out
}

func (v *view) reportPage() string {
	body := "What happened:\n\n\nWhat I expected:\n\n\n---\n"
	if !v.status.Scan.At.IsZero() {
		body += v.report()
	} else {
		body += "Jaywalk " + v.facts.Version + "\n"
	}
	return siteOfIssues + "?body=" + url.QueryEscape(body)
}

func (v *view) offersAdministrator(p pair.Phase) bool {
	if v.status.Administrator != Asks {
		return false
	}
	machines := map[string]bool{}
	names := v.state.Desk.Names()
	for _, name := range names {
		machines[setup.MachineOf(name, func(other string) bool { return slices.Contains(names, other) })] = true
	}
	return p == pair.Joined || p == pair.Added && len(machines) <= 2
}

func (v *view) offerSheet() *sheet {
	w := v.words
	return &sheet{glyph: glyphShield, title: w.OfferTitle, tone: teal,
		buttons: []push{{ID: idRefuse, Name: w.NotNow, Label: w.NotNow}, {ID: idAdministrator, Name: w.Allow, Label: w.Allow, Primary: true}},
		draw: func(c *canvas, b box) box {
			b = v.paragraph(c, b, w.OfferDetail, v.theme.Text)
			b.Y += v.px(10)
			return v.paragraph(c, b, w.OfferHint, v.theme.Quiet)
		}}
}
