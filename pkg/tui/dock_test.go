package tui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tallica/lazyincus/pkg/commands"
	"github.com/tallica/lazyincus/pkg/config"
)

// fakeProcess is a run's child that writes and exits when the test says.
type fakeProcess struct {
	cmd     *exec.Cmd
	out     io.Writer
	exit    chan error
	signals []syscall.Signal
	columns int
}

func (p *fakeProcess) wait() error               { return <-p.exit }
func (p *fakeProcess) signal(sig syscall.Signal) { p.signals = append(p.signals, sig) }
func (p *fakeProcess) resize(columns int)        { p.columns = columns }

func (p *fakeProcess) emit(text string) { _, _ = p.out.Write([]byte(text)) }

func (p *fakeProcess) finish(err error) { p.exit <- err }

func fakeSpawn(procs *[]*fakeProcess) func(*exec.Cmd, io.Writer, int) (process, error) {
	return func(cmd *exec.Cmd, out io.Writer, columns int) (process, error) {
		p := &fakeProcess{cmd: cmd, out: out, exit: make(chan error, 1), columns: columns}
		*procs = append(*procs, p)

		return p, nil
	}
}

func dockConfig(c *config.UserConfig) { c.Gui.CommandOutput = commandOutputDock }

// dockModel is composeModel in dock mode, with fake children and a stopped clock.
func dockModel(t *testing.T) (*Model, *[]*fakeProcess) {
	t.Helper()

	m, _, _ := composeModel(t, options{configure: dockConfig})
	procs := withFakeRuns(m)

	return m, procs
}

func withFakeRuns(m *Model) *[]*fakeProcess {
	var procs []*fakeProcess
	m.spawn = fakeSpawn(&procs)
	clock := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	m.now = func() time.Time { return clock }

	return &procs
}

// untilDock delivers what the runs send until done.
func untilDock(t *testing.T, m *Model, done func() bool) {
	t.Helper()

	for range 50 {
		if done() {
			return
		}

		deliver(t, m)
	}

	require.True(t, done(), "the dock never got there")
}

func finished(tab *dockTab) func() bool {
	return func() bool { return !tab.running() }
}

func dockText(m *Model) string {
	return strings.Join(screen(m), "\n")
}

func TestUpRunsInTheDockAndRefreshesWhenItEnds(t *testing.T) {
	m, _, loads := composeModel(t, options{configure: dockConfig})
	procs := withFakeRuns(m)
	before := *loads

	press(m, "u")

	require.Len(t, *procs, 1)
	assert.Equal(t, []string{"up", "--detach", "--build"}, (*procs)[0].cmd.Args[len((*procs)[0].cmd.Args)-3:])
	assert.Equal(t, stacksView, m.currentView(), "the focus stays where it was")
	tab := m.activeTab()
	require.NotNil(t, tab)
	assert.Contains(t, dockText(m), "up default")
	assert.Contains(t, dockText(m), "+ incus-compose up --detach --build")
	assert.Contains(t, dockText(m), "running 0:00")

	(*procs)[0].emit("create network default_default: done\n")
	untilDock(t, m, func() bool { return len(tab.lines) == 1 })
	assert.Contains(t, dockText(m), "create network default_default: done")
	assert.Equal(t, before, *loads, "nothing is read again before the end")

	(*procs)[0].finish(nil)
	untilDock(t, m, finished(tab))

	assert.Equal(t, runSucceeded, tab.state)
	assert.Contains(t, dockText(m), "✓ 0:00")
	assert.Greater(t, *loads, before, "the stack's config is read again")
	assert.Empty(t, m.popups)
}

// A failure on the daemon goes into the tab, and the footer, not a popup.
func TestADaemonFailureLandsInTheTab(t *testing.T) {
	m, procs := dockModel(t)

	press(m, "S")
	tab := m.activeTab()
	require.NotNil(t, tab)

	m.failures.note(m.incus.RemoteName(), failedOperation("default", "port 53 is taken"))
	exitErr := exec.Command("sh", "-c", "exit 1").Run()
	(*procs)[0].finish(exitErr)
	untilDock(t, m, finished(tab))

	assert.Empty(t, m.popups)
	text := dockText(m)
	assert.Contains(t, text, "Starting instance dns-server: port 53 is taken")
	assert.Contains(t, text, "✗ exit 1")
	assert.Contains(t, text, "start failed on default")
}

// Where the dock isn't drawn, the failure pops up as on the terminal.
func TestADaemonFailurePopsUpWhileTheDockIsHidden(t *testing.T) {
	m, procs := dockModel(t)

	press(m, "S", "+", "+", "enter")
	_, drawn := m.dims()[dockView]
	require.False(t, drawn, "full screen gives main the column")

	m.failures.note(m.incus.RemoteName(), failedOperation("default", "port 53 is taken"))
	(*procs)[0].finish(errors.New("exit status 1"))
	untilDock(t, m, finished(m.activeTab()))

	assert.Contains(t, popupText(m), "Starting instance dns-server: port 53 is taken")
}

func dockDrawn(m *Model) bool {
	_, drawn := m.dims()[dockView]

	return drawn
}

