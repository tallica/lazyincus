package tui

import (
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/fatih/color"
	"github.com/jesseduffield/lazycore/pkg/boxlayout"
	"github.com/tallica/lazyincus/pkg/utils"
)

const (
	dockView = "dock"
	// commandOutputDock is gui.commandOutput's value for the dock.
	commandOutputDock = "dock"
	// maxRuns bounds the running tabs, and the tabs at all.
	maxRuns = 8
)

// dock is the command dock under main: see docs/Panels.md, "The command dock".
type dock struct {
	tabs   []*dockTab
	active int
	nextID int
	// hidden leaves the dock out of the layout, its tabs and runs kept.
	hidden bool
	// replacing is the tab r is running again, gone from slot replacingAt.
	replacing   *dockTab
	replacingAt int
	// done closes at shutdown, when nothing reads the inbox any more.
	done     chan struct{}
	coalesce time.Duration
	// quitting: the program ends with the last run.
	quitting bool
}

type runState int

const (
	runRunning runState = iota
	runStopping
	runSucceeded
	runFailed
	runStopped
)

// dockSpec is how a verb shows in the dock, and the stack it holds.
type dockSpec struct {
	verb  string
	title string
	// stack names it for a message, on remote; lock is the two and its directory, "" for none.
	stack     string
	remote    string
	lock      string
	following bool
	// target and label are what stackSpec made it from, the remote filled in.
	target composeTarget
	label  string
}

// dockTab is one run. Its goroutines reach the loop through the inbox alone,
// and touch only out, notifier, proc and exited.
type dockTab struct {
	dockSpec
	id int
	// n numbers it among the open tabs titled alike.
	n       int
	args    []string
	command string
	state   runState
	// code is the exit status, signal the signal that ended it, if one did.
	code          int
	signal        string
	stopRequested bool
	started       time.Time
	ended         time.Time
	status        string
	lines         []string
	dropped       int
	failures      []string
	pane          pane
	then          func() tea.Cmd
	again         func() tea.Cmd

	out      *runOutput
	notifier *notifier
	proc     process
	// columns is how wide proc thinks its terminal is.
	columns int
	exited  chan struct{}
}

type dockOutputMsg struct{ id int }

type dockExitMsg struct {
	id       int
	err      error
	failures []daemonFailure
}

type dockKillMsg struct{ id int }

func (t *dockTab) running() bool {
	return t.state == runRunning || t.state == runStopping
}

func (m *Model) dockRuns() bool {
	return m.cfg.UserConfig.Gui.CommandOutput == commandOutputDock
}

func (m *Model) activeTab() *dockTab {
	if len(m.dock.tabs) == 0 {
		return nil
	}

	return m.dock.tabs[m.dock.active]
}

func (m *Model) tabByID(id int) *dockTab {
	for _, tab := range m.dock.tabs {
		if tab.id == id {
			return tab
		}
	}

	return nil
}

func (m *Model) runningTabs() int {
	running := 0
	for _, tab := range m.dock.tabs {
		if tab.running() {
			running++
		}
	}

	return running
}

func (m *Model) dockFocused() bool {
	view := m.currentStaticView()

	return view == dockView || view == filterView && m.filter.search && m.filter.dock
}

// composeSpec is a compose verb's tab: verb, target, and the stack's remote when it isn't the session's.
func (m *Model) composeSpec(target composeTarget, args []string) *dockSpec {
	verb := ""
	if len(args) > 0 {
		verb = args[0]
	}
	if verb == "backup" && len(args) > 1 {
		verb += " " + args[1]
	}

	return m.stackSpec(target, verb, verb+" "+target.name(), len(args) > 0 && slices.Contains(followingVerbs, args[0]))
}

func (m *Model) stackSpec(target composeTarget, verb, title string, following bool) *dockSpec {
	remote, label := target.remote, title
	if m.onSessionRemote(remote) {
		remote = m.incus.RemoteName()
	} else {
		title += "@" + remote
	}
	target.remote = remote

	spec := &dockSpec{
		verb:      verb,
		title:     title,
		stack:     m.onRemote(target.project, remote),
		remote:    remote,
		lock:      remote + "\x00" + target.dir,
		following: following,
		target:    target,
		label:     label,
	}
	if spec.following {
		spec.lock = ""
	}

	return spec
}

