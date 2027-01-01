package tui

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/lxc/incus/v7/shared/api"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tallica/lazyincus/pkg/commands"
	"github.com/tallica/lazyincus/pkg/commands/incustest"
)

// typeInto fills the open prompt and submits it.
func typeInto(m *Model, text string) {
	m.topPrompt().input.SetValue(text)
	press(m, "enter")
}

func savedStacks(t *testing.T, m *Model) []string {
	t.Helper()

	state, err := m.cfg.LoadAppState()
	require.NoError(t, err)

	return state.Stacks
}

func TestAddingAStack(t *testing.T) {
	shop := testStack(t, t.TempDir(), "shop", "api")
	notCompose := t.TempDir()
	file := filepath.Join(notCompose, "notes.txt")
	require.NoError(t, os.WriteFile(file, nil, 0o600))

	m := newTestModel(t, options{compose: true})
	load := m.loadStack
	m.loadStack = func(dir string) *commands.ComposeStack {
		if dir == shop.Dir {
			loaded := *shop
			return &loaded
		}

		return load(dir)
	}
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	run(m, m.Init())
	press(m, "1")
	assert.Equal(t, m.tr.NoStacks, m.panelNamed("stacks").empty)

	for input, want := range map[string]string{
		filepath.Join(notCompose, "missing"): "no such file or directory",
		file:                                 "not a directory",
		notCompose:                           "isn't a compose project",
	} {
		_, err := m.saveStack(input, "")
		assert.ErrorContains(t, err, want, input)
	}

	// Relative to the working directory, and cleaned.
	cwd, err := os.Getwd()
	require.NoError(t, err)
	relative, err := filepath.Rel(cwd, shop.Dir)
	require.NoError(t, err)

	press(m, "a")
	assert.Equal(t, m.tr.AddStackPrompt, m.popups[0].title)
	typeInto(m, relative+"/.")

	assert.Equal(t, []string{"fake:" + shop.Dir}, savedStacks(t, m))
	assert.Equal(t, "stacks", m.currentView())
	assert.Equal(t, "shop", m.stacks.selected().Name)
	assert.Empty(t, m.popups)

	_, err = m.saveStack(shop.Dir, "")
	assert.ErrorContains(t, err, "already listed")
}

// A refused add says why in a popup, once the status is off.
func TestAddingAMissingDirectoryIsRefused(t *testing.T) {
	m := start(t, options{compose: true}, 140, 40)

	press(m, "1", "a")
	typeInto(m, filepath.Join(t.TempDir(), "missing"))

	require.NotEmpty(t, m.popups)
	assert.Equal(t, m.tr.ErrorTitle, m.popups[0].title)
	assert.Contains(t, m.popups[0].message, "no such file or directory")
	assert.Empty(t, savedStacks(t, m))
}

// `a` pins the stack to whichever remote is currently active.
func TestAddingAStackPinsToTheActiveRemote(t *testing.T) {
	shop := testStack(t, t.TempDir(), "shop", "api")

	m := newTestModel(t, options{compose: true, remotes: map[string]*incustest.Server{"pve01": incustest.New(incustest.Server{})}})
	m.loadStack = func(dir string) *commands.ComposeStack {
		loaded := *shop
		loaded.Dir = dir
		return &loaded
	}
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	run(m, m.Init())

	_, err := m.saveStack(shop.Dir, "")
	require.NoError(t, err)
	_, err = m.saveStack(shop.Dir, "")
	assert.ErrorContains(t, err, "already listed")

	press(m, "0", "j")
	require.Equal(t, "pve01", m.incus.RemoteName())
	assert.Empty(t, m.stacks.items)

	_, err = m.saveStack(shop.Dir, "")
	require.NoError(t, err)
	assert.Equal(t, []string{"fake:" + shop.Dir, "pve01:" + shop.Dir}, savedStacks(t, m))

	run(m, refresh(m.fetchStacks(nil)))
	require.Len(t, m.stacks.items, 1)
	assert.Equal(t, "pve01:"+shop.Dir, m.stacks.items[0].Ref())
	require.NoError(t, m.cfg.RemoveStack(m.stacks.items[0].Ref()))
	assert.Equal(t, []string{"fake:" + shop.Dir}, savedStacks(t, m))
}