func TestTInTheDockHidesItAndTAgainShowsIt(t *testing.T) {
	m, procs := dockModel(t)

	press(m, "u")
	(*procs)[0].emit("create network default_default: done\n")
	untilDock(t, m, func() bool { return len(m.activeTab().lines) == 1 })
	press(m, "t", "/", "n", "e", "t", "enter")
	require.True(t, m.activeTab().pane.searching())

	press(m, "t")

	assert.False(t, dockDrawn(m))
	assert.Equal(t, stacksView, m.currentView(), "the focus goes back")
	assert.False(t, m.activeTab().pane.searching(), "the dock's search ends")
	assert.Contains(t, dockText(m), "t: show dock")
	assert.NotContains(t, dockText(m), "create network default_default: done")

	press(m, "t")

	assert.True(t, dockDrawn(m))
	assert.Equal(t, dockView, m.currentView())
	assert.Contains(t, dockText(m), "create network default_default: done")
}

func TestTIsDescribedByWhatItWillDo(t *testing.T) {
	m, _ := dockModel(t)
	press(m, "u")
	descriptions := func() []string {
		var all []string
		for _, b := range m.optionsBindings(m.currentView()) {
			if b.key == "t" {
				all = append(all, b.description)
			}
		}

		return all
	}

	assert.Equal(t, []string{"focus the command dock"}, descriptions())
	press(m, "t")
	assert.Equal(t, []string{"hide the command dock"}, descriptions())
	press(m, "ctrl+p")
	assert.NotContains(t, popupText(m), "focus the command dock", "the palette lists the dock's t alone")
	press(m, "esc")
	press(m, "t")
	assert.Equal(t, []string{"show the command dock"}, descriptions())
}

func TestTLeavesAnOpenPopupAlone(t *testing.T) {
	m, _ := dockModel(t)
	press(m, "u", "x")

	press(m, "t")

	require.Len(t, m.popups, 1)
	assert.Equal(t, menuView, m.currentView())

	press(m, "esc")
	openPaletteWith(m, "focus the command dock")
	press(m, "enter")
	assert.Equal(t, dockView, m.currentView(), "a menu closes before its item runs")
}

func TestARunStartedWhileTheDockIsHiddenStaysHidden(t *testing.T) {
	m, procs := dockModel(t)
	press(m, "M", "t", "t")

	press(m, "u")

	require.Len(t, *procs, 2)
	assert.False(t, dockDrawn(m))
	assert.Equal(t, 80, (*procs)[1].columns)

	press(m, "t")
	assert.Equal(t, m.dockColumns(), (*procs)[1].columns, "resized when the dock returns")
}

func TestADaemonFailurePopsUpWhileTHasHiddenTheDock(t *testing.T) {
	m, procs := dockModel(t)
	press(m, "S", "t", "t")

	m.failures.note(m.incus.RemoteName(), failedOperation("default", "port 53 is taken"))
	(*procs)[0].finish(exec.Command("sh", "-c", "exit 1").Run())
	untilDock(t, m, finished(m.activeTab()))

	assert.Contains(t, popupText(m), "Starting instance dns-server: port 53 is taken")
	assert.False(t, dockDrawn(m))
}

func TestAFailureWithNothingOnTheDaemonShowsTheHiddenDockOnItsTab(t *testing.T) {
	m, procs := dockModel(t)
	press(m, "u", "M", "t", "t")
	failing := m.dock.tabs[1]
	require.NotSame(t, failing, m.activeTab())

	(*procs)[0].finish(exec.Command("sh", "-c", "exit 1").Run())
	untilDock(t, m, finished(failing))

	assert.True(t, dockDrawn(m))
	assert.Same(t, failing, m.activeTab())
	assert.Equal(t, stacksView, m.currentView(), "the focus stays where it was")
	assert.Empty(t, m.popups)
}

func TestAStoppedRunLeavesTheDockHidden(t *testing.T) {
	m, procs := dockModel(t)
	press(m, "M", "t", "d", "t")
	require.False(t, dockDrawn(m))

	(*procs)[0].finish(errors.New("signal: interrupt"))
	untilDock(t, m, finished(m.activeTab()))

	assert.False(t, dockDrawn(m))
}

func TestAHiddenDockIsRememberedAcrossRestarts(t *testing.T) {
	m, _, _ := composeModel(t, options{configure: dockConfig, state: "dockHidden: true\n"})
	procs := withFakeRuns(m)

	press(m, "u")

	require.Len(t, *procs, 1)
	assert.False(t, dockDrawn(m))
	assert.Contains(t, dockText(m), "t: show dock")

	press(m, "t")
	assert.True(t, dockDrawn(m))
	assert.False(t, m.cfg.DockHidden(), "showing it is remembered")

	press(m, "t")
	assert.True(t, m.cfg.DockHidden(), "as is hiding it")
}

func TestAComebackAfterAFailureIsNotRemembered(t *testing.T) {
	m, _, _ := composeModel(t, options{configure: dockConfig, state: "dockHidden: true\n"})
	procs := withFakeRuns(m)
	press(m, "u")
	require.False(t, dockDrawn(m))

	(*procs)[0].finish(exec.Command("sh", "-c", "exit 1").Run())
	untilDock(t, m, finished(m.activeTab()))

	require.True(t, dockDrawn(m))
	assert.True(t, m.cfg.DockHidden())

	press(m, "t")
	assert.Equal(t, dockView, m.currentView())
	assert.True(t, m.cfg.DockHidden(), "focusing a dock already shown changes nothing")
}

func TestAStateThatCantBeWrittenStillHidesTheDock(t *testing.T) {
	m, _ := dockModel(t)
	press(m, "u")
	broken := []byte("stacks: [unclosed\n")
	require.NoError(t, os.WriteFile(m.cfg.StateFilename(), broken, 0o600))

	press(m, "t", "t")

	assert.False(t, dockDrawn(m))
	content, err := os.ReadFile(m.cfg.StateFilename())
	require.NoError(t, err)
	assert.Equal(t, broken, content)
}

