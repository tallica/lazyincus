package tui

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/lxc/incus/v7/shared/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tallica/lazyincus/pkg/commands"
	"github.com/tallica/lazyincus/pkg/commands/incustest"
	"github.com/tallica/lazyincus/pkg/config"
	"github.com/tallica/lazyincus/pkg/i18n"
)

type options struct {
	readOnly bool
	compose  bool
	// oldCompose is an incus-compose whose `up --build` deletes before it builds.
	oldCompose bool
	// fixture is the screen tests' daemon in place of the small one.
	fixture   bool
	configure func(*config.UserConfig)
	// server is the daemon, for a test that changes it, in place of either.
	server *incustest.Server
	// localStack is the stack lazyincus started in, savedStacks those in state.yml.
	localStack  *commands.ComposeStack
	savedStacks []*commands.ComposeStack
	// remotes are other daemons by CLI remote name; "down" is known but never answers.
	remotes map[string]*incustest.Server
	// home is what the stacks' directories are shown relative to.
	home string
	// state is state.yml as lazyincus finds it, none by default.
	state string
}

func newTestModel(tb testing.TB, opts options) *Model {
	tb.Helper()

	userConfig := config.GetDefaultConfig()
	// Most tests read the terminal seam; dockConfig opts in to the dock.
	userConfig.Gui.CommandOutput = "terminal"
	if opts.configure != nil {
		opts.configure(&userConfig)
	}
	appConfig := &config.AppConfig{
		Name: "lazyincus", Version: "test", UserConfig: &userConfig, ConfigDir: tb.TempDir(), ReadOnly: opts.readOnly,
	}

	instance := func(name, status string) api.InstanceFull {
		return api.InstanceFull{Instance: api.Instance{Name: name, Project: "default", Status: status, Type: "container"}}
	}

	if opts.state != "" {
		require.NoError(tb, os.WriteFile(appConfig.StateFilename(), []byte(opts.state), 0o600))
	}

	log := commands.NewDummyLog()
	tr := i18n.NewTranslationSet(log, "en")
	osCommand := commands.NewOSCommand(log, appConfig)
	server := incustest.New(incustest.Server{
		Version:   "7.4",
		Instances: []api.InstanceFull{instance("db", "Stopped"), instance("web", "Running"), instance("cache", "Running")},
	})
	if opts.fixture {
		server = incustest.Fixture()
	}
	if opts.server != nil {
		server = opts.server
	}
	incus := commands.NewIncusCommandWithClient(log, osCommand, appConfig, server, "fake")

	m := headless(NewModel(incus, osCommand, tr, appConfig))
	// Whatever this machine has installed, the panels are the test's.
	m.composeAvailable = opts.compose
	m.readComposeUpBuilds = func() bool { return !opts.oldCompose }
	if opts.home != "" {
		m.home = opts.home
	}
	m.panels = m.newPanels()
	m.focus = nil
	if opts.compose {
		withStacks(tb, m, opts.localStack, opts.savedStacks...)
	}
	if opts.compose || opts.remotes != nil {
		withRemotes(m, server, opts.remotes)
	}
	m.landOffStacks()

	return m
}

// start sizes m and feeds it its first fetch, the way the program would.
func start(tb testing.TB, opts options, width, height int) *Model {
	tb.Helper()

	m := newTestModel(tb, opts)
	m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	run(m, m.Init())

	return m
}

// refreshNow is a keypress's refresh of the instances, run to the end.
func refreshNow(m *Model) {
	run(m, refresh(m.fetchInstances(nil)))
}

func TestScreenFillsTheTerminal(t *testing.T) {
	m := start(t, options{}, 90, 19)

	lines := screen(m)
	require.Len(t, lines, 19)
	for _, line := range lines {
		assert.Equal(t, 90, ansi.StringWidth(line), line)
	}

	assert.Contains(t, lines[0], "[0]─Remotes")
	assert.Contains(t, lines[0], "Info - Logs - Config - Env - Top")
	assert.Contains(t, strings.Join(lines, "\n"), "[1]─Instances")
	assert.Contains(t, strings.Join(lines, "\n"), "cache", "running instances come first, by name")
	assert.Contains(t, strings.Join(lines, "\n"), "db")
}

func TestSelectionFollowsTheInstanceAcrossRefresh(t *testing.T) {
	m := start(t, options{}, 90, 16)

	press(m, "j")
	require.Equal(t, "web", m.instances.selected().Name)

	refreshNow(m)
	assert.Equal(t, "web", m.instances.selected().Name)
}