// dockRefusal is why spec can't start: its stack busy, or the dock full.
func (m *Model) dockRefusal(spec *dockSpec, inDock bool) string {
	for _, tab := range m.dock.tabs {
		if tab.running() && spec.lock != "" && tab.lock == spec.lock {
			return fmt.Sprintf(m.tr.StackBusy, tab.verb, spec.stack)
		}
	}

	if inDock && m.runningTabs() >= maxRuns {
		return fmt.Sprintf(m.tr.TooManyRuns, maxRuns)
	}

	return ""
}

// openTab shows spec's run as a tab; a rerun's takes the old one's place.
func (m *Model) openTab(spec *dockSpec, cmd *exec.Cmd) *dockTab {
	if len(m.dock.tabs) >= maxRuns {
		for i := len(m.dock.tabs) - 1; i >= 0; i-- {
			if !m.dock.tabs[i].running() {
				m.removeTab(i)
				break
			}
		}
	}

	m.dock.nextID++
	tab := &dockTab{
		dockSpec: *spec,
		id:       m.dock.nextID,
		args:     cmd.Args,
		command:  utils.ColoredString("+ "+strings.Join(cmd.Args, " "), color.FgBlue),
		started:  m.now(),
		status:   spec.title,
		n:        1,
	}
	for _, o := range m.dock.tabs {
		if o.title == tab.title {
			tab.n = max(tab.n, o.n+1)
		}
	}
	at := 0
	if old := m.dock.replacing; old != nil {
		at = m.dock.replacingAt
		// Under a new title, the old number could be taken.
		if old.title == tab.title {
			tab.n = old.n
		}
	}
	if tab.n > 1 {
		tab.status = fmt.Sprintf("%s #%d", spec.title, tab.n)
	}
	tab.pane.begin(false, true)
	tab.pane.rerender(tab.content(m))

	if len(m.dock.tabs) > 0 && m.dock.active >= at {
		m.dock.active++
	}
	m.dock.tabs = slices.Insert(m.dock.tabs, at, tab)
	m.selectTab(at)
	m.addStatus(appStatus{name: tab.status, waiting: true})

	return tab
}

// startRun spawns tab's command; finish runs off the loop once it has
// exited, and what it returns goes with the exit to the loop.
func (m *Model) startRun(tab *dockTab, cmd *exec.Cmd, finish func(error) []daemonFailure) tea.Cmd {
	if tab.stopRequested {
		finish(nil)
		return m.onDockExit(dockExitMsg{id: tab.id, err: errors.New("stopped before it started")})
	}

	tab.notifier = newNotifier()
	tab.columns = m.dockColumns()
	tab.out = &runOutput{nudge: tab.notifier.nudge}

	proc, err := m.spawn(cmd, tab.out, tab.columns)
	if err != nil {
		finish(nil)
		tab.failures = append(tab.failures, utils.ColoredString(err.Error(), color.FgRed))
		return m.onDockExit(dockExitMsg{id: tab.id, err: err})
	}

	tab.proc, tab.exited = proc, make(chan struct{})

	inbox, done, id, exited, out := m.inbox, m.dock.done, tab.id, tab.exited, tab.notifier
	send := func(msg tea.Msg) bool {
		select {
		case inbox <- msg:
			return true
		case <-done:
			return false
		}
	}

	go out.run(m.dock.coalesce, func() bool { return send(dockOutputMsg{id: id}) }, exited)
	go func() {
		err := proc.wait()
		close(exited)
		send(dockExitMsg{id: id, err: err, failures: finish(err)})
	}()

	return nil
}

// pull brings what the run has written since into the tab.
func (t *dockTab) pull(m *Model) {
	if t.out == nil {
		return
	}

	t.notifier.pending.Store(false)
	if lines, dropped, ok := t.out.take(); ok {
		t.lines, t.dropped = lines, dropped
		t.pane.rerender(t.content(m))
	}
}

func (t *dockTab) content(m *Model) string {
	parts := []string{t.command}
	if t.dropped > 0 {
		parts = append(parts, fmt.Sprintf(m.tr.EarlierLines, t.dropped))
	}
	parts = append(parts, t.lines...)
	parts = append(parts, t.failures...)

	return strings.Join(parts, "\n")
}