func TestAVerbOnABusyStackIsRefusedWhileAnotherStackRuns(t *testing.T) {
	root := t.TempDir()
	m := start(t, options{
		compose: true, localStack: testStack(t, root, "default", "web"),
		savedStacks: []*commands.ComposeStack{testStack(t, root, "shop", "api")},
		configure:   dockConfig,
	}, 140, 40)
	procs := withFakeRuns(m)
	press(m, "1")

	press(m, "u")
	require.Len(t, *procs, 1)

	press(m, "u")
	require.Len(t, *procs, 1)
	assert.Contains(t, popupText(m), "`up` is still running on default")

	press(m, "esc", "j", "u")
	require.Len(t, *procs, 2, "another stack runs alongside")
	assert.Equal(t, 2, m.runningTabs())
}

// dockRun starts a run of its own, unlocked, through runWatched.
func dockRun(m *Model, title string) {
	spec := &dockSpec{verb: title, title: title}
	run(m, m.runWatched(exec.Command("true"), "", "", spec, func([]daemonFailure) tea.Cmd { return nil }))
}

func TestANinthRunIsRefusedAndAFinishedTabMakesRoom(t *testing.T) {
	m, procs := dockModel(t)

	for i := range maxRuns {
		dockRun(m, fmt.Sprintf("run %d", i))
	}
	require.Len(t, *procs, maxRuns)

	dockRun(m, "one too many")
	assert.Len(t, *procs, maxRuns)
	assert.Contains(t, popupText(m), "8 commands are already running")

	press(m, "esc")
	oldest := m.dock.tabs[len(m.dock.tabs)-1]
	(*procs)[3].finish(nil)
	(*procs)[0].finish(nil)
	untilDock(t, m, func() bool { return m.runningTabs() == maxRuns-2 })

	dockRun(m, "room made")
	require.Len(t, m.dock.tabs, maxRuns)
	assert.NotContains(t, m.dock.tabs, oldest, "the oldest finished tab went")
	assert.Equal(t, "room made", m.activeTab().title)
}

func TestDStopsARunAskingFirstThenKills(t *testing.T) {
	m, procs := dockModel(t)
	press(m, "u", "t")
	require.Equal(t, dockView, m.currentView())
	tab, p := m.activeTab(), (*procs)[0]

	press(m, "d")
	assert.Contains(t, popupText(m), "Stop up default? Operations already sent to the daemon carry on.")
	assert.Empty(t, p.signals)

	press(m, "y")
	assert.Equal(t, []syscall.Signal{syscall.SIGINT}, p.signals)
	assert.Contains(t, dockText(m), "stopping")

	press(m, "d")
	assert.Equal(t, []syscall.Signal{syscall.SIGINT, syscall.SIGKILL}, p.signals)

	p.finish(errors.New("signal: killed"))
	untilDock(t, m, finished(tab))
	assert.Contains(t, dockText(m), "✗ stopped")
}

func TestDClosesAFinishedTabAndTheDockGoesWithTheLast(t *testing.T) {
	m, procs := dockModel(t)
	press(m, "u")
	(*procs)[0].finish(nil)
	untilDock(t, m, finished(m.activeTab()))

	press(m, "enter", "t")
	require.Equal(t, dockView, m.currentView())

	press(m, "d")
	assert.Empty(t, m.dock.tabs)
	assert.NotContains(t, dockText(m), "up default")
	assert.Equal(t, mainView, m.currentView(), "the focus goes back where it came from")

	press(m, "t")
	assert.Equal(t, mainView, m.currentView(), "t is bound only while there's a tab")
}

func TestSlashSearchesTheActiveTabAndSwitchingEndsIt(t *testing.T) {
	m, procs := dockModel(t)
	dockRun(m, "first")
	dockRun(m, "second")
	(*procs)[1].emit("alpha\nneedle\nomega\n")
	untilDock(t, m, func() bool { return len(m.activeTab().lines) == 3 })

	press(m, "t", "/")
	typeText(m, "needle")
	press(m, "enter")

	assert.Equal(t, dockView, m.currentView())
	assert.True(t, m.activeTab().pane.searching())
	assert.Contains(t, m.filterPrompt(), "1 of 1")

	press(m, "]")
	assert.False(t, m.filter.active)
	assert.False(t, m.dock.tabs[0].pane.searching())
	assert.Equal(t, "first", m.activeTab().title, "] steps to the older tab")
}

// The dock keeps main's parent: esc goes back to main, whose keys are its list's again.
func TestEscFromTheDockReturnsToMainWithItsParent(t *testing.T) {
	m, procs := dockModel(t)
	press(m, "u", "enter", "t")
	require.Equal(t, dockView, m.currentView())

	press(m, "u")
	assert.Len(t, *procs, 1, "the dock doesn't take its parent's keys")

	press(m, "esc")
	assert.Equal(t, mainView, m.currentView())
	assert.Equal(t, stacksView, m.mainParent)
}

func quits(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}

	switch msg := cmd().(type) {
	case tea.QuitMsg:
		return true
	case tea.BatchMsg:
		for _, cmd := range msg {
			if quits(cmd) {
				return true
			}
		}
	}

	return false
}

