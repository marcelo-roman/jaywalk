package gui

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/edition"
	"github.com/marcelo-roman/jaywalk/internal/hid"
	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"github.com/marcelo-roman/jaywalk/internal/setup"
	"github.com/marcelo-roman/jaywalk/internal/stats"
	"golang.org/x/sys/windows"
)

func (w *window) saveDesk() { w.settle(setup.Draw(w.path, w.view.state.Desk)) }

func (w *window) change(f func(*config.Config)) {
	w.settle(setup.Change(w.path, func(c *config.Config) error {
		f(c)
		return nil
	}))
}

func (w *window) settle(err error) bool {
	w.dirty = true
	if err != nil {
		w.tell(fmt.Sprintf(w.view.words.CannotSave, err), true)
		w.reload()
		return false
	}
	w.app.Saved()
	w.reload()
	return true
}

func (w *window) activate(id string) {
	v := w.view
	w.dirty = true
	if v.recording != "" {
		v.recording = ""
	}
	if n, ok := strings.CutPrefix(id, idTourStep); ok {
		if at, err := strconv.Atoi(n); err == nil {
			v.turnTo(at)
		}
		return
	}
	if n, ok := strings.CutPrefix(id, idShelf); ok {
		i, _ := strconv.Atoi(n)
		v.shelf, v.scroll[filesPage] = shelf(i), 0
		return
	}
	if n, ok := strings.CutPrefix(id, idOpenFile); ok {
		w.openFile(n, false)
		return
	}
	if n, ok := strings.CutPrefix(id, idShowFile); ok {
		w.openFile(n, true)
		return
	}
	if n, ok := strings.CutPrefix(id, idPages); ok {
		v.open(page(n[0] - '0'))
		w.app.Viewed(pageNames[v.page])
		v.facts = readFacts()
		return
	}
	if name, ok := strings.CutPrefix(id, idScreen); ok {
		if v.chosen == name {
			name = ""
		}
		v.chosen = name
		return
	}
	if name, ok := strings.CutPrefix(id, idUse); ok {
		w.settle(setup.Use(w.path, name))
		return
	}
	if name, ok := strings.CutPrefix(id, idInvite); ok {
		w.app.Invite(name)
		return
	}
	if n, ok := strings.CutPrefix(id, idCancelSend); ok {
		if transfer, err := strconv.Atoi(n); err == nil {
			w.app.Cancel(transfer)
		}
		return
	}
	if key, ok := strings.CutPrefix(id, idRecord); ok {
		v.recording, w.recorded = key, 0
		return
	}
	if what, option, ok := choiceOf(id); ok {
		if !w.alter(what, option) {
			w.choose(what, option)
		}
		return
	}
	w.press(id)
}

func (w *window) choose(what string, option int) {
	switch what {
	case idLanguage:
		tag := ""
		if option > 0 {
			tag = i18n.Tongues[option-1].Tag
		}
		i18n.Use(tag)
		w.view.words = i18n.Current()
		w.change(func(c *config.Config) { c.Language = tag })
	case idDelay:
		w.change(func(c *config.Config) { c.Server.EdgeDelay = config.Duration(delays[option]) })
	case idUpdates:
		w.change(func(c *config.Config) { c.Updates = updateModes[option] })
	}
}