func (m *Model) onDockOutput(msg dockOutputMsg) {
	if tab := m.tabByID(msg.id); tab != nil {
		tab.pull(m)
	}
}

// onDockExit is a run's end: its status, its failures, then what the verb
// does after, as on the terminal.
func (m *Model) onDockExit(msg dockExitMsg) tea.Cmd {
	tab := m.tabByID(msg.id)
	if tab == nil || !tab.running() {
		return nil
	}

	tab.pull(m)
	tab.ended = m.now()
	m.removeStatus(tab.status)

	// What it started and left ignoring the SIGINT goes too.
	if tab.stopRequested && tab.proc != nil {
		tab.proc.signal(syscall.SIGKILL)
	}

	var exitErr *exec.ExitError
	switch {
	case tab.stopRequested:
		tab.state = runStopped
	case msg.err == nil:
		tab.state = runSucceeded
	default:
		tab.state, tab.code = runFailed, -1
		if errors.As(msg.err, &exitErr) {
			tab.code = exitErr.ExitCode()
			if status, ok := exitErr.Sys().(syscall.WaitStatus); ok && status.Signaled() {
				tab.signal = status.Signal().String()
			}
		}
	}

	cmds := []tea.Cmd{}
	if len(msg.failures) > 0 {
		messages := m.failureMessages(msg.failures, tab.remote)
		for _, message := range messages {
			tab.failures = append(tab.failures, utils.ColoredString(message, color.FgRed))
		}
		cmds = append(cmds, m.withTransientStatus(fmt.Sprintf(m.tr.RunFailedOn, tab.verb, tab.stack), 3*time.Second))

		if _, drawn := m.dims()[dockView]; !drawn {
			m.openError(strings.Join(messages, "\n\n"))
		}
	}
	tab.pane.rerender(tab.content(m))

	// With no popup to say why, a hidden dock comes back on the tab that does.
	if m.dock.hidden && tab.state == runFailed && len(msg.failures) == 0 {
		m.dock.hidden = false
		m.selectTab(slices.Index(m.dock.tabs, tab))
	}

	if tab.then != nil {
		cmds = append(cmds, tab.then())
	}

	if m.dock.quitting && m.runningTabs() == 0 {
		cmds = append(cmds, tea.Quit)
	}

	return tea.Batch(cmds...)
}

// interruptRun sends SIGINT, and SIGKILL if the run outlasts runKillAfter.
func (m *Model) interruptRun(tab *dockTab) tea.Cmd {
	if tab.state != runRunning {
		return nil
	}

	tab.state, tab.stopRequested = runStopping, true
	if tab.proc != nil {
		tab.proc.signal(syscall.SIGINT)
	}

	return m.tick(runKillAfter, dockKillMsg{id: tab.id})
}

func (m *Model) onDockKill(msg dockKillMsg) {
	if tab := m.tabByID(msg.id); tab != nil && tab.state == runStopping && tab.proc != nil {
		tab.proc.signal(syscall.SIGKILL)
	}
}

// dockStop is d: it asks before stopping a verb, kills one stopping, closes one done.
func (m *Model) dockStop() tea.Cmd {
	tab := m.activeTab()
	switch {
	case tab == nil:
	case tab.state == runRunning && tab.following:
		return m.interruptRun(tab)
	case tab.state == runRunning:
		m.openConfirmation(m.tr.Confirm, fmt.Sprintf(m.tr.ConfirmStopRun, tab.title), func() tea.Cmd {
			return m.interruptRun(tab)
		})
	case tab.state == runStopping:
		m.onDockKill(dockKillMsg{id: tab.id})
	default:
		m.removeTab(m.dock.active)
	}

	return nil
}

// dockRerun is r: it asks first, as the verb's own confirmation isn't part of the command.
func (m *Model) dockRerun() tea.Cmd {
	tab := m.activeTab()
	if tab == nil || tab.running() || tab.again == nil {
		return nil
	}

	if tab.following {
		return m.rerun(tab)
	}

	message := fmt.Sprintf(m.tr.ConfirmRerun, strings.Join(tab.args, " "), tab.target.project, tab.remote)
	m.openConfirmation(m.tr.Confirm, message, func() tea.Cmd { return m.rerun(tab) })

	return nil
}

