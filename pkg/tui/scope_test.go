package tui

import (
	"os"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/lxc/incus/v7/shared/api"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tallica/lazyincus/pkg/commands"
	"github.com/tallica/lazyincus/pkg/commands/incustest"
)

// R lists the remotes with instances, the session's marked and selected.
func TestTheRemotesMenu(t *testing.T) {
	m := start(t, options{compose: true, remotes: map[string]*incustest.Server{"pve01": incustest.New(incustest.Server{})}}, 140, 40)

	press(m, "R")
	require.NotNil(t, m.topMenu())
	assert.Equal(t, m.tr.RemotesTitle, m.topMenu().title)

	assert.Regexp(t, `\*\s+fake`, strings.Join(menuRows(m, screen(m)), "\n"))
	assert.Equal(t, []string{"*", "fake"}, m.topMenu().selectedItem().labelColumns)
}

func TestTheRemotesMenuStartsOnTheSessions(t *testing.T) {
	m := start(t, options{compose: true, remotes: map[string]*incustest.Server{"alpha": incustest.New(incustest.Server{})}}, 140, 40)

	press(m, "R")
	assert.Equal(t, []string{"*", "fake"}, m.topMenu().selectedItem().labelColumns)
}

// Moving through the Remotes panel switches the session immediately.
func TestRemotesPanelSwitchesImmediatelyOnCursorMove(t *testing.T) {
	t.Setenv("INCUS_REMOTE", "fake")

	pve01 := incustest.New(incustest.Server{
		Version:   "7.6",
		URL:       "https://192.0.2.10:8443",
		Instances: []api.InstanceFull{composeFixture("default", "only-on-pve01", "")},
	})
	m := start(t, options{remotes: map[string]*incustest.Server{"pve01": pve01}}, 140, 40)

	require.Equal(t, "fake", m.remoteList.selected().Name)

	press(m, "0")
	assert.Equal(t, "remotes", m.currentView())
	assert.Contains(t, strings.Join(screen(m), "\n"), "Name:         fake")

	press(m, "j")
	assert.Equal(t, "remotes", m.currentView(), "focus stays on Remotes so cursor navigation continues")
	assert.Equal(t, "pve01", m.incus.RemoteName())
	assert.Equal(t, "pve01", os.Getenv("INCUS_REMOTE"))
	assert.Equal(t, []string{"only-on-pve01"}, instanceNames(m))
	assert.Contains(t, strings.Join(screen(m), "\n"), "URL:          https://192.0.2.10:8443")
	assert.Contains(t, strings.Join(screen(m), "\n"), "Version:      7.6")

	press(m, "k")
	assert.Equal(t, "fake", m.incus.RemoteName())
	assert.Equal(t, "fake", os.Getenv("INCUS_REMOTE"))
}

// A remote that doesn't connect keeps the cursor, Info saying why, so the ones
// past it stay in reach; the session stays where it was.
func TestRemotesPanelMovesPastAnUnreachableRemote(t *testing.T) {
	t.Setenv("INCUS_REMOTE", "fake")

	alpha := incustest.New(incustest.Server{})
	m := start(t, options{remotes: map[string]*incustest.Server{"alpha": alpha}}, 140, 40)

	// Sorted: alpha, down, fake.
	press(m, "0", "k")
	assert.Empty(t, m.popups)
	assert.Equal(t, "down", m.remoteList.selected().Name)
	assert.Equal(t, "fake", m.incus.RemoteName())
	assert.Equal(t, "fake", os.Getenv("INCUS_REMOTE"))
	assert.Regexp(t, `Status: +.*no answer`, strings.Join(screen(m), "\n"))

	press(m, "]")
	assert.Contains(t, strings.Join(screen(m), "\n"), "no answer", "Top says why too, rather than trying again")
	press(m, "[")

	run(m, refresh(m.fetchRemotes()))
	assert.Equal(t, "down", m.remoteList.selected().Name, "a refresh leaves the cursor")

	press(m, "k")
	assert.Equal(t, "alpha", m.incus.RemoteName())
	assert.Empty(t, m.failedRemote)
}

