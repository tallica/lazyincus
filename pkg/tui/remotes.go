package tui

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/tallica/lazyincus/pkg/commands"
	"github.com/tallica/lazyincus/pkg/presentation"
	"github.com/tallica/lazyincus/pkg/utils"
)

// remoteRetryInterval is how long a remote that failed to connect is left
// before the next attempt: connecting can take connectTimeout.
const remoteRetryInterval = 30 * time.Second

// errConnecting is a remote whose connection is still being made, off to
// one side, so that nothing waits out connectTimeout for it.
var errConnecting = errors.New("connecting")

// remoteCommands caches connections to remotes other than the session's
// initial one so switching back and forth doesn't redial.
type remoteCommands struct {
	mutex      sync.Mutex
	commands   map[string]*commands.IncusCommand
	failures   map[string]remoteFailure
	connecting map[string]bool

	// connect, known, names and list are the CLI config's; tests stand in a
	// second daemon here.
	connect func(name string) (*commands.IncusCommand, error)
	known   func(name string) bool
	names   func() []string
	list    func() []*commands.Remote
}

type remoteFailure struct {
	err error
	at  time.Time
}

// stackRemote is the remote a stack is on, the session's when it names none.
func (m *Model) stackRemote(stack *commands.ComposeStack) string {
	if stack.Remote == "" {
		return m.incus.RemoteName()
	}

	return stack.Remote
}

// publishHostFor is where the ports of an instance on remote are reached,
// empty while that remote isn't connected.
func (m *Model) publishHostFor(remote string) string {
	if m.onSessionRemote(remote) {
		return m.incus.PublishHost()
	}

	m.remotes.mutex.Lock()
	defer m.remotes.mutex.Unlock()

	if command, ok := m.remotes.commands[remote]; ok {
		return command.PublishHost()
	}

	return ""
}

// get is remote's command, or errConnecting while a connection is made
// in the background, or the last failure until remoteRetryInterval has
// passed. It never waits on the network.
func (r *remoteCommands) get(remote string) (*commands.IncusCommand, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if command, ok := r.commands[remote]; ok {
		return command, nil
	}

	if r.connecting[remote] {
		return nil, errConnecting
	}

	if failure, ok := r.failures[remote]; ok && time.Since(failure.at) < remoteRetryInterval {
		return nil, failure.err
	}

	if r.connecting == nil {
		r.connecting = map[string]bool{}
	}

	r.connecting[remote] = true

	go func() {
		command, err := r.connect(remote)
		r.store(remote, command, err)
	}()

	return nil, errConnecting
}

// connectNow is get waiting for the connection, and trying a remote that
// failed recently anyway: for someone who asked for that remote by name.
func (r *remoteCommands) connectNow(remote string) (*commands.IncusCommand, error) {
	r.mutex.Lock()
	command, ok := r.commands[remote]
	r.mutex.Unlock()

	if ok {
		return command, nil
	}

	command, err := r.connect(remote)
	r.store(remote, command, err)

	return command, err
}

func (r *remoteCommands) store(remote string, command *commands.IncusCommand, err error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	delete(r.connecting, remote)

	if err != nil {
		if r.failures == nil {
			r.failures = map[string]remoteFailure{}
		}

		r.failures[remote] = remoteFailure{err: err, at: time.Now()}

		return
	}

	if r.commands == nil {
		r.commands = map[string]*commands.IncusCommand{}
	}

	delete(r.failures, remote)
	r.commands[remote] = command
}

func (m *Model) newRemotes(p *panel) list[*commands.Remote] {
	return list[*commands.Remote]{
		panel: p,
		key:   func(r *commands.Remote) string { return r.Name },
		version: func(r *commands.Remote) string {
			st := m.remoteStatus(r)
			return fmt.Sprint(r.Addr, r.AuthType, r.Default, st)
		},
	}
}

func (m *Model) remoteStatus(r *commands.Remote) presentation.RemoteStatus {
	active := r.Name == m.incus.RemoteName() && m.switchingRemote == ""
	project := m.incus.ProjectName()
	if m.incus.IsAllProjects() {
		project = m.tr.AllProjects
	}

	failure := ""
	if r.Name == m.failedRemote {
		failure = m.failedRemoteErr.Error()
	}

	return presentation.RemoteStatus{
		Failure:     failure,
		Active:      active,
		Connected:   active && m.incus.IsConnected(),
		Connecting:  r.Name == m.switchingRemote,
		Version:     m.incus.ServerVersion(),
		SupportsOCI: m.incus.SupportsOCI(),
		Project:     project,
		ReadOnly:    m.isReadOnly(r.Name),
	}
}