func (m *Model) rerun(tab *dockTab) tea.Cmd {
	// Checked first, so a refusal keeps the tab; a fresh spec, as the session may have moved.
	spec := m.stackSpec(tab.target, tab.verb, tab.label, tab.following)
	if refusal := m.dockRefusal(spec, m.dockRuns()); refusal != "" {
		m.openError(refusal)
		return nil
	}

	if i := slices.Index(m.dock.tabs, tab); i >= 0 {
		m.removeTab(i)
		m.dock.replacing, m.dock.replacingAt = tab, i
	}

	cmd := tab.again()
	m.dock.replacing = nil
	m.focusDock()

	return cmd
}

// copyRun is y: all the tab holds, uncut and without its colours.
func (m *Model) copyRun() tea.Cmd {
	tab := m.activeTab()
	if tab == nil {
		return nil
	}

	return m.copyNamed(fmt.Sprintf(m.tr.OutputOf, tab.status), utils.Decolorise(tab.content(m))+"\n")
}

// removeTab drops a finished tab; the dock, and its focus, go with the last.
func (m *Model) removeTab(i int) {
	m.endDockSearch()

	m.dock.tabs = slices.Delete(m.dock.tabs, i, i+1)
	if m.dock.active > i || m.dock.active >= len(m.dock.tabs) {
		m.dock.active = max(m.dock.active-1, 0)
	}

	if len(m.dock.tabs) == 0 {
		m.focus = slices.DeleteFunc(m.focus, func(view string) bool { return view == dockView })
	}
}

// selectTab shows tab i; a search of the one before ends.
func (m *Model) selectTab(i int) {
	if i != m.dock.active {
		m.endDockSearch()
	}

	m.dock.active = i
}

func (m *Model) cycleTab(step int) {
	if len(m.dock.tabs) > 0 {
		m.selectTab(wrap(m.dock.active+step, len(m.dock.tabs)))
	}
}

func (m *Model) endDockSearch() {
	if tab := m.activeTab(); tab != nil {
		tab.pane.clearSearch()
	}

	if m.filter.search && m.filter.dock {
		m.clearFilter()
		m.focus = slices.DeleteFunc(m.focus, func(view string) bool { return view == filterView })
	}
}

func (m *Model) focusDock() {
	if len(m.dock.tabs) > 0 {
		m.setDockHidden(false)
		m.focusView(dockView)
	}
}

// focusDockKey is t outside the dock: focusing it would dismiss an open popup.
func (m *Model) focusDockKey() {
	if len(m.popups) == 0 {
		m.focusDock()
	}
}

// openDockSwitcher is T: the tabs in a menu that filters as you type.
func (m *Model) openDockSwitcher() {
	if len(m.popups) > 0 || m.currentView() == filterView {
		return
	}

	m.takeFilterPrompt()

	items := make([]*menuItem, len(m.dock.tabs))
	for i, tab := range m.dock.tabs {
		name, id := m.stripLabel(i), tab.id
		items[i] = &menuItem{
			labelColumns: []string{m.dockStatus(tab), utils.ColoredString(name, color.FgCyan), strings.Join(tab.args[1:], " ")},
			filterText:   tab.nameAndArgs(name),
			onPress: func(m *Model) tea.Cmd {
				m.goToTab(id, name)
				return nil
			},
		}
	}

	m.openMenu(menuOptions{
		title:      m.tr.DockTitle,
		prompt:     m.tr.DockSwitcherPrompt,
		items:      items,
		selected:   m.dock.active,
		hideCancel: true,
		keepsOrder: true,
	})
}

// nameAndArgs is what a filter finds a tab by: not the binary, which every tab has.
func (t *dockTab) nameAndArgs(name string) string {
	return name + " " + strings.Join(t.args[1:], " ")
}

// goToTab shows and focuses the tab, unless it has gone since it was listed.
func (m *Model) goToTab(id int, name string) bool {
	i := slices.IndexFunc(m.dock.tabs, func(t *dockTab) bool { return t.id == id })
	if i < 0 {
		m.openError(fmt.Sprintf(m.tr.PaletteItemGone, name))
		return false
	}

	m.selectTab(i)
	m.focusDock()

	return true
}

// setDockHidden is a key's hide or show, remembered; a failure's comeback isn't.
func (m *Model) setDockHidden(hidden bool) {
	if m.dock.hidden == hidden {
		return
	}

	m.dock.hidden = hidden
	if err := m.cfg.SetDockHidden(hidden); err != nil {
		m.incus.Log.Warn().Err(err).Send()
	}
}