func (w *window) press(id string) {
	v, s := w.view, w.view.state
	flip := func(on bool) *bool {
		off := !on
		return &off
	}
	switch id {
	case idPause:
		w.app.Pause(!v.status.Paused)
	case idTour:
		v.startTour()
		w.wants = idTourNext
	case idTourSkip:
		w.endTour()
	case idTourBack:
		if v.turnTo(v.tour.at - 1); v.tour.at == 0 {
			w.wants = idTourNext
		}
	case idTourNext:
		if v.tour.at == len(v.steps())-1 {
			w.endTour()
			return
		}
		if v.turnTo(v.tour.at + 1); v.offersToAdd() {
			w.wants = idAdd
		}
	case idLockAll:
		w.app.Lock("")
	case idClearFiles:
		if err := w.app.ClearFiles(); err != nil {
			w.tell(fmt.Sprintf(v.words.CannotSave, err), true)
		}
	case idRefuse:
		v.offering = false
	case idScan:
		w.app.Scan()
	case idCopyReport:
		if err := copyText(windows.Handle(w.hwnd), v.report(), false); err != nil {
			w.copied(err)
			return
		}
		w.tell(v.words.CopiedReport, false)
	case idFirewall:
		app := w.app
		go func() {
			if allowInFirewall() == nil {
				time.Sleep(firewallTakes)
				app.Scan()
			}
		}()
	case idNotify:
		w.change(func(c *config.Config) { c.Notifications = flip(s.Notifies) })
	case idTerms:
		openAnything(site + "/blob/main/docs/" + v.words.TermsPage)
	case idStar:
		openAnything(site)
		w.save(setup.EndInvitation)
	case idHelp:
		openAnything(site + "/blob/main/CONTRIBUTING.md")
		w.save(setup.EndInvitation)
	case idLater:
		w.save(func(c *config.Config) { setup.PostponeInvitation(c, time.Now()) })
	case idRate:
		openAnything("ms-windows-store://review/?PFN=" + edition.FamilyName())
		w.save(setup.EndInvitation)
	case idAdministrator:
		v.offering = false
		if v.status.Administrator == Allowed {
			w.tell(v.words.AdministratorAllowed, false)
			return
		}
		go w.app.AllowAdministrator()
	case idCopyInstall:
		if err := copyText(windows.Handle(w.hwnd), installCommand, false); err != nil {
			w.copied(err)
			return
		}
		w.tell(v.words.CopiedInstall, false)
	case idMore:
		if b := w.buttons[idMore]; b != nil {
			x, y := w.onScreen(b.box.X, b.box.Y)
			w.pop(x, y, w.menuOf(v.chosen))
		}
	case idAdd:
		w.endTour()
		v.adding, v.listAt, v.facts, w.lookedAt = true, 0, readFacts(), time.Time{}
	case idCloseAdd:
		v.adding = false
	case idYes, idNo:
		if time.Since(w.askedAt) > thinkFor {
			w.app.Answer(id == idYes)
		}
	case idDismiss:
		w.app.Dismiss()
	case idLeadYes, idLeadNo:
		w.answerLead(id == idLeadYes)
	case idProps:
		w.properties(v.chosen, false)
	case idSwitch:
		w.switchScreen(v.chosen, false)
	case idCloseProps:
		v.editing = nil
	case idSaveProps:
		w.saveProperties()
	case idReverse:
		if v.editing != nil {
			v.editing.Draft.Reverse = !v.editing.Draft.Reverse
		}
	case idDoubleTap:
		w.change(func(c *config.Config) { c.Server.DoubleTap = !s.DoubleTap })
	case idWithCtrl:
		w.change(func(c *config.Config) { c.Server.CrossWithCtrl = !s.WithCtrl })
	case idLockTogether:
		w.change(func(c *config.Config) { c.Server.LockTogether = !s.LockTogether })
	case idLayout:
		w.pickLayout()
	case idRemove:
		v.removing = v.machineOf(v.chosen)
	case idKeep:
		v.removing = ""
	case idDelete:
		name := v.removing
		v.removing, v.chosen = "", ""
		if w.settle(setup.Remove(w.path, name)) {
			w.tell(fmt.Sprintf(v.words.Removed, name), false)
			w.app.Did(stats.MachineDeleted, stats.Done)
		}
	case idVisit:
		w.app.Visit(v.chosen)
	case idSend:
		w.sendTo(v.machineOf(v.chosen))
	case idCopyAddress:
		w.copied(copyText(windows.Handle(w.hwnd), v.facts.Address, false))
	case idCopySecret:
		secret, err := secretOf(w.path)
		if err == nil {
			err = copyText(windows.Handle(w.hwnd), secret, true)
		}
		w.copied(err)
	case idServerRole, idClientRole:
		role := map[string]string{idServerRole: config.RoleServer, idClientRole: config.RoleClient}[id]
		if id == idServerRole && !s.Server && v.status.Link == Linked {
			w.app.Lead(s.Name)
			return
		}
		if s.Server != (role == config.RoleServer) {
			if w.settle(setup.Become(w.path, role)) {
				w.app.Did(stats.RoleChanged, stats.Done)
			}
		}
	case idAdvertise:
		w.change(func(c *config.Config) { c.Server.Advertise = flip(s.Advertise) })
	case idAutoFind:
		if s.Discovers() {
			w.connect()
			return
		}
		w.change(func(c *config.Config) { c.Client.Connect = "auto" })
	case idConnect:
		w.connect()
	case idSaveSecret:
		w.saveSecret()
	case idAutostart:
		if err := startWithWindows(!v.facts.Autostart); errors.Is(err, errRefused) {
			w.tell(v.words.StartRefused, true)
			openAnything("ms-settings:startupapps")
		} else if err != nil {
			w.tell(fmt.Sprintf(v.words.CannotChange, err), true)
		}
		v.facts = readFacts()
	case idClipboard:
		w.change(func(c *config.Config) { c.Share.Clipboard = flip(s.Clipboard) })
	case idTakeFiles:
		w.change(func(c *config.Config) { c.Share.Files = flip(s.Files) })
	case idPickFolder:
		if picked := w.pick(true); len(picked) == 1 {
			w.change(func(c *config.Config) { c.Share.Folder = picked[0] })
		}
	case idOpenFiles:
		openReceived(s.Folder)
	case idCorners:
		w.change(func(c *config.Config) { c.Server.GuardCorners = !s.GuardCorners })
	case idCharacters:
		w.change(func(c *config.Config) {
			if c.Client.Keyboard = ""; s.SameCharacters {
				c.Client.Keyboard = config.KeyboardPhysical
			}
		})
	case idFolder:
		openSettings(w.path)
	case idCheck:
		w.app.CheckForUpdate()
	case idInstall:
		w.app.InstallUpdate()
	case idSeeVersion:
		target := v.status.Update.Page
		if !strings.HasPrefix(target, site+"/") {
			target = site + "/releases"
		}
		openAnything(target)
	case idStatistics:
		w.count(!v.counts())
	case idShareUse, idShareNothing:
		w.count(id == idShareUse)
	case idPrivacy:
		openAnything(site + "/blob/main/docs/" + v.words.PrivacyPage)
	case idSite:
		openAnything(site)
	case idReport:
		openAnything(v.reportPage())
	case idLicense:
		openAnything(site + "/blob/main/LICENSE")
	}
}

