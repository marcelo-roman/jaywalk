package gui

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unsafe"

	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"github.com/marcelo-roman/jaywalk/internal/menu"
	"github.com/marcelo-roman/jaywalk/internal/reach"
	"github.com/marcelo-roman/jaywalk/internal/setup"
)

func (w *window) context(from uintptr, x, y int32) {
	v := w.view
	if v.busy() {
		return
	}
	_, id := w.buttonOf(from)
	if x == -1 && y == -1 {
		id = v.focus
		b := w.buttons[id]
		if b == nil {
			return
		}
		x, y = w.onScreen(b.box.X+b.box.W/2, b.box.Y+b.box.H/2)
	}
	var items []menu.Item
	if screen, ok := strings.CutPrefix(id, idScreen); ok {
		v.chosen = screen
		w.render()
		items = w.menuOf(screen)
	} else if from == w.hwnd && v.page == screensPage {
		items = w.menuOfDesk()
	}
	w.pop(x, y, items)
}

func (w *window) onScreen(x, y int) (int32, int32) {
	p := point{int32(x), int32(y)}
	procClientToScreen.Call(w.hwnd, uintptr(unsafe.Pointer(&p)))
	return p.X, p.Y
}

func (w *window) pop(x, y int32, items []menu.Item) {
	if len(items) == 0 {
		return
	}
	w.modal = true
	do := menu.Show(w.hwnd, x, y, items)
	w.modal, w.dirty = false, true
	if do != nil {
		do()
	}
}

func (w *window) menuOfDesk() []menu.Item {
	v, words := w.view, w.view.words
	press := func(label, id string) menu.Item {
		return menu.Item{Label: label, Do: func() { w.activate(id) }}
	}
	toPage := func(p page) menu.Item { return press(v.pageName(p), fmt.Sprint(idPages, int(p))) }
	var items []menu.Item
	if v.state.Server && v.status.Link == Linked {
		items = append(items, press(words.AddMachine, idAdd), menu.Line)
	}
	if v.status.Link != NotRunning {
		label := words.Pause
		if v.status.Paused {
			label = words.Resume
		}
		items = append(items, press(label, idPause))
	}
	if v.state.Server && v.status.Link == Linked {
		lock := press(words.LockAll, idLockAll)
		lock.Off = len(v.status.Machines) == 0
		items = append(items, lock)
	}
	if state := v.status.Administrator; state != NeverAsks {
		allow := press(words.ControlAdministrator, idAdministrator)
		allow.Checked, allow.Off = state == Allowed, state == Allowed
		items = append(items, allow)
	}
	clipboard := press(words.Clipboard, idClipboard)
	clipboard.Checked = v.state.Clipboard
	return append(items, menu.Line, clipboard, press(words.ReceivedFiles, idOpenFiles), menu.Line,
		press(words.SeeTour, idTour), toPage(diagnosisPage), toPage(connectionPage), toPage(settingsPage), toPage(privacyPage), toPage(aboutPage), menu.Line,
		press(words.ReportProblem, idReport), press(words.StarIt, idStar))
}

func (w *window) menuOf(screen string) []menu.Item {
	v, words := w.view, w.view.words
	t := v.tile(screen)
	if t == nil {
		return nil
	}
	machine, mine, apart, online := v.machineOf(screen), v.mine(*t), t.Apart, t.Online
	linked := v.status.Link == Linked
	var items []menu.Item
	switch {
	case t.Server:
		items = append(items, menu.Item{Label: words.UseItsInput, Checked: true, Do: func() {}})
	case v.state.Server || mine:
		items = append(items, menu.Item{Label: words.UseItsInput, Off: !online || !linked, Do: func() { w.app.Lead(machine) }})
	}
	items = append(items, menu.Line)
	if v.visits(*t) {
		label := words.TakeMouse
		if mine {
			label = words.BringMouse
		}
		items = append(items, menu.Item{Label: label, Do: func() { w.app.Visit(screen) }})
	}
	if v.takesFiles(*t) {
		items = append(items, menu.Item{Label: words.SendFiles, Do: func() { w.sendTo(machine) }})
	}
	items = append(items, menu.Line)
	if v.state.Server {
		items = append(items, w.arranging(screen, mine, apart)...)
	}
	if !mine && (v.state.Server || t.Server) {
		way := func(label string, how reach.Way) menu.Item {
			return menu.Item{Label: label, Do: func() { w.reach(machine, how) }}
		}
		items = append(items, menu.Item{Label: words.Shortcuts, Items: []menu.Item{
			way(words.RemoteDesktop, reach.Desktop), way(words.SharedFolders, reach.Folders), way(words.Terminal, reach.Terminal),
			menu.Line, way(words.WakeUp, reach.Wake),
		}})
	}
	if v.state.Server {
		items = append(items, menu.Item{Label: words.LockIt, Off: !online && !mine, Do: func() { w.app.Lock(machine) }})
	}
	if v.state.Server && !mine {
		items = append(items, menu.Line, menu.Item{Label: words.Remove, Do: func() {
			v.chosen = screen
			w.activate(idRemove)
		}})
	}
	return items
}