func (m *Model) hideDock() {
	m.setDockHidden(true)
	m.endDockSearch()
	m.returnFocus()
}

func (m *Model) scrollDock(direction int) {
	tab := m.activeTab()
	if tab == nil {
		return
	}

	step := m.cfg.UserConfig.Gui.ScrollHeight
	if direction < 0 {
		tab.pane.scrollUp(step)
		return
	}

	tab.pane.scrollDown(step, tab.pane.height, m.cfg.UserConfig.Gui.ScrollPastBottom)
	// Back at the bottom, the tab follows new output again.
	tab.pane.autoscroll = tab.pane.oy+tab.pane.height >= len(tab.pane.lines)
}

func (m *Model) scrollDockSideways(direction int) {
	if tab := m.activeTab(); tab != nil {
		if direction < 0 {
			tab.pane.scrollLeft(m.cfg.UserConfig.Gui.ScrollHeight)
		} else {
			tab.pane.scrollRight(m.cfg.UserConfig.Gui.ScrollHeight)
		}
	}
}

func (m *Model) dockBindings() []*binding {
	onTab := func(f func(*pane)) func(*Model) tea.Cmd {
		return do(func(m *Model) {
			if tab := m.activeTab(); tab != nil {
				f(&tab.pane)
			}
		})
	}
	scroll := func(direction int) func(*Model) tea.Cmd {
		return do(func(m *Model) { m.scrollDock(direction) })
	}
	sideways := func(direction int) func(*Model) tea.Cmd {
		return do(func(m *Model) { m.scrollDockSideways(direction) })
	}

	bindings := []*binding{
		{view: dockView, key: "esc", description: m.tr.Return, noSelection: true, handler: do((*Model).returnFocus)},
		{view: dockView, key: "d", description: m.tr.StopOrCloseRun, noSelection: true, handler: (*Model).dockStop},
		{view: dockView, key: "y", description: m.tr.CopyOutput, noSelection: true, handler: (*Model).copyRun},
		{view: dockView, key: "[", description: m.tr.PreviousRun, noSelection: true, handler: do(func(m *Model) { m.cycleTab(-1) })},
		{view: dockView, key: "]", description: m.tr.NextRun, noSelection: true, handler: do(func(m *Model) { m.cycleTab(1) })},
		{view: dockView, key: "/", description: m.tr.LcSearch, noSelection: true, handler: do((*Model).openSearch)},
		{view: dockView, key: "t", description: m.tr.HideCommandDock, noSelection: true, handler: do((*Model).hideDock)},
		{view: dockView, key: "home", handler: onTab(func(p *pane) { p.autoscroll, p.ox, p.oy = false, 0, 0 })},
		{view: dockView, key: "end", handler: onTab(func(p *pane) { p.autoscroll = true })},
	}

	if tab := m.activeTab(); tab != nil && !tab.running() {
		bindings = append(bindings, &binding{
			view: dockView, key: "r", description: m.tr.RerunCommand, noSelection: true,
			mutates: !tab.following, handler: (*Model).dockRerun,
		})
	}

	for _, key := range []string{"k", "up", "pgup", "ctrl+u"} {
		bindings = append(bindings, &binding{view: dockView, key: key, handler: scroll(-1)})
	}
	for _, key := range []string{"j", "down", "pgdown", "ctrl+d"} {
		bindings = append(bindings, &binding{view: dockView, key: key, handler: scroll(1)})
	}
	for _, key := range []string{"h", "left"} {
		bindings = append(bindings, &binding{view: dockView, key: key, handler: sideways(-1)})
	}
	for _, key := range []string{"l", "right"} {
		bindings = append(bindings, &binding{view: dockView, key: key, handler: sideways(1)})
	}

	if len(m.dock.tabs) > 0 {
		bindings = append(bindings, &binding{key: "T", description: m.tr.SwitchCommand, noSelection: true, handler: do((*Model).openDockSwitcher)})
	}

	// Not in the dock, where t hides it and x would list both.
	if len(m.dock.tabs) > 0 && !m.dockFocused() {
		description := m.tr.FocusDock
		if m.dock.hidden {
			description = m.tr.ShowCommandDock
		}
		bindings = append(bindings, &binding{key: "t", description: description, noSelection: true, handler: do((*Model).focusDockKey)})
	}

	return bindings
}