func TestEditingAStack(t *testing.T) {
	shop := testStack(t, t.TempDir(), "shop", "api")
	shop.Remote = "fake"
	moved := t.TempDir()

	m := newTestModel(t, options{
		compose: true, savedStacks: []*commands.ComposeStack{shop},
		remotes: map[string]*incustest.Server{"pve01": incustest.New(incustest.Server{})},
	})
	m.loadStack = func(dir string) *commands.ComposeStack {
		loaded := *shop
		loaded.Dir = dir
		return &loaded
	}
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	run(m, m.Init())

	press(m, "e")
	assert.Equal(t, m.tr.EditStackPrompt, m.popups[0].title)
	assert.Equal(t, shop.Dir, m.popups[0].input.Value())
	press(m, "esc")

	// Unchanged is no change, and a directory that isn't there is refused.
	ref, err := m.saveStack(shop.Dir, shop.Ref())
	require.NoError(t, err)
	assert.Empty(t, ref)

	_, err = m.saveStack(filepath.Join(moved, "missing"), shop.Ref())
	assert.ErrorContains(t, err, "no such file")

	press(m, "e")
	typeInto(m, moved)
	assert.Equal(t, []string{"fake:" + moved}, savedStacks(t, m))
	assert.Equal(t, "Services (shop)", m.servicesTitle())
}

// D on the local stack that's also saved forgets the entry and says the row stays, which it does.
func TestRemovingTheSavedEntryOfTheLocalStack(t *testing.T) {
	local := testStack(t, t.TempDir(), "default", "web")
	saved := *local
	saved.Remote = "fake"

	m := start(t, options{compose: true, localStack: local, savedStacks: []*commands.ComposeStack{&saved}}, 140, 40)

	press(m, "D")
	assert.Contains(t, m.popups[0].message, "It stays listed")
	press(m, "y")

	assert.Empty(t, savedStacks(t, m))
	require.Len(t, m.stacks.items, 1)
	assert.True(t, m.stacks.items[0].Local)
	assert.False(t, m.stacks.items[0].Saved)
}

// The local stack isn't saved, so there's nothing for D to remove.
func TestTheLocalStackCannotBeRemoved(t *testing.T) {
	m := start(t, options{compose: true, localStack: testStack(t, t.TempDir(), "default", "web")}, 140, 40)

	press(m, "D")
	assert.Equal(t, m.tr.ErrorTitle, m.popups[0].title)
	assert.Contains(t, m.popups[0].message, "It isn't saved")
}

func TestTheLocalStackCannotBeEdited(t *testing.T) {
	m := start(t, options{compose: true, localStack: testStack(t, t.TempDir(), "default", "web")}, 140, 40)

	press(m, "e")
	assert.Equal(t, m.tr.ErrorTitle, m.popups[0].title)
}

// y offers the project, the directory and each published port at its address.
func TestCopyingFromAStack(t *testing.T) {
	stack := testStack(t, t.TempDir(), "default", "web")

	server := incustest.New(incustest.Server{})
	server.SetURL("https://192.0.2.5:8443")

	instance := composeFixture("default", "web", "web")
	instance.ExpandedConfig = maps.Clone(instance.ExpandedConfig)
	instance.ExpandedDevices = map[string]map[string]string{
		"proxy-80": {"type": "proxy", "listen": "tcp:0.0.0.0:8080", "connect": "tcp:127.0.0.1:80"},
	}
	server.SetInstances([]api.InstanceFull{instance})

	m := start(t, options{compose: true, server: server, localStack: stack}, 140, 40)

	press(m, "y")
	labels := lo.Map(m.topMenu().items, func(item *menuItem, _ int) string { return item.labelColumns[0] })
	assert.Contains(t, labels, "web → 80")
	assert.Contains(t, labels, m.tr.CopyProject)
	assert.Contains(t, labels, m.tr.CopyDirectory)
}