func (w *window) arranging(screen string, mine, apart bool) []menu.Item {
	v, words := w.view, w.view.words
	items := []menu.Item{
		{Label: words.Rename, Do: func() { w.properties(screen, true) }},
		{Label: words.Properties, Main: true, Do: func() { w.properties(screen, false) }}, menu.Line,
	}
	if mine {
		return items
	}
	move := func(label string, dx, dy int32) menu.Item {
		return menu.Item{Label: label, Do: func() {
			if v.step(screen, dx, dy) {
				w.saveDesk()
			}
		}}
	}
	toggle := words.SwitchOff
	if apart {
		toggle = words.SwitchOn
	}
	return append([]menu.Item{
		{Label: words.Move, Off: apart, Items: []menu.Item{
			move(words.ToLeft, -1, 0), move(words.ToRight, 1, 0), move(words.ToTop, 0, -1), move(words.ToBottom, 0, 1),
		}},
		{Label: toggle, Do: func() { w.switchScreen(screen, !apart) }},
	}, items...)
}

func (w *window) switchScreen(screen string, off bool) {
	if w.view.switchOff(screen, off) {
		w.saveDesk()
	}
}

func (w *window) sendTo(machine string) {
	if paths := w.pick(false); len(paths) > 0 {
		w.app.SendFiles(machine, paths)
	}
}

func (w *window) reach(machine string, way reach.Way) {
	v := w.view
	name := v.labelOf(machine)
	switch err := w.app.Reach(machine, way); {
	case err == nil && way == reach.Wake:
		w.tell(fmt.Sprintf(v.words.WakeSent, name), false)
	case err == nil:
	case errors.Is(err, reach.ErrAddress):
		w.tell(fmt.Sprintf(v.words.NoAddressOf, name), true)
	case errors.Is(err, reach.ErrHardware):
		w.tell(fmt.Sprintf(v.words.NoHardwareOf, name), true)
	default:
		w.tell(fmt.Sprintf(v.words.CannotOpen, err), true)
	}
}

func (w *window) properties(screen string, rename bool) {
	w.forget(idNameField, idReachField, idRemapField)
	if !w.view.edit(screen) {
		return
	}
	w.wants, w.dirty = "", true
	if rename {
		w.wants = idNameField
	}
}

func (w *window) forget(ids ...string) {
	for _, id := range ids {
		if b := w.buttons[id]; b != nil {
			delete(w.buttons, id)
			procDestroyWindow.Call(b.hwnd)
		}
	}
	w.order = nil
}

func (w *window) keep() {
	e := w.view.editing
	if e == nil {
		return
	}
	if w.buttons[idNameField] != nil {
		e.Draft.Label = config.Label(w.textOf(idNameField))
	}
	if w.buttons[idReachField] != nil {
		e.Draft.Address = w.textOf(idReachField)
	}
	if w.buttons[idRemapField] != nil {
		e.Draft.Remap = strings.TrimSpace(w.textOf(idRemapField))
	}
}

func (w *window) alter(what string, option int) bool {
	e := w.view.editing
	if e == nil {
		return false
	}
	switch what {
	case idTab:
		w.keep()
		e.Tab = option
	case idPointer:
		e.Draft.Pointer = chosenSpeed(option)
	case idWheel:
		e.Draft.Wheel = chosenSpeed(option)
	case idTyping:
		e.Draft.Keyboard = map[bool]string{true: config.KeyboardPhysical}[option == 1]
	case idSwap:
		e.Draft.Swap = swaps[option]
	default:
		return false
	}
	return true
}

func remapProblem(words *i18n.Words, err error) string {
	if unknown := (*config.UnknownKeyError)(nil); errors.As(err, &unknown) {
		return fmt.Sprintf(words.RemapUnknown, unknown.Name)
	}
	return words.RemapInvalid
}

func (w *window) saveProperties() {
	v := w.view
	w.keep()
	e := v.editing
	if e == nil {
		return
	}
	if e.Draft.Address != "" && !reach.Usable(e.Draft.Address) {
		w.tell(v.words.AddressInvalid, true)
		e.Tab, w.wants = generalTab, idReachField
		return
	}
	if _, err := config.ParseRemap(e.Draft.Remap); err != nil {
		w.tell(remapProblem(v.words, err), true)
		e.Tab, w.wants = keyboardTab, idRemapField
		return
	}
	v.editing = nil
	saved := w.settle(setup.Adjust(w.path, e.Machine, func(m *config.Machine) {
		last, hardware := m.Last, m.Hardware
		*m = e.Draft
		m.Last, m.Hardware = last, hardware
	}))
	if saved {
		w.tell(v.words.Saved, false)
	}
}

func (w *window) pickLayout() {
	v, b := w.view, w.buttons[idLayout]
	if b == nil {
		return
	}
	use := func(id string) func() {
		return func() { w.change(func(c *config.Config) { c.Server.KeyboardLayout = id }) }
	}
	items := []menu.Item{{Label: v.words.Automatic, Checked: v.state.Layout == "", Do: use("")}, menu.Line}
	for _, k := range v.facts.Keyboards {
		items = append(items, menu.Item{Label: k.Name, Checked: strings.EqualFold(k.ID, v.state.Layout), Do: use(k.ID)})
	}
	x, y := w.onScreen(b.box.X, b.box.bottom())
	w.pop(x, y, items)
}

func (w *window) answerLead(yes bool) {
	switch phase := w.view.status.Leading.Phase; {
	case phase != LeadAsked:
		w.app.DismissLead()
	case !yes || time.Since(w.askedAt) > thinkFor:
		w.app.AnswerLead(yes)
	}
}

func (w *window) tellLeading(before LeadPhase) {
	v := w.view
	now := v.status.Leading.Phase
	if now == before {
		return
	}
	if now == LeadAsked {
		w.askedAt = time.Now()
		return
	}
	if text, bad := v.leadNote(); text != "" {
		w.tell(text, bad)
		w.app.DismissLead()
		w.reload()
	}
}