// quitWhileRunning asks how to quit with runs going, whatever confirmOnQuit says.
func (m *Model) quitWhileRunning() {
	m.openMenu(menuOptions{
		title: m.tr.QuitWhileRunning,
		items: []*menuItem{
			{label: m.tr.QuitWait, onPress: func(m *Model) tea.Cmd { return m.quitAfterRuns(false) }},
			{label: m.tr.QuitInterrupt, onPress: func(m *Model) tea.Cmd { return m.quitAfterRuns(true) }},
		},
	})
}

// quitAfterRuns quits once the runs have ended, interrupting them all, or only those that never end on their own.
func (m *Model) quitAfterRuns(interrupt bool) tea.Cmd {
	m.dock.quitting = true
	m.addStatus(appStatus{name: m.tr.WaitingToQuit, waiting: true})

	cmds := []tea.Cmd{m.spin()}
	for _, tab := range m.dock.tabs {
		if interrupt || tab.following {
			cmds = append(cmds, m.interruptRun(tab))
		}
	}

	if m.runningTabs() == 0 {
		return tea.Quit
	}

	return tea.Batch(cmds...)
}

// stopRuns ends what is still running once the program has: SIGINT to each
// group, then SIGKILL once each has exited or runKillAfter has passed.
func (m *Model) stopRuns() {
	close(m.dock.done)

	var running []*dockTab
	for _, tab := range m.dock.tabs {
		if tab.proc == nil {
			continue
		}

		select {
		case <-tab.exited:
		default:
			tab.proc.signal(syscall.SIGINT)
			running = append(running, tab)
		}
	}

	expired := make(chan struct{})
	timer := time.AfterFunc(runKillAfter, func() { close(expired) })
	defer timer.Stop()

	for _, tab := range running {
		select {
		case <-tab.exited:
		case <-expired:
		}
	}

	for _, tab := range running {
		tab.proc.signal(syscall.SIGKILL)
	}
}

// mainChildren split main's column with the dock: see docs/Panels.md, "The command dock".
func (m *Model) mainChildren(_, height int) []*boxlayout.Box {
	main := &boxlayout.Box{Window: mainView, Weight: 1}

	switch {
	case m.screenMode == screenFull && m.dockFocused():
		return []*boxlayout.Box{{Window: dockView, Weight: 1}}
	case m.screenMode == screenFull || height < 8:
		return []*boxlayout.Box{main}
	case height < 11:
		return []*boxlayout.Box{main, {Window: dockView, Size: 3}}
	}

	rows := min(max(height/3, 5), 15)
	if m.dockFocused() {
		rows = max(height*2/3, rows)
	}

	return []*boxlayout.Box{main, {Window: dockView, Size: rows}}
}

// dockColumns is the width a run draws to, the dock's inside; 80 while it isn't drawn.
func (m *Model) dockColumns() int {
	if d, ok := m.dims()[dockView]; ok {
		w, _ := size(d)
		return max(w-2, 1)
	}

	return 80
}

func (m *Model) fitDock() {
	tab := m.activeTab()
	d, ok := m.dims()[dockView]
	if tab == nil || !ok {
		return
	}

	columns := m.dockColumns()
	for _, t := range m.dock.tabs {
		if t.proc != nil && t.running() && t.columns != columns {
			t.columns = columns
			t.proc.resize(columns)
		}
	}

	w, h := size(d)
	tab.pane.fit(w-2, h-2)
	// follow only moves down: a tab written to before it had a height would stay scrolled.
	if tab.pane.autoscroll {
		tab.pane.oy = max(len(tab.pane.lines)-tab.pane.height, 0)
	}
}

func (m *Model) dockSubtitle(tab *dockTab) string {
	switch tab.state {
	case runRunning:
		return fmt.Sprintf(m.tr.RunRunning, elapsed(m.now().Sub(tab.started)))
	case runStopping:
		return m.tr.RunStopping
	case runSucceeded:
		return "✓ " + elapsed(tab.ended.Sub(tab.started))
	case runStopped:
		if tab.following {
			return m.tr.FollowStopped
		}

		return m.tr.RunStopped
	case runFailed:
	}

	switch {
	case tab.signal != "":
		return "✗ " + tab.signal
	case tab.code < 0:
		return m.tr.RunNotStarted
	}

	return fmt.Sprintf(m.tr.RunExit, tab.code)
}