func TestRemotesPanelBackFromAnUnreachableRemote(t *testing.T) {
	m := start(t, options{remotes: map[string]*incustest.Server{}}, 140, 40)

	press(m, "0", "k", "j")
	assert.Equal(t, "fake", m.remoteList.selected().Name)
	assert.Equal(t, "fake", m.incus.RemoteName())
	assert.Empty(t, m.failedRemote)
	assert.Contains(t, strings.Join(screen(m), "\n"), "Status:       connected")
}

// From R's menu, which may be open over any panel, the error is a popup.
func TestTheRemotesMenuSaysWhyARemoteFailed(t *testing.T) {
	t.Setenv("INCUS_REMOTE", "fake")

	m := start(t, options{remotes: map[string]*incustest.Server{}}, 140, 40)
	names := instanceNames(m)

	// Sorted: down, fake.
	press(m, "R", "k", "enter")

	require.NotEmpty(t, m.popups)
	assert.Contains(t, m.popups[0].message, "no answer")
	assert.Equal(t, "fake", m.incus.RemoteName())
	assert.Equal(t, "fake", m.remoteList.selected().Name)
	assert.Equal(t, names, instanceNames(m))

	press(m, "esc")
	assert.Empty(t, m.popups)
	assert.Equal(t, "fake", m.incus.RemoteName())
}

// Filtering the Remotes panel waits for enter to switch, and esc leaves the session where it was.
func TestRemotesPanelFilterCommitsOnEnterAndCancelsOnEsc(t *testing.T) {
	alpha := incustest.New(incustest.Server{})
	pve01 := incustest.New(incustest.Server{})
	m := start(t, options{remotes: map[string]*incustest.Server{"alpha": alpha, "pve01": pve01}}, 140, 40)

	press(m, "0", "/")
	typeText(m, "pve")
	assert.Equal(t, "fake", m.incus.RemoteName(), "typing in the filter doesn't switch yet")

	press(m, "esc")
	assert.Equal(t, "fake", m.incus.RemoteName())
	assert.Equal(t, "fake", m.remoteList.selected().Name)

	press(m, "/")
	typeText(m, "pve")
	press(m, "enter")
	assert.Equal(t, "pve01", m.incus.RemoteName())
	assert.Equal(t, "pve01", m.remoteList.selected().Name)
}

func TestRemotesPanelCopy(t *testing.T) {
	pve01 := incustest.New(incustest.Server{URL: "https://192.0.2.10:8443"})
	m := start(t, options{remotes: map[string]*incustest.Server{"pve01": pve01}}, 140, 40)

	press(m, "0", "j", "y")
	require.NotNil(t, m.topMenu())
	labels := lo.Map(m.topMenu().items, func(item *menuItem, _ int) string { return item.labelColumns[0] })
	assert.Contains(t, labels, m.tr.CopyName)
	assert.Contains(t, labels, m.tr.CopyURL)
}

// Switching moves every panel, the footer and the shell-outs onto the new
// remote, and hides stacks pinned to the remote just left.
func TestSwitchingRemote(t *testing.T) {
	t.Setenv("INCUS_REMOTE", "fake")

	pve01 := incustest.New(incustest.Server{Version: "7.5", Instances: []api.InstanceFull{composeFixture("default", "only-on-pve01", "")}})
	pinned := testStack(t, t.TempDir(), "default", "web")
	pinned.Remote = "fake"

	m := start(t, options{
		compose: true, savedStacks: []*commands.ComposeStack{pinned}, remotes: map[string]*incustest.Server{"pve01": pve01},
		server: incustest.New(incustest.Server{Instances: []api.InstanceFull{composeFixture("default", "web", "web")}}),
	}, 140, 40)

	assert.Equal(t, "stacks", m.currentView())
	assert.Equal(t, []string{"web"}, instanceNamesIn(m, "services"))

	run(m, m.switchToRemote("pve01"))

	assert.Equal(t, "pve01", m.incus.RemoteName())
	assert.Equal(t, "pve01", m.remoteList.selected().Name)
	assert.Equal(t, "pve01", os.Getenv("INCUS_REMOTE"))
	assert.Equal(t, []string{"only-on-pve01"}, instanceNames(m))
	assert.Contains(t, screen(m)[39], "pve01/all projects")

	// No stack is on pve01, so Stacks is empty and focus leaves Stacks for Instances.
	assert.Equal(t, "instances", m.currentView())
	assert.False(t, m.stacksHere)
	assert.Empty(t, m.stacks.items)
}