func TestLateFetchIsDropped(t *testing.T) {
	server := incustest.New(incustest.Server{Version: "7.4"})
	server.SetInstances([]api.InstanceFull{{Instance: api.Instance{Name: "old", Project: "default", Status: "Running"}}})
	m := start(t, options{server: server}, 90, 16)

	late := refresh(m.fetchInstances(nil))()
	server.SetInstances([]api.InstanceFull{{Instance: api.Instance{Name: "new", Project: "default", Status: "Running"}}})
	refreshNow(m)
	m.Update(late)

	require.Len(t, m.instances.items, 1)
	assert.Equal(t, "new", m.instances.items[0].Name)
}

func TestPanelsSayLoadingUntilRefreshAllLands(t *testing.T) {
	m := newTestModel(t, options{})
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 16})

	assert.Contains(t, screen(m)[1], "Loading…")
	run(m, m.refreshAll())
	assert.Contains(t, strings.Join(rowsOf(m, "instances"), " "), "cache")
	for _, p := range m.panels {
		assert.Empty(t, p.awaiting, p.name)
	}
}

func TestAnUnreachableDaemonIsNoErrorPopup(t *testing.T) {
	server := incustest.New(incustest.Server{Version: "7.4"})
	m := start(t, options{server: server}, 90, 16)

	server.SetDown(true)
	refreshNow(m)
	assert.Empty(t, m.popups, "an unreachable daemon is the footer's to report")
	assert.False(t, m.incus.IsConnected())
}

func TestExecRefusedOnReadOnlyInAnErrorPopup(t *testing.T) {
	m := start(t, options{readOnly: true}, 90, 16)

	press(m, "E")
	require.Len(t, m.popups, 1)
	assert.Contains(t, strings.Join(screen(m), "\n"), "--read-only")
	assert.Contains(t, screen(m)[15], "esc/enter: close")

	press(m, "esc")
	assert.Empty(t, m.popups)
}

func TestTabsSwitchTheMainPanel(t *testing.T) {
	m := start(t, options{}, 90, 16)

	assert.Contains(t, strings.Join(screen(m), "\n"), "Name:")
	press(m, "]", "]")
	assert.Contains(t, strings.Join(screen(m), "\n"), "name: cache")
}

func TestNumberKeysFocusWindowsAndCycleTheirTabs(t *testing.T) {
	m := start(t, options{}, 140, 40)

	press(m, "3")
	assert.Equal(t, "images", m.currentView())
	press(m, "3")
	assert.Equal(t, "volumes", m.currentView())
	assert.Contains(t, strings.Join(screen(m), "\n"), "Images - Volumes - Networks - Profiles")

	press(m, "1")
	press(m, "3")
	assert.Equal(t, "volumes", m.currentView(), "a window remembers the tab it was left on")

	press(m, "0")
	assert.Equal(t, "remotes", m.currentView())
}

func TestTabCyclesWindowsAndArrowsCycleLists(t *testing.T) {
	m := start(t, options{}, 140, 40)

	press(m, "tab", "tab")
	assert.Equal(t, "images", m.currentView())
	press(m, "tab")
	assert.Equal(t, "remotes", m.currentView())
	press(m, "tab")
	assert.Equal(t, "instances", m.currentView())

	press(m, "shift+tab", "shift+tab", "l")
	assert.Equal(t, "volumes", m.currentView())
	press(m, "h", "h")
	assert.Equal(t, "snapshots", m.currentView())
}

func TestMainPanelTakesFocusAndGivesItBack(t *testing.T) {
	m := start(t, options{}, 140, 40)

	press(m, "enter")
	assert.Equal(t, mainView, m.currentView())
	assert.Equal(t, "instances", m.currentSideView())

	press(m, "tab")
	assert.Equal(t, "snapshots", m.currentView(), "tab carries on from the last list")

	press(m, "enter", "esc")
	assert.Equal(t, "snapshots", m.currentView())
}

func TestConfirmOnQuitAsks(t *testing.T) {
	m := start(t, options{configure: func(c *config.UserConfig) { c.ConfirmOnQuit = true }}, 140, 40)

	assert.Nil(t, m.handleKey(keyPress("q")))
	require.Len(t, m.popups, 1)
	assert.Contains(t, screen(m)[39], "n/esc: no, y/enter: yes")

	cmd := m.handleKey(keyPress("y"))
	require.NotNil(t, cmd)
	assert.IsType(t, tea.QuitMsg{}, cmd())
}

func TestTooSmall(t *testing.T) {
	m := start(t, options{}, 9, 20)

	assert.Contains(t, strings.Join(screen(m), ""), "Not")
}