// dockStatus is the subtitle in the colours of W's statuses.
func (m *Model) dockStatus(tab *dockTab) string {
	status := m.dockSubtitle(tab)
	switch {
	case tab.state == runRunning || tab.state == runStopping:
		return utils.ColoredString("● "+status, color.FgYellow)
	case tab.state == runSucceeded || tab.state == runStopped && tab.following:
		return utils.ColoredString(status, color.FgGreen)
	}

	return utils.ColoredString(status, color.FgRed)
}

// elapsed is m:ss, or h:mm:ss from an hour.
func elapsed(d time.Duration) string {
	s := int(d.Round(time.Second) / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}

	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// dockStrip fits the labels left of the subtitle: the active one whole,
// the others cut or dropped from the far side. first is the first shown.
func (m *Model) dockStrip(width int) (labels []string, first int) {
	room := width - 4
	if sw := ansi.StringWidth(dockSubtitleText(m.dockSubtitle(m.activeTab()))); width-6-sw >= 0 {
		room = width - 9 - sw
	}

	all := make([]string, len(m.dock.tabs))
	for i := range m.dock.tabs {
		all[i] = m.stripLabel(i)
	}

	return fitStrip(all, m.dock.active, room)
}

// stripLabel is tab i's title, numbered when another tab has the same.
func (m *Model) stripLabel(i int) string {
	tab := m.dock.tabs[i]
	same := func(o *dockTab) bool { return o != tab && o.title == tab.title }
	if slices.ContainsFunc(m.dock.tabs, same) {
		return fmt.Sprintf("%s #%d", tab.title, tab.n)
	}

	return tab.title
}

func dockSubtitleText(subtitle string) string {
	return " " + subtitle + " "
}

func fitStrip(titles []string, active, room int) ([]string, int) {
	if ansi.StringWidth(strings.Join(titles, " - ")) <= room {
		return titles, 0
	}

	first, last := active, active
	shown := map[int]string{active: utils.Truncate(titles[active], room)}
	used := ansi.StringWidth(shown[active])

	for step := 1; first > 0 || last < len(titles)-1; step++ {
		for _, i := range []int{active + step, active - step} {
			if i < 0 || i >= len(titles) || (i != first-1 && i != last+1) {
				continue
			}

			need := ansi.StringWidth(titles[i]) + 3
			if used+need > room {
				// A cut needs a letter beside its ellipsis.
				if rest := room - used - 3; rest >= 2 {
					shown[i] = utils.Truncate(titles[i], rest)
					first, last = min(first, i), max(last, i)
				}

				return stripRange(shown, first, last), first
			}

			shown[i], used = titles[i], used+need
			first, last = min(first, i), max(last, i)
		}
	}

	return stripRange(shown, first, last), first
}

func stripRange(shown map[int]string, first, last int) []string {
	titles := make([]string, 0, last-first+1)
	for i := first; i <= last; i++ {
		titles = append(titles, shown[i])
	}

	return titles
}

func (m *Model) dockFrame(d boxlayout.Dimensions) string {
	w, h := size(d)
	tab := m.activeTab()
	titles, first := m.dockStrip(w)

	spec := frameSpec{
		subtitle: dockSubtitleText(m.dockSubtitle(tab)),
		tabs:     titles,
		tab:      m.dock.active - first,
		body:     tab.pane.visible(h - 2),
		focused:  m.currentView() == dockView,
		colour:   remoteColour(m.cfg.UserConfig, m.incus.RemoteName()),
		total:    len(tab.pane.lines),
		origin:   tab.pane.oy,
	}

	return m.theme.frame(spec, w, h)
}

func (m *Model) clickDock(at mouseAt, d boxlayout.Dimensions) {
	if at.y == d.Y0 {
		w, _ := size(d)
		titles, first := m.dockStrip(w)
		if tab := clickedTab("", titles, at.x-d.X0); tab >= 0 {
			m.selectTab(first + tab)
		}
	}

	if m.currentView() != dockView {
		m.focusView(dockView)
	}
}