func TestQuitWithARunAsksThenInterruptsAndQuits(t *testing.T) {
	m, procs := dockModel(t)
	press(m, "u")

	press(m, "q")
	require.NotNil(t, m.topMenu())
	assert.Contains(t, popupText(m), "Commands are still running")

	press(m, "j", "enter")
	assert.Nil(t, m.topMenu())
	assert.True(t, m.dock.quitting)
	assert.Equal(t, []syscall.Signal{syscall.SIGINT}, (*procs)[0].signals)

	(*procs)[0].finish(errors.New("signal: interrupt"))
	msg := <-m.inbox
	for _, ok := msg.(dockExitMsg); !ok; _, ok = msg.(dockExitMsg) {
		msg = <-m.inbox
	}
	_, cmd := m.Update(msg)
	assert.True(t, quits(cmd), "quits once the last run has ended")
}

// A command that exits 0 on the SIGINT was still stopped, not done.
func TestARunStoppedByDIsStoppedWhateverItsExit(t *testing.T) {
	m, procs := dockModel(t)
	press(m, "u", "t", "d", "y")
	tab := m.activeTab()

	(*procs)[0].finish(nil)
	untilDock(t, m, finished(tab))

	assert.Equal(t, runStopped, tab.state)
	assert.Contains(t, dockText(m), "✗ stopped")
}

// Main entered from the dock by a click has the list for its parent, not the dock.
func TestClickingMainFromTheDockLeavesTheDock(t *testing.T) {
	m, _ := dockModel(t)
	press(m, "u", "t")
	require.Equal(t, dockView, m.currentView())

	d := m.dims()[mainView]
	m.click(mouseAt{x: (d.X0 + d.X1) / 2, y: (d.Y0 + d.Y1) / 2})

	assert.Equal(t, mainView, m.currentView())
	assert.Equal(t, stacksView, m.mainParent)
	assert.NotContains(t, m.focus, dockView)

	press(m, "esc")
	assert.Equal(t, stacksView, m.currentView())
}

// From the dock, the palette marks a key read-only by the list under it, as it does from main.
func TestThePaletteFromTheDockChecksTheListsRemote(t *testing.T) {
	pinned := testStack(t, t.TempDir(), "shop", "api")
	pinned.Remote = "pve01"
	m := start(t, options{
		compose: true, savedStacks: []*commands.ComposeStack{pinned}, remotes: pve01(),
		configure: func(c *config.UserConfig) {
			dockConfig(c)
			c.Remotes = map[string]config.RemoteConfig{"pve01": {ReadOnly: true}}
		},
	}, 140, 40)
	withFakeRuns(m)
	press(m, "0", "j", "1")
	require.Equal(t, stacksView, m.currentView())
	dockRun(m, "up shop")
	press(m, "t")
	require.Equal(t, dockView, m.currentView())

	assert.Regexp(t, `run an incus command +read-only`, openPaletteWith(m, "run an incus command"))
}

// Wait stops what never ends on its own, and waits for the rest.
func TestQuitWaitStopsAFollowingRun(t *testing.T) {
	m, procs := dockModel(t)
	press(m, "u")
	follow := &dockSpec{verb: "logs", title: "logs default", following: true}
	run(m, m.runWatched(exec.Command("tail", "-f", "/dev/null"), "", "", follow, func([]daemonFailure) tea.Cmd { return nil }))
	require.Len(t, *procs, 2)

	press(m, "q", "enter")

	assert.Empty(t, (*procs)[0].signals, "the verb is left to finish")
	assert.Equal(t, []syscall.Signal{syscall.SIGINT}, (*procs)[1].signals)
	assert.True(t, m.dock.quitting)
}

func TestTwoRunsKeepTheirOwnFooterStatus(t *testing.T) {
	m, procs := dockModel(t)
	dockRun(m, "up default")
	dockRun(m, "up shop")
	dockRun(m, "up shop")

	names := make([]string, 0, len(m.statuses))
	for _, status := range m.statuses {
		names = append(names, status.name)
	}
	assert.ElementsMatch(t, []string{"up default", "up shop", "up shop #2"}, names)

	(*procs)[0].finish(nil)
	untilDock(t, m, finished(m.dock.tabs[len(m.dock.tabs)-1]))
	assert.Len(t, m.statuses, 2)
}

func TestTerminalModeStillRunsOnTheTerminal(t *testing.T) {
	m, ran, _ := composeModel(t, options{})
	procs := withFakeRuns(m)

	press(m, "u")

	assert.Len(t, *ran, 1)
	assert.Empty(t, *procs)
	assert.Empty(t, m.dock.tabs)
}

func TestOEditsTheConfigOnTheTerminalInDockMode(t *testing.T) {
	t.Setenv("VISUAL", "myeditor")
	m, _ := dockModel(t)
	var ran []*exec.Cmd
	m.runOnTerminal = func(cmd *exec.Cmd, _ func(error), then func(error) tea.Cmd) tea.Cmd {
		ran = append(ran, cmd)
		return then(nil)
	}

	press(m, "O")

	assert.Len(t, ran, 1)
	assert.Empty(t, m.dock.tabs)
}

func TestFitStripKeepsTheActiveTabWhole(t *testing.T) {
	titles := []string{"up · alpha", "up · beta", "up · gamma", "up · delta"}

	got, first := fitStrip(titles, 3, 100)
	assert.Equal(t, titles, got)
	assert.Equal(t, 0, first)

	got, first = fitStrip(titles, 3, 20)
	assert.Equal(t, []string{"up · g…", "up · delta"}, got)
	assert.Equal(t, 2, first)

	got, first = fitStrip(titles, 1, 30)
	assert.Equal(t, 0, first)
	assert.Equal(t, "up · beta", got[1])
}

