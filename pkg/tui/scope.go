package tui

import (
	"os"
	"slices"
	"sort"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/tallica/lazyincus/pkg/commands"
)

func marker(selected bool) string {
	if selected {
		return "*"
	}

	return " "
}

// switchRemoteMenu: the CLI's remotes that
// hold instances, to move every panel onto one for the rest of the session.
func (m *Model) switchRemoteMenu() tea.Cmd {
	current := m.incus.RemoteName()
	names := m.remotes.names()

	items := make([]*menuItem, len(names))
	for i, name := range names {
		items[i] = &menuItem{
			labelColumns: []string{marker(name == current), name},
			onPress:      func(m *Model) tea.Cmd { return m.switchToRemote(name) },
		}
	}

	m.openMenu(menuOptions{title: m.tr.RemotesTitle, items: items, selected: max(slices.Index(names, current), 0)})

	return nil
}

// switchToRemote connects off the loop, and only once that has worked lets
// go of the remote the panels are on: a remote that doesn't answer leaves
// everything where it was.
func (m *Model) switchToRemote(name string) tea.Cmd {
	return m.switchToRemoteOr(name, func(err error) {
		m.selectRemoteRow(m.incus.RemoteName())
		m.openError(err.Error())
	})
}

// switchToRemoteOr is switchToRemote with failed told why it didn't work. A
// project the panels are scoped to stays, if the remote has one by that name.
func (m *Model) switchToRemoteOr(name string, failed func(error)) tea.Cmd {
	if name == m.incus.RemoteName() {
		m.cancelRemoteSwitch()
		m.selectRemoteRow(name)
		return nil
	}

	m.failedRemote, m.failedRemoteErr = "", nil
	m.remoteSwitchSeq++
	seq := m.remoteSwitchSeq
	m.switchingRemote = name
	m.selectRemoteRow(name)

	project := ""
	if !m.incus.IsAllProjects() {
		project = m.incus.ProjectName()
	}

	var (
		command    *commands.IncusCommand
		stacksHere bool
	)

	cfg, src, compose := m.cfg, m.sources(), m.composeAvailable

	return m.withWaitingStatusThen(m.tr.ConnectingStatus, func() error {
		var err error

		command, err = m.remotes.connectNow(name)
		if err != nil {
			return err
		}

		if project != "" {
			if names, err := command.GetProjectNames(); err != nil || !slices.Contains(names, project) {
				project = ""
			}
		}

		// Here rather than in moveToRemote: it can run incus-compose.
		if compose && command.SupportsOCI() {
			state, err := cfg.LoadAppState()
			stacksHere = err == nil && src.stacksSavedOn(state.Stacks, name)
		}

		return nil
	}, func(err error) tea.Cmd {
		if seq != m.remoteSwitchSeq {
			return nil
		}
		m.switchingRemote = ""

		if err != nil {
			failed(err)
			return nil
		}

		m.queue(m.moveToRemote(name, command, project, stacksHere))

		return nil
	})
}

// moveToRemote puts every panel on command's remote, scoped to project, or
// to every project when that's empty. stacksHere is whether a stack is saved
// there, which the stacks read then confirms.
func (m *Model) moveToRemote(name string, command *commands.IncusCommand, project string, stacksHere bool) tea.Cmd {
	m.remoteSwitchSeq++
	m.switchingRemote = ""
	m.failedRemote, m.failedRemoteErr = "", nil

	m.incus.UseRemote(command)
	if project != "" {
		m.incus.UseProject(project)
	}

	m.selectRemoteRow(name)
	m.rerenderRemotes()

	m.stacks.items, m.selectedStack = nil, nil
	if p := m.panelNamed(stacksView); p != nil {
		p.awaiting = m.tr.Loading
		p.rowsWidth = -1
		p.cells, p.shown = nil, nil
	}

	if !m.composeUnavailable() {
		m.stacksHere = stacksHere
	}
	m.landOffStacks()
	m.leaveHiddenView()

	m.landing = true

	// The shell-outs read it, as they did --remote's.
	if err := os.Setenv("INCUS_REMOTE", name); err != nil {
		m.openError(err.Error())
		return nil
	}

	return m.reloadAfterScopeChange()
}