// remoteStreamKey leaves out the connection's state and the project scope, so
// neither costs Monitor its lines or Top the sample it rates against.
func (m *Model) remoteStreamKey() string {
	r := m.remoteList.selected()
	if r == nil {
		return ""
	}

	st := m.remoteStatus(r)

	return fmt.Sprint(r.Name, "\x00", st.Active, st.Connecting, st.Failure)
}

func (m *Model) fetchRemotes() fetch {
	ticket := m.refreshes.remotes.issue()
	listRemotes := m.remotes.list

	return func() (func(), error) {
		remotes := listRemotes()

		return func() {
			if m.refreshes.remotes.admit(ticket) {
				m.setRemotes(remotes)
			}
		}, nil
	}
}

func (m *Model) setRemotes(remotes []*commands.Remote) {
	m.refill(m.remoteList.panel, m.remoteList.keyOf, func() [][]string {
		m.remoteList.items = remotes

		return m.remoteCells()
	})

	selected := m.remoteList.selected()
	if onFailed := selected != nil && selected.Name == m.failedRemote; m.switchingRemote == "" && !onFailed {
		m.selectRemoteRow(m.incus.RemoteName())
	}
}

func (m *Model) rerenderRemotes() {
	if len(m.remoteList.items) == 0 {
		return
	}

	m.refill(m.remoteList.panel, m.remoteList.keyOf, m.remoteCells)
}

func (m *Model) remoteShape() (showReadOnly, showAddr bool) {
	for _, r := range m.remoteList.items {
		if m.isReadOnly(r.Name) {
			showReadOnly = true
		}
		if r.Addr != "" {
			showAddr = true
		}
	}

	return showReadOnly, showAddr
}

func (m *Model) remoteCells() [][]string {
	showReadOnly, showAddr := m.remoteShape()
	active := m.incus.RemoteName()

	cells := make([][]string, len(m.remoteList.items))
	for i, r := range m.remoteList.items {
		cells[i] = presentation.GetRemoteDisplayStrings(
			r, r.Name == active, m.isReadOnly(r.Name), showReadOnly, showAddr, m.tr,
		)
	}

	return cells
}

func (m *Model) remoteFlex() []utils.FlexColumn {
	showReadOnly, showAddr := m.remoteShape()
	var flex []utils.FlexColumn
	if showAddr {
		addrCol := 1
		if showReadOnly {
			addrCol = 2
		}
		flex = append(flex, utils.FlexColumn{Index: addrCol, MinWidth: presentation.MinRemoteAddrWidth})
	}
	flex = append(flex, utils.FlexColumn{Index: presentation.RemoteNameColumn, MinWidth: presentation.MinRemoteNameWidth})

	return flex
}

func (m *Model) remoteMainTabs() []mainTab {
	wrap := m.cfg.UserConfig.Gui.WrapMainPanel

	return []mainTab{
		{key: "info", title: m.tr.InfoTitle, task: m.remoteInfoTask, wrap: wrap},
		{key: "top", title: m.tr.TopTitle, task: m.remoteTopTask, itemKey: m.remoteStreamKey},
		{key: "monitor", title: m.tr.MonitorTitle, task: m.remoteMonitorTask, itemKey: m.remoteStreamKey, wrap: wrap, autoscroll: true},
		{key: "storage", title: m.tr.StoragePoolsTitle, task: m.remoteStorageTask, itemKey: m.remoteStreamKey},
	}
}

// mainArrow is what the arrows (and h/l) do in main: scroll it sideways,
// unless main was entered from Remotes - then they walk that panel's tabs
// instead, left off Info returning to the Remotes list and right stopping at
// the last tab.
func (m *Model) mainArrow(step int) {
	if m.mainParent != remotesView {
		if step < 0 {
			m.main.scrollLeft(m.cfg.UserConfig.Gui.ScrollHeight)
		} else {
			m.main.scrollRight(m.cfg.UserConfig.Gui.ScrollHeight)
		}
		return
	}

	p := m.panelNamed(remotesView)
	switch {
	case step < 0 && p.mainTab <= 0:
		m.exitMain()
	case step > 0 && p.mainTab >= len(p.mainTabs())-1:
		return
	default:
		m.cycleMainTab(p, step)
	}
}

func (m *Model) remoteInfoTask() mainTaskFunc {
	r := m.remoteList.selected()
	var copyRemote *commands.Remote
	var st presentation.RemoteStatus
	if r != nil {
		copied := *r
		if copied.Addr == "" && r.Name == m.incus.RemoteName() {
			copied.Addr = m.incus.RemoteURL()
		}
		copyRemote = &copied
		st = m.remoteStatus(r)
	}
	tr := m.tr

	return renderString(func() string { return presentation.RemoteInfo(copyRemote, st, tr) })
}