func TestStripLabelsNumberOnlyTabsTitledAlike(t *testing.T) {
	m, _ := dockModel(t)
	for _, title := range []string{"up shop", "up web", "up web", "logs"} {
		dockRun(m, title)
	}

	labels := make([]string, len(m.dock.tabs))
	for i := range m.dock.tabs {
		labels[i] = m.stripLabel(i)
	}
	assert.Equal(t, []string{"logs", "up web #2", "up web #1", "up shop"}, labels, "newest first")
}

// A number counts the open tabs titled alike, not every run so far.
func TestStripNumbersCountOnlyOpenTabs(t *testing.T) {
	m, procs := dockModel(t)
	dockRun(m, "up shop")
	dockRun(m, "up shop")
	(*procs)[0].finish(nil)
	untilDock(t, m, finished(m.dock.tabs[1]))
	m.removeTab(1)
	(*procs)[1].finish(nil)
	untilDock(t, m, finished(m.dock.tabs[0]))
	m.removeTab(0)

	dockRun(m, "up web")
	dockRun(m, "up shop")
	dockRun(m, "up shop")

	labels := make([]string, len(m.dock.tabs))
	for i := range m.dock.tabs {
		labels[i] = m.stripLabel(i)
	}
	assert.Equal(t, []string{"up shop #2", "up shop #1", "up web"}, labels)
}

// A tab keeps the number it opened with, and its footer status says the same one.
func TestAFooterStatusIsNumberedAsItsTab(t *testing.T) {
	m, procs := dockModel(t)
	dockRun(m, "up shop")
	dockRun(m, "up shop")
	(*procs)[0].finish(nil)
	untilDock(t, m, finished(m.dock.tabs[1]))
	m.removeTab(1)

	dockRun(m, "up shop")

	assert.Equal(t, "up shop #3", m.stripLabel(0))
	assert.Equal(t, "up shop #3", m.dock.tabs[0].status)
	assert.Equal(t, "up shop #2", m.stripLabel(1))
	assert.Equal(t, "up shop #2", m.dock.tabs[1].status)
}

func TestElapsed(t *testing.T) {
	assert.Equal(t, "0:41", elapsed(41*time.Second))
	assert.Equal(t, "12:05", elapsed(12*time.Minute+5*time.Second))
	assert.Equal(t, "1:00:01", elapsed(time.Hour+time.Second))
}

func TestARunsTerminalFollowsTheDocksWidth(t *testing.T) {
	m, procs := dockModel(t)
	press(m, "u")
	proc := (*procs)[0]
	d := m.dims()[dockView]
	w, _ := size(d)
	assert.Equal(t, w-2, proc.columns)

	m.Update(tea.WindowSizeMsg{Width: m.width + 20, Height: m.height})

	d = m.dims()[dockView]
	wider, _ := size(d)
	assert.Greater(t, wider, w)
	assert.Equal(t, wider-2, proc.columns)
}

func TestTheDocksFrameHoldsAroundUnicodeOutput(t *testing.T) {
	m, procs := dockModel(t)
	press(m, "u", "t")

	lines := []string{
		strings.Repeat("日本語", 40),
		strings.Repeat("e\u0301o\u0302\u0323", 60),
		strings.Repeat("👨‍👩‍👧‍👦👩🏽‍💻🇵🇱", 30),
		strings.Repeat("⚠️ ✔️ ", 40),
		strings.Repeat("a\u200bb\u2060", 60),
		"\x1b[31m" + strings.Repeat("日\t👍🏽", 30) + "\x1b[0m",
	}
	// A byte at a time, as a read can end inside a character.
	for _, b := range []byte(strings.Join(lines, "\n") + "\n") {
		(*procs)[0].emit(string([]byte{b}))
	}
	tab := m.activeTab()
	untilDock(t, m, func() bool { return len(tab.lines) == len(lines) })
	for i, line := range lines {
		assert.Equal(t, ansi.Strip(line), ansi.Strip(tab.lines[i]))
	}

	for _, width := range []int{140, 101, 84, 61, 100} {
		m.Update(tea.WindowSizeMsg{Width: width, Height: 40})
		for ox := range 4 {
			tab.pane.ox = ox
			// Not screen, which fits each line to the width itself.
			for y, row := range strings.Split(m.render(), "\n") {
				assert.Equal(t, width, ansi.StringWidth(row), "row %d of %d columns, scrolled %d: %q", y, width, ox, row)
			}
			d := m.dims()[dockView]
			w, _ := size(d)
			for _, row := range strings.Split(m.dockFrame(d), "\n") {
				assert.Equal(t, w, ansi.StringWidth(row), "the dock's row, scrolled %d: %q", ox, row)
			}
		}
	}
}

func TestYInTheDockCopiesTheOutputUncut(t *testing.T) {
	m, procs := dockModel(t)
	copied := filepath.Join(t.TempDir(), "copied")
	m.cfg.UserConfig.OS.CopyToClipboardCommand = "tee " + copied
	press(m, "u", "t")

	long := strings.Repeat("日本語 e\u0301 ", 60)
	(*procs)[0].emit("\x1b[31mfailed\x1b[0m\tshop\n" + long + "end\n")
	tab := m.activeTab()
	untilDock(t, m, func() bool { return len(tab.lines) == 2 })

	press(m, "y")

	got, err := os.ReadFile(copied)
	require.NoError(t, err)
	assert.Equal(t, ansi.Strip(tab.command)+"\nfailed\tshop\n"+long+"end\n", string(got))
	assert.Regexp(t, "^copied to clipboard: output of "+tab.status+" ", footer(m))
}