// projectsMsg is the project names a P asked for.
type projectsMsg struct {
	remote string
	names  []string
	err    error
}

// switchProjectMenu: instances outside the
// remote's configured project are invisible otherwise, which hides every
// incus-compose stack.
func (m *Model) switchProjectMenu() tea.Cmd {
	incus, remote := m.incus, m.incus.RemoteName()

	return func() tea.Msg {
		names, err := incus.GetProjectNames()

		return projectsMsg{remote, names, err}
	}
}

func (m *Model) onProjects(msg projectsMsg) {
	// An R since: these are another remote's projects.
	if msg.remote != m.incus.RemoteName() {
		return
	}

	if msg.err != nil {
		m.handleError(msg.err)
		return
	}

	m.projectsMenu(msg.names)
}

func (m *Model) projectsMenu(names []string) {
	sort.Strings(names)
	current := m.incus.ProjectName()

	items := make([]*menuItem, 0, len(names)+1)
	items = append(items, &menuItem{
		labelColumns: []string{marker(m.incus.IsAllProjects()), m.tr.AllProjects},
		onPress:      func(m *Model) tea.Cmd { return m.switchToAllProjects() },
	})

	for _, name := range names {
		items = append(items, &menuItem{
			labelColumns: []string{marker(name == current), name},
			onPress:      func(m *Model) tea.Cmd { return m.switchToProject(name) },
		})
	}

	selected := 0
	if !m.incus.IsAllProjects() {
		selected = slices.Index(names, current) + 1
	}

	m.openMenu(menuOptions{title: m.tr.ProjectsTitle, items: items, selected: selected})
}

// switchToAllProjects lists every project's instances, images, volumes and
// networks at once; actions still run against the project each item came from.
func (m *Model) switchToAllProjects() tea.Cmd {
	if m.incus.IsAllProjects() {
		return nil
	}

	m.incus.UseAllProjects()

	return m.reloadAfterScopeChange()
}

func (m *Model) switchToProject(name string) tea.Cmd {
	if name == m.incus.ProjectName() {
		return nil
	}

	m.incus.UseProject(name)

	return m.reloadAfterScopeChange()
}

// reloadAfterScopeChange drops what the panels hold of the scope just left,
// so the next refresh can't match new items against stale ones by key, and
// reads everything again.
func (m *Model) reloadAfterScopeChange() tea.Cmd {
	// Remotes are the CLI's, and stacks are directories read again below.
	for _, p := range m.panels {
		if p.name != remotesView && p.name != stacksView {
			p.awaiting = m.tr.Loading
			p.rowsWidth = -1
			p.cells, p.shown = nil, nil
		}
	}

	m.instances.items, m.serviceRows.items, m.snapshots.items = nil, nil, nil
	m.listed.Store(nil)
	m.images.items, m.volumes.items, m.networks.items, m.profiles.items = nil, nil, nil, nil
	m.composeState.instances.Store(nil)
	m.composeState.project.Store(nil)
	m.snapshotsFollow = snapshotsFollow{}

	// The blank frame shows "Loading…" in main; without this, the same
	// instance arriving at the top reads as nothing changed.
	m.mainTask.key = ""
	m.jumpToTopMain()
	m.panelNamed(instancesView).selected = 0

	// The history is the scope's, and a remote's warnings its own.
	m.operations.clear()
	m.operationsSeenAt = time.Now()
	m.countOperations()
	m.warnings, m.newWarnings = nil, 0

	m.refreshes.invalidateAll()

	cmds := []tea.Cmd{m.reloadAll(m.tr.LoadingStatus)}
	if m.streamEvents {
		cmds = append(cmds, m.listen())
	}

	return tea.Batch(cmds...)
}