func instanceNamesIn(m *Model, panel string) []string {
	if panel == "services" {
		names := make([]string, len(m.serviceRows.items))
		for i, row := range m.serviceRows.items {
			names[i] = row.Key()
		}

		return names
	}

	return nil
}

// A switch keeps the project the panels are scoped to, where the remote has one by that name.
func TestSwitchingRemoteKeepsTheProject(t *testing.T) {
	pve01 := incustest.New(incustest.Server{Instances: []api.InstanceFull{composeFixture("shop", "web", "")}})
	edge := incustest.New(incustest.Server{})

	m := start(t, options{compose: true, remotes: map[string]*incustest.Server{"pve01": pve01, "edge": edge}}, 140, 40)

	run(m, m.switchToProject("shop"))
	assert.Contains(t, screen(m)[39], "(fake/shop)")

	run(m, m.switchToRemote("pve01"))
	assert.Contains(t, screen(m)[39], "(pve01/shop)")

	run(m, m.switchToRemote("edge"))
	assert.Contains(t, screen(m)[39], "(edge/all projects)")
}

// A remote that doesn't answer leaves everything where it was.
func TestSwitchingToAnUnreachableRemote(t *testing.T) {
	t.Setenv("INCUS_REMOTE", "fake")

	m := start(t, options{compose: true}, 140, 40)
	names := instanceNames(m)

	run(m, m.switchToRemote("down"))

	require.NotEmpty(t, m.popups)
	assert.Contains(t, m.popups[0].message, "no answer")
	assert.Equal(t, "fake", m.incus.RemoteName())
	assert.Equal(t, "fake", os.Getenv("INCUS_REMOTE"))
	assert.Equal(t, names, instanceNames(m))
}

// P lists the projects with every project first, and switching narrows Instances.
func TestProjectsMenu(t *testing.T) {
	server := incustest.New(incustest.Server{Instances: []api.InstanceFull{
		composeFixture("default", "db", ""), composeFixture("shop", "web", ""),
	}})
	m := start(t, options{server: server}, 140, 40)

	press(m, "P")
	require.NotNil(t, m.topMenu())
	assert.Equal(t, m.tr.ProjectsTitle, m.topMenu().title)
	assert.Equal(t, []string{"*", m.tr.AllProjects}, m.topMenu().items[0].labelColumns)

	press(m, "j", "j", "enter")
	assert.Equal(t, "shop", m.incus.ProjectName())
	assert.Equal(t, []string{"web"}, instanceNames(m))

	press(m, "P", "k", "k", "enter")
	assert.True(t, m.incus.IsAllProjects())
	assert.Len(t, instanceNames(m), 2)
}

// Names that land after an R are the old remote's: no menu of them.
func TestProjectsMenuAfterARemoteSwitch(t *testing.T) {
	m := start(t, options{compose: true, remotes: map[string]*incustest.Server{"pve01": incustest.New(incustest.Server{})}}, 140, 40)

	names := m.switchProjectMenu()
	run(m, m.switchToRemote("pve01"))
	run(m, names)

	assert.Nil(t, m.topMenu())
}

// Incus 6.0 runs no OCI image, so no stack: Stacks and Services go, and the footer says why.
func TestARemoteWithoutOCIHasNoStacks(t *testing.T) {
	t.Setenv("INCUS_REMOTE", "fake")

	lts := incustest.New(incustest.Server{Version: "6.0.7", NoOCI: true})
	pinned := testStack(t, t.TempDir(), "default", "web")
	pinned.Remote = "fake"

	m := start(t, options{
		compose: true, savedStacks: []*commands.ComposeStack{pinned}, remotes: map[string]*incustest.Server{"lts": lts},
		server: incustest.New(incustest.Server{Instances: []api.InstanceFull{composeFixture("default", "web", "web")}}),
	}, 140, 40)
	assert.Equal(t, "stacks", m.currentView())

	run(m, m.switchToRemote("lts"))

	assert.Equal(t, "instances", m.currentView())
	assert.True(t, m.panelNamed(stacksView).isHidden())
	assert.True(t, m.panelNamed(servicesView).isHidden())
	assert.Contains(t, screen(m)[39], m.tr.NoStacksHere)
	assert.NotContains(t, strings.Join(screen(m), "\n"), m.tr.StacksTitle)

	run(m, m.switchToRemote("fake"))

	assert.False(t, m.panelNamed(stacksView).isHidden())
	assert.NotContains(t, screen(m)[39], m.tr.NoStacksHere)
}