// dockScreenRun is a finished run for the goldens: lines, then err, 41 seconds in.
func dockScreenRun(t *testing.T, m *Model, title string, args []string, lines string, err error) {
	t.Helper()

	var procs []*fakeProcess
	m.spawn = fakeSpawn(&procs)
	clock := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	m.now = func() time.Time { return clock }

	spec := &dockSpec{verb: strings.Fields(title)[0], title: title}
	run(m, m.runWatched(exec.Command("incus-compose", args...), "", "", spec, func([]daemonFailure) tea.Cmd { return nil }))
	require.Len(t, procs, 1)

	tab := m.activeTab()
	procs[0].emit(lines)
	clock = clock.Add(41 * time.Second)
	procs[0].finish(err)
	untilDock(t, m, finished(tab))
}

func TestDockScreens(t *testing.T) {
	failed := exec.Command("sh", "-c", "exit 1").Run()
	up := func(t *testing.T, m *Model) {
		t.Helper()
		dockScreenRun(t, m, "up shop", []string{"up", "--detach", "--build"},
			"create network shop_default: done\ncreate instance shop-web-1: done\nstart instance shop-web-1: done\n", nil)
	}
	build := func(t *testing.T, m *Model) {
		t.Helper()
		dockScreenRun(t, m, "build web", []string{"build", "web"}, "STEP 1/3: FROM alpine\nError: no such file: app.conf\n", failed)
	}

	cases := []struct {
		golden        string
		width, height int
		runs          []func(*testing.T, *Model)
		keys          []string
	}{
		{golden: "dock-140x40", width: 140, height: 40, runs: []func(*testing.T, *Model){up}},
		{golden: "dock-two-tabs-140x40", width: 140, height: 40, runs: []func(*testing.T, *Model){up, build}},
		{golden: "dock-hidden-140x40", width: 140, height: 40, runs: []func(*testing.T, *Model){up}, keys: []string{"t", "t"}},
		{golden: "dock-switcher-140x40", width: 140, height: 40, runs: []func(*testing.T, *Model){up, build}, keys: []string{"T"}},
		{golden: "dock-focused-140x40", width: 140, height: 40, runs: []func(*testing.T, *Model){up}, keys: []string{"t"}},
		{golden: "dock-full-140x40", width: 140, height: 40, runs: []func(*testing.T, *Model){up, build}, keys: []string{"+", "+", "t"}},
		{golden: "dock-portrait-84x50", width: 84, height: 50, runs: []func(*testing.T, *Model){up}},
		{golden: "dock-small-60x14", width: 60, height: 14, runs: []func(*testing.T, *Model){up}},
		{
			golden: "dock-strip-overflow-90x30", width: 90, height: 30,
			runs: []func(*testing.T, *Model){
				func(t *testing.T, m *Model) {
					t.Helper()
					for _, name := range []string{"storefront", "warehouse", "accounting", "monitoring"} {
						dockScreenRun(t, m, "up "+name, []string{"up", "--detach", "--build"}, "", nil)
					}
				},
				build,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.golden, func(t *testing.T) {
			m := start(t, options{fixture: true, configure: dockConfig}, tc.width, tc.height)
			for _, run := range tc.runs {
				run(t, m)
			}
			press(m, tc.keys...)

			assertGolden(t, tc.golden, goldenScreen(m))
		})
	}
}

func TestMFollowsLogsInATabWhileUpRunsOnTheSameStack(t *testing.T) {
	m, procs := dockModel(t)

	press(m, "M")
	require.Len(t, *procs, 1)
	assert.Equal(t, "--follow", (*procs)[0].cmd.Args[len((*procs)[0].cmd.Args)-1])
	assert.Equal(t, stacksView, m.currentView(), "the focus stays where it was")
	assert.Contains(t, dockText(m), "logs default")

	press(m, "u")
	require.Len(t, *procs, 2, "following takes no lock")
	assert.Empty(t, m.popups)
}

func TestDStopsAFollowingRunWithoutAsking(t *testing.T) {
	m, procs := dockModel(t)
	press(m, "M", "t")
	require.Equal(t, dockView, m.currentView())

	press(m, "d")

	assert.Empty(t, m.popups)
	assert.Equal(t, []syscall.Signal{syscall.SIGINT}, (*procs)[0].signals)

	(*procs)[0].finish(nil)
	untilDock(t, m, finished(m.dock.tabs[0]))
	assert.Contains(t, dockText(m), "✓ stopped", "stopping is how a follow ends")
}

func TestRRunsAFinishedTabAgainInItsPlace(t *testing.T) {
	m, procs := dockModel(t)
	press(m, "u", "t")
	old := m.activeTab()

	press(m, "r")
	assert.Empty(t, m.popups, "a running tab has nothing to run again")

	(*procs)[0].finish(errors.New("exit status 1"))
	untilDock(t, m, finished(old))

	press(m, "r")
	require.Len(t, m.popups, 1)
	assert.Contains(t, ansi.Strip(m.popups[0].message), "Run `incus-compose up --detach --build` again? Stack default, on "+m.incus.RemoteName())
	require.Len(t, *procs, 1)

	press(m, "y")
	require.Len(t, *procs, 2)
	first, second := (*procs)[0].cmd, (*procs)[1].cmd
	assert.NotSame(t, first, second)
	assert.Equal(t, first.Args, second.Args)
	assert.Equal(t, first.Dir, second.Dir)
	assert.Equal(t, first.Env, second.Env)

	require.Len(t, m.dock.tabs, 1)
	assert.NotSame(t, old, m.activeTab())
	assert.Equal(t, 1, m.activeTab().n, "it takes the old tab's number too")
	assert.Equal(t, dockView, m.currentView())

	(*procs)[1].finish(nil)
	untilDock(t, m, finished(m.activeTab()))
	press(m, "r", "y")
	assert.Len(t, *procs, 3, "a second run can be run again")
}

func TestRKeepsTheTabWhenTheStackIsBusy(t *testing.T) {
	m, procs := dockModel(t)
	press(m, "u")
	old := m.activeTab()
	(*procs)[0].finish(nil)
	untilDock(t, m, finished(old))
	press(m, "S", "t", "]")
	require.Same(t, old, m.activeTab())

	press(m, "r", "y")

	assert.Contains(t, popupText(m), "`start` is still running on default")
	assert.Len(t, *procs, 2)
	assert.Contains(t, m.dock.tabs, old)
}

func TestRFollowsLogsAgainWithoutAsking(t *testing.T) {
	m, procs := dockModel(t)
	press(m, "M", "t", "d")
	(*procs)[0].finish(nil)
	untilDock(t, m, finished(m.activeTab()))

	press(m, "r")

	assert.Empty(t, m.popups)
	assert.Len(t, *procs, 2)
	assert.True(t, m.activeTab().running())
}

// The tab's remote decides, not the session's or the selected stack's.
func TestRIsRefusedOnTheTabsReadOnlyRemote(t *testing.T) {
	m, procs := dockModel(t)
	press(m, "u", "t")
	tab := m.activeTab()
	(*procs)[0].finish(nil)
	untilDock(t, m, finished(tab))

	tab.remote = "pve01"
	m.cfg.UserConfig.Remotes = map[string]config.RemoteConfig{"pve01": {ReadOnly: true}}
	press(m, "r")

	assert.Contains(t, popupText(m), "pve01")
	assert.NotContains(t, popupText(m), "again?")
	assert.Len(t, *procs, 1)
}

func TestRKeepsTheTabsSlotAndNumberAmongAlikeOnes(t *testing.T) {
	m, procs := dockModel(t)
	for i := range 2 {
		press(m, "u")
		(*procs)[i].finish(nil)
		untilDock(t, m, finished(m.activeTab()))
	}
	newer := m.dock.tabs[0]

	press(m, "t", "]", "r", "y")

	require.Len(t, *procs, 3)
	require.Len(t, m.dock.tabs, 2)
	assert.Same(t, newer, m.dock.tabs[0])
	assert.Same(t, m.dock.tabs[1], m.activeTab())
	assert.Equal(t, 1, m.activeTab().n)
	assert.Contains(t, dockText(m), "up default #2 - up default #1")
}

// The palette marks r by the tab's remote, as pressing it is refused by it.
func TestThePaletteMarksTheDocksKeysByTheTabsRemote(t *testing.T) {
	m, procs := dockModel(t)
	press(m, "u", "t")
	tab := m.activeTab()
	(*procs)[0].finish(nil)
	untilDock(t, m, finished(tab))

	tab.remote = "pve01"
	m.cfg.UserConfig.Remotes = map[string]config.RemoteConfig{"pve01": {ReadOnly: true}}
	press(m, "ctrl+p", "a", "g", "a", "i", "n")

	assert.Contains(t, popupText(m), "read-only")
}

// A read-only session doesn't stop it either: the tab's remote is the one that counts.
func TestRStaysOnTheTabsRemoteAfterASwitch(t *testing.T) {
	m := start(t, options{
		compose: true, localStack: testStack(t, t.TempDir(), "default", "web"), remotes: pve01(),
		configure: func(c *config.UserConfig) {
			dockConfig(c)
			c.Remotes = map[string]config.RemoteConfig{"pve01": {ReadOnly: true}}
		},
	}, 140, 40)
	procs := withFakeRuns(m)
	home := m.incus.RemoteName()

	press(m, "1", "u")
	require.Len(t, *procs, 1)
	(*procs)[0].finish(nil)
	untilDock(t, m, finished(m.activeTab()))

	rerun := func() *exec.Cmd {
		t.Helper()
		before := len(*procs)

		// A rerun leaves the dock focused, where t would hide it.
		if !m.dockFocused() {
			press(m, "t")
		}
		press(m, "r")
		require.Len(t, m.popups, 1)
		require.Contains(t, ansi.Strip(m.popups[0].message), "Stack default, on "+home)
		press(m, "y")
		require.Len(t, *procs, before+1)
		require.Len(t, m.dock.tabs, 1)

		p := (*procs)[before]
		p.finish(nil)
		untilDock(t, m, finished(m.activeTab()))

		return p.cmd
	}

	run(m, m.switchToRemote("pve01"))
	require.Equal(t, "pve01", m.incus.RemoteName())

	cmd := rerun()
	assert.Equal(t, (*procs)[0].cmd.Dir, cmd.Dir)
	assert.Equal(t, home, lastEnv(cmd, "INCUS_REMOTE"))
	assert.Equal(t, home, m.activeTab().remote)
	assert.Equal(t, "up default@"+home, m.activeTab().title, "the tab says it's elsewhere now")

	run(m, m.switchToRemote(home))
	assert.Equal(t, home, lastEnv(rerun(), "INCUS_REMOTE"))
	assert.Equal(t, "up default", m.activeTab().title)
}

func TestARefusedRerunNamesTheStacksRemoteAsSeenNow(t *testing.T) {
	m := start(t, options{
		compose: true, localStack: testStack(t, t.TempDir(), "default", "web"), remotes: pve01(),
		configure: dockConfig,
	}, 140, 40)
	procs := withFakeRuns(m)
	home := m.incus.RemoteName()

	press(m, "1", "u")
	(*procs)[0].finish(nil)
	untilDock(t, m, finished(m.activeTab()))
	press(m, "u", "t", "]")
	run(m, m.switchToRemote("pve01"))

	press(m, "r", "y")

	require.Len(t, *procs, 2)
	assert.Contains(t, popupText(m), "`up` is still running on default on "+home)
}

// lastEnv is name's value for the child: exec.Cmd keeps the last of a duplicate.
func lastEnv(cmd *exec.Cmd, name string) string {
	value := ""
	for _, entry := range cmd.Env {
		if v, ok := strings.CutPrefix(entry, name+"="); ok {
			value = v
		}
	}

	return value
}

// switcherModel has three finished tabs, newest first: restart shop, build web, up shop.
func switcherModel(t *testing.T) *Model {
	t.Helper()

	m := start(t, options{fixture: true, configure: dockConfig}, 140, 40)
	dockScreenRun(t, m, "up shop", []string{"up", "--detach", "--build"}, "", nil)
	dockScreenRun(t, m, "build web", []string{"build", "web"}, "", exec.Command("sh", "-c", "exit 1").Run())
	dockScreenRun(t, m, "restart shop", []string{"restart"}, "", nil)

	return m
}

func switcherTitles(m *Model) []string {
	mn := m.topMenu()
	titles := make([]string, 0, len(mn.list.shown))
	for _, i := range mn.list.shown {
		titles = append(titles, ansi.Strip(mn.items[i].labelColumns[1]))
	}

	return titles
}

func TestTListsTheDocksTabsWithStatusAndCommand(t *testing.T) {
	m := switcherModel(t)
	press(m, "t", "]", "esc")

	press(m, "T")

	shown := popupText(m)
	assert.Regexp(t, `✓ 0:41 +restart shop +restart `, shown)
	assert.Regexp(t, `✗ exit 1 +build web +build web `, shown)
	assert.Regexp(t, `✓ 0:41 +up shop +up --detach --build `, shown)
	assert.Equal(t, []string{"restart shop", "build web", "up shop"}, switcherTitles(m))
	assert.Equal(t, "build web", ansi.Strip(m.topMenu().selectedItem().labelColumns[1]), "the tab on show is preselected")
	assert.Contains(t, screen(m)[39], "go to: ")

	press(m, "tab")
	assert.Len(t, switcherTitles(m), 3, "tab does nothing")

	press(m, "esc")
	assert.Empty(t, m.popups)
	assert.Equal(t, instancesView, m.currentView())
}

func TestTMarksARunningTab(t *testing.T) {
	m := switcherModel(t)
	m.dock.tabs[0].state = runRunning

	press(m, "T")

	assert.Regexp(t, `● running \d+:\d\d +restart shop`, popupText(m))
}

func TestTypingInTheSwitcherFiltersByTitleAndCommandInDockOrder(t *testing.T) {
	m := switcherModel(t)

	press(m, "T")
	typeText(m, "shop")
	assert.Equal(t, []string{"restart shop", "up shop"}, switcherTitles(m))

	press(m, "esc", "T")
	typeText(m, "detach")
	assert.Equal(t, []string{"up shop"}, switcherTitles(m))

	press(m, "esc", "T")
	typeText(m, "compose")
	assert.Empty(t, switcherTitles(m), "every row has the binary's name")
}

func TestEnterInTheSwitcherShowsAndFocusesAHiddenDockOnTheTab(t *testing.T) {
	m := switcherModel(t)
	press(m, "t", "t")
	require.False(t, dockDrawn(m))

	press(m, "T")
	typeText(m, "up shop")
	press(m, "enter")

	assert.Empty(t, m.popups)
	assert.True(t, dockDrawn(m))
	assert.Equal(t, dockView, m.currentView())
	assert.Equal(t, "up shop", m.activeTab().title)
	assert.False(t, m.cfg.DockHidden())
}

func TestTheSwitcherSaysSoWhenItsTabHasGone(t *testing.T) {
	m := switcherModel(t)
	press(m, "T")
	typeText(m, "build")

	m.removeTab(1)
	press(m, "enter")

	assert.Contains(t, popupText(m), "build web isn't listed any more.")
}

func TestTIsUnboundWithoutATab(t *testing.T) {
	m, _ := dockModel(t)

	press(m, "T")

	assert.Empty(t, m.popups)
}

func TestTIsRefusedOverAPopupAndTypedIntoAPrompt(t *testing.T) {
	m := switcherModel(t)

	press(m, "x", "T")
	assert.Equal(t, m.tr.MenuTitle, m.popups[0].title)

	press(m, "esc", "/", "T")
	assert.Empty(t, m.popups)
	assert.Equal(t, "T", m.filter.input.Value())
}