func TestMainScrollKeys(t *testing.T) {
	m := start(t, options{}, 90, 9)
	press(m, "]", "]")
	step := m.cfg.UserConfig.Gui.ScrollHeight
	require.Contains(t, screen(m)[1], "architecture:")

	press(m, "J")
	assert.Equal(t, step, m.main.oy)
	assert.NotContains(t, screen(m)[1], "architecture:")

	press(m, "home")
	assert.Contains(t, screen(m)[1], "architecture:")

	press(m, "end")
	assert.Equal(t, len(m.main.lines)-6, m.main.oy, "autoscroll keeps the last line in view")
	press(m, "K")
	assert.False(t, m.main.autoscroll)
	assert.Equal(t, len(m.main.lines)-6-step, m.main.oy)
}

func TestEscFromMainReturnsToTheFirstList(t *testing.T) {
	m := start(t, options{}, 140, 40)

	press(m, "enter")
	assert.Equal(t, mainView, m.currentView())
	press(m, "esc")
	assert.Equal(t, "instances", m.currentView())
}

func TestAnEmptyListLeavesItsMessageToMain(t *testing.T) {
	m := start(t, options{}, 140, 40)
	press(m, "2")

	snapshots, ok := m.dims()[snapshotsWindow]
	require.True(t, ok)
	assert.NotContains(t, strings.Join(inside(screen(m), snapshots), ""), "No snapshots")

	main := strings.Join(inside(screen(m), m.dims()[mainView]), "\n")
	assert.Contains(t, main, "No snapshots")
	assert.NotContains(t, screen(m)[0], "Info - Logs - Config - Env - Top", "an empty list's main has no tabs")
}

// testStack is a stack in a directory of its own under root, named for its
// Incus project and declaring services.
func testStack(t *testing.T, root, project string, services ...string) *commands.ComposeStack {
	t.Helper()

	dir := filepath.Join(root, project)
	require.NoError(t, os.Mkdir(dir, 0o755))

	stack := &commands.ComposeStack{Dir: dir, Name: project}
	for _, service := range services {
		stack.Services = append(stack.Services, commands.ComposeService{Name: service, Replicas: 1})
	}

	return stack
}

// withStacks lists stacks without incus-compose: local is the stack
// lazyincus started in, nil for none, and saved are in state.yml. A
// directory neither names reads as having no compose file.
func withStacks(tb testing.TB, m *Model, local *commands.ComposeStack, saved ...*commands.ComposeStack) {
	tb.Helper()

	byDir := map[string]*commands.ComposeStack{}

	m.localStackDir, m.localStackExplicit = "", false
	if local != nil {
		m.localStackDir = local.Dir
		byDir[local.Dir] = local
	}

	for _, stack := range saved {
		require.NoError(tb, m.cfg.AddStack(stack.Ref()))
		byDir[stack.Dir] = stack
	}

	m.loadStack = func(dir string) *commands.ComposeStack {
		if stack, ok := byDir[dir]; ok {
			loaded := *stack
			return &loaded
		}

		return &commands.ComposeStack{Dir: dir, Err: errors.New("no compose.yaml found")}
	}
}

// withRemotes stands each server in for the CLI remote it's keyed by, the
// session's own for "fake", and "down" for a remote that's known but
// doesn't answer.
func withRemotes(m *Model, session *incustest.Server, servers map[string]*incustest.Server) {
	servers = maps.Clone(servers)
	if servers == nil {
		servers = map[string]*incustest.Server{}
	}
	servers["fake"] = session

	names := append(slices.Sorted(maps.Keys(servers)), "down")
	slices.Sort(names)

	m.remotes.commands = nil
	m.remotes.names = func() []string { return names }
	m.remotes.known = func(remote string) bool { return slices.Contains(names, remote) }
	m.remotes.list = func() []*commands.Remote {
		remotes := make([]*commands.Remote, len(names))
		for i, name := range names {
			var addr string
			if s, ok := servers[name]; ok {
				if info, err := s.GetConnectionInfo(); err == nil {
					addr = info.URL
				}
			}
			remotes[i] = &commands.Remote{Name: name, Addr: addr, Default: name == "fake"}
		}

		return remotes
	}
	m.remotes.connect = func(remote string) (*commands.IncusCommand, error) {
		server, ok := servers[remote]
		if !ok {
			return nil, &commands.ConnectError{Remote: remote, Err: errors.New("no answer")}
		}

		return commands.NewIncusCommandWithClient(m.incus.Log, m.incus.OSCommand, m.incus.Config, server, remote), nil
	}
}

// composeFixture is a fixture instance of project that incus-compose made for service.
func composeFixture(project, name, service string) api.InstanceFull {
	instance := incustest.Fixture().Instances[0]
	instance.Name, instance.Project = name, project
	instance.ExpandedConfig = map[string]string{"user.label.incus-compose.service": service}

	return instance
}