// A connected remote passed on the way to another isn't switched to, nor does
// its switch landing late bring the cursor back.
func TestRemotesPanelSwitchesOnlyOnceTheCursorSettles(t *testing.T) {
	t.Setenv("INCUS_REMOTE", "fake")

	remotes := map[string]*incustest.Server{"pve01": incustest.New(incustest.Server{}), "pve02": incustest.New(incustest.Server{})}
	m := start(t, options{remotes: remotes}, 140, 40)

	var settled []tea.Msg
	m.after = func(_ time.Duration, msg tea.Msg) tea.Cmd {
		if _, ok := msg.(remoteSettledMsg); ok {
			settled = append(settled, msg)
		}

		return nil
	}
	land := func(i int) { run(m, func() tea.Msg { return settled[i] }) }

	// Sorted: down, fake, pve01, pve02.
	press(m, "0", "j", "j")
	require.Len(t, settled, 2)
	assert.Equal(t, "fake", m.incus.RemoteName())

	run(m, refresh(m.fetchRemotes()))
	assert.Equal(t, "pve02", m.remoteList.selected().Name, "a refresh meanwhile leaves the cursor")

	land(0)
	assert.Equal(t, "fake", m.incus.RemoteName(), "pve01 was only passed")
	assert.Equal(t, "pve02", m.remoteList.selected().Name)

	land(1)
	assert.Equal(t, "pve02", m.incus.RemoteName())

	press(m, "k", "j")
	land(2)
	assert.Equal(t, "pve02", m.incus.RemoteName(), "back on the session's own")

	// Under way to pve01, its answer not in yet, the cursor moves on.
	press(m, "k")
	_, connecting := m.Update(settled[len(settled)-1])
	press(m, "j")
	run(m, connecting)
	assert.Equal(t, "pve02", m.incus.RemoteName())
	assert.Equal(t, "pve02", m.remoteList.selected().Name)
}

func TestThePaletteSwitchesRemoteOnlyWhenAccepted(t *testing.T) {
	t.Setenv("INCUS_REMOTE", "fake")

	pve01 := incustest.New(incustest.Server{URL: "https://192.0.2.10:8443"})
	m := start(t, options{remotes: map[string]*incustest.Server{"pve01": pve01}}, 140, 40)
	stays := func(why string) {
		t.Helper()
		assert.Equal(t, "fake", m.incus.RemoteName(), why)
		assert.Equal(t, "fake", m.remoteList.selected().Name, why)
		assert.Equal(t, instancesView, m.currentSideView(), why)
	}

	openPaletteWith(m, "pve01")
	press(m, "tab")
	shown := strings.Join(screen(m), "\n")
	assert.Contains(t, shown, "Commands: pve01")
	assert.Contains(t, shown, m.tr.SwitchToRemote)
	stays("tab only lists")

	press(m, "esc")
	assert.Empty(t, m.popups)
	stays("esc")

	openPaletteWith(m, "pve01")
	press(m, "tab")
	typeText(m, "copy")
	press(m, "enter")
	assert.Contains(t, strings.Join(menuRows(m, screen(m)), "\n"), "https://192.0.2.10:8443", "the picked remote's")
	press(m, "esc")
	stays("copy")

	openPaletteWith(m, "pve01")
	press(m, "tab")
	typeText(m, "switch")
	press(m, "enter")
	assert.Equal(t, "pve01", m.incus.RemoteName())
	assert.Equal(t, remotesView, m.currentView())

	openPaletteWith(m, "fake")
	press(m, "enter")
	assert.Equal(t, "fake", m.incus.RemoteName())
	assert.Equal(t, "fake", m.remoteList.selected().Name)
}

func TestThePaletteSaysWhyARemoteFailed(t *testing.T) {
	m := start(t, options{remotes: map[string]*incustest.Server{}}, 140, 40)

	openPaletteWith(m, "down")
	press(m, "enter")
	require.NotEmpty(t, m.popups)
	assert.Contains(t, m.popups[0].message, "no answer")
	assert.Equal(t, "fake", m.incus.RemoteName())
	assert.Equal(t, "fake", m.remoteList.selected().Name)
}