// selectRemoteRow puts the Remotes cursor on name without firing followRemote.
func (m *Model) selectRemoteRow(name string) {
	p := m.remoteList.panel
	if p == nil {
		return
	}

	row := slices.IndexFunc(p.shown, func(item int) bool { return m.remoteList.items[item].Name == name })
	if row >= 0 {
		p.selectRow(row, m.listRows(p))
		m.followedRemote = name
		return
	}

	if selected := m.remoteList.selected(); selected != nil {
		m.followedRemote = selected.Name
	}
}

// remoteSettleDelay is how long the Remotes cursor rests on a row before the
// session follows, so passing a remote doesn't reload every panel.
const remoteSettleDelay = 300 * time.Millisecond

// remoteSettledMsg is stale once the cursor moves on or another switch starts.
type remoteSettledMsg struct {
	name string
	seq  uint64
}

// followRemote switches the session once the Remotes cursor settles on another row.
func (m *Model) followRemote() {
	if m.currentView() == filterView && m.filter.panel == remotesView {
		return
	}

	selected := m.remoteList.selected()
	if selected == nil || selected.Name == m.followedRemote {
		return
	}

	m.followedRemote = selected.Name
	// A switch under way would bring the cursor back when it lands.
	m.cancelRemoteSwitch()
	if selected.Name == m.incus.RemoteName() {
		return
	}

	m.switchingRemote = selected.Name
	m.queue(m.tick(remoteSettleDelay, remoteSettledMsg{selected.Name, m.remoteSwitchSeq}))
}

func (m *Model) onRemoteSettled(msg remoteSettledMsg) tea.Cmd {
	if msg.seq != m.remoteSwitchSeq {
		return nil
	}

	// No popup and no moving back: either would keep the cursor from the remotes past this one.
	return m.switchToRemoteOr(msg.name, func(err error) {
		m.failedRemote, m.failedRemoteErr = msg.name, err
	})
}

func (m *Model) cancelRemoteSwitch() {
	m.failedRemote, m.failedRemoteErr = "", nil
	if m.switchingRemote == "" {
		return
	}

	// Turns away a switch under way, or still waiting for the cursor to settle.
	m.remoteSwitchSeq++
	m.switchingRemote = ""
	m.removeStatus(m.tr.ConnectingStatus)
}

func onRemoteRow(action func(*Model, *commands.Remote) tea.Cmd) func(*Model) tea.Cmd {
	return func(m *Model) tea.Cmd {
		r := m.remoteList.selected()
		if r == nil {
			return nil
		}

		return action(m, r)
	}
}

// remotePaletteItem has the palette switch only on enter: tab lists what can
// be done with the remote without moving the cursor, which the session follows.
func (m *Model) remotePaletteItem(item *menuItem, name string) {
	onRemote := func(action func(*Model, *commands.Remote) tea.Cmd) func(*Model) tea.Cmd {
		return func(m *Model) tea.Cmd {
			i := slices.IndexFunc(m.remoteList.items, func(r *commands.Remote) bool { return r.Name == name })
			if i < 0 {
				m.openError(fmt.Sprintf(m.tr.PaletteItemGone, name))
				return nil
			}

			return action(m, m.remoteList.items[i])
		}
	}

	item.onPress = onRemote(func(m *Model, r *commands.Remote) tea.Cmd {
		m.focusView(remotesView)
		return m.switchToRemote(r.Name)
	})
	item.onTab = onRemote(func(m *Model, _ *commands.Remote) tea.Cmd {
		row := func(description string, onPress func(*Model) tea.Cmd) *menuItem {
			return &menuItem{
				labelColumns: []string{"", m.tr.RemotesTitle, description, ""},
				filterText:   description + " " + m.tr.RemotesTitle,
				onPress:      onPress,
			}
		}
		m.openPaletteItems(name, []*menuItem{
			row(m.tr.SwitchToRemote, item.onPress),
			row(m.tr.Copy, onRemote((*Model).remoteCopy)),
		})

		return nil
	})
}

func (m *Model) remoteCopy(r *commands.Remote) tea.Cmd {
	addr := r.Addr
	if addr == "" && r.Name == m.incus.RemoteName() {
		addr = m.incus.RemoteURL()
	}

	m.copyMenu(
		copyValue{m.tr.CopyName, cmp.Or(r.Name, "")},
		copyValue{m.tr.CopyURL, addr},
	)

	return nil
}