func (w *window) endTour() {
	v := w.view
	if v.tour == nil {
		return
	}
	v.tour, w.dirty = nil, true
	if v.state.TourSeen {
		return
	}
	w.save(func(c *config.Config) { c.TourSeen = true })
}

func (w *window) save(f func(*config.Config)) {
	err := setup.Change(w.path, func(c *config.Config) error {
		f(c)
		return nil
	})
	if err != nil {
		w.tell(fmt.Sprintf(w.view.words.CannotSave, err), true)
	}
	w.dirty = true
	w.reload()
}

func (w *window) count(yes bool) { w.change(func(c *config.Config) { c.Statistics = &yes }) }

func isAddress(text string) bool {
	return text != "" && strings.Trim(strings.ToLower(text), "abcdefghijklmnopqrstuvwxyz0123456789.-_:[],") == ""
}

func (w *window) connect() {
	address := w.textOf(idAddressField)
	if !isAddress(address) || strings.EqualFold(address, "auto") {
		w.tell(w.view.words.AddressInvalid, true)
		if b := w.buttons[idAddressField]; b != nil {
			procSetFocus.Call(b.hwnd)
		}
		return
	}
	w.change(func(c *config.Config) { c.Client.Connect, c.Client.Server = address, "" })
}

func (w *window) saveSecret() {
	secret := w.textOf(idSecretField)
	b := w.buttons[idSecretField]
	if secret == "" {
		if b != nil {
			procSetFocus.Call(b.hwnd)
		}
		return
	}
	if len(strings.TrimSpace(secret)) < config.LeastSecret {
		w.tell(fmt.Sprintf(w.view.words.SecretShort, config.LeastSecret), true)
		return
	}
	if w.settle(setup.Change(w.path, func(c *config.Config) error { return c.SaveSecret(secret) })) {
		w.setText(b, "")
		w.tell(w.view.words.SecretSaved, false)
	}
}

func (w *window) record(lParam uintptr, down bool) {
	u, ok := hid.FromScanCode(uint16(lParam>>16&0xFF), lParam>>24&1 != 0)
	if bit := hid.ModifierOf(u); bit != 0 {
		if w.recorded &^= bit; down {
			w.recorded |= bit
		}
		return
	}
	if !ok || !down {
		return
	}
	v := w.view
	key := v.recording
	v.recording, w.dirty = "", true
	if u == hid.Escape {
		return
	}
	var parts []string
	for _, m := range []struct {
		keys hid.Modifier
		name string
	}{{hid.ModCtrl, "ctrl"}, {hid.ModAlt, "alt"}, {hid.ModShift, "shift"}, {hid.ModMeta, "meta"}} {
		if w.recorded&m.keys != 0 {
			parts = append(parts, m.name)
		}
	}
	chord := config.NoHotkey
	if u != hid.Backspace && u != hid.Delete || len(parts) > 0 {
		if len(parts) == 0 && (u < hid.F1 || u > hid.F12) && (u < hid.F13 || u > hid.F20) || hid.Name(u) == "" {
			w.tell(v.words.KeyNeedsModifier, true)
			return
		}
		chord = strings.Join(append(parts, hid.Name(u)), "+")
	}
	if key == jumpKey {
		if v.editing != nil {
			v.editing.Draft.Hotkey = strings.TrimPrefix(chord, config.NoHotkey)
		}
		return
	}
	w.change(func(c *config.Config) {
		switch key {
		case "home":
			c.Server.HomeHotkey = chord
		case "pause":
			c.Server.PauseHotkey = chord
		case "lock":
			c.Server.LockHotkey = chord
		}
	})
}

func (w *window) openFile(id string, show bool) {
	v := w.view
	f, ok := v.file(id)
	if !ok {
		return
	}
	if !show && runs(f.Path) {
		show = true
		w.tell(v.words.OpensInExplorer, false)
	}
	err := error(nil)
	if show {
		err = showInExplorer(f.Path)
	} else {
		err = openAnything(f.Path)
	}
	if err != nil {
		w.tell(fmt.Sprintf(v.words.CannotOpen, err), true)
		w.app.CheckFiles()
	}
}
