package tui

import (
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runScript runs script in sh through the runner, to its end.
func runScript(t *testing.T, script string) ([]string, int, error) {
	t.Helper()

	out := &runOutput{}
	proc, err := spawnProcess(exec.Command("sh", "-c", script), out)
	require.NoError(t, err)

	err = proc.wait()
	lines, dropped, _ := out.take()

	return lines, dropped, err
}

func TestARunKeepsItsLinesAndExitStatus(t *testing.T) {
	lines, _, err := runScript(t, `printf "a\nb\rc"; exit 3`)

	assert.Equal(t, []string{"a", "c"}, lines, "a lone \\r overwrites the line")
	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr)
	assert.Equal(t, 3, exitErr.ExitCode())
}

func TestARunMergesStderrInOrder(t *testing.T) {
	lines, _, err := runScript(t, `echo out; echo err >&2; echo out again`)

	require.NoError(t, err)
	assert.Equal(t, []string{"out", "err", "out again"}, lines)
}

func TestARunStripsEscapeSequences(t *testing.T) {
	lines, _, err := runScript(t, `printf 'a\033]52;c;aGVsbG8=\007b\033[31mc\033[0m\033]0;title\033\\d\n'`)

	require.NoError(t, err)
	assert.Equal(t, []string{"abcd"}, lines)
}

// A sequence split between two writes is still stripped whole.
func TestAnEscapeSplitBetweenWritesIsStripped(t *testing.T) {
	out := &runOutput{}
	_, _ = out.Write([]byte("a\x1b]52;c;aGVs"))
	_, _ = out.Write([]byte("bG8=\x07b ü\xc3"))
	_, _ = out.Write([]byte("\xbc\n"))

	lines, _, _ := out.take()
	assert.Equal(t, []string{"ab üü"}, lines)
}

func TestARunCapsItsLinesAndTheirCount(t *testing.T) {
	lines, dropped, err := runScript(t, `head -c 10000 /dev/zero | tr '\0' x; echo; i=0; while [ $i -lt 12000 ]; do echo $i; i=$((i+1)); done`)

	require.NoError(t, err)
	require.Len(t, lines, runLinesLimit)
	assert.Equal(t, 12001-runLinesLimit, dropped)
	assert.Equal(t, "7000", lines[0])
	assert.Equal(t, "11999", lines[len(lines)-1])

	long, _, err := runScript(t, `head -c 10000 /dev/zero | tr '\0' x`)
	require.NoError(t, err)
	assert.Len(t, long[0], runLineLimit)
}

// grandchild starts a background sleep under sh and returns its pid.
func grandchild(t *testing.T, out *runOutput) int {
	t.Helper()

	var pid int
	require.Eventually(t, func() bool {
		out.mutex.Lock()
		defer out.mutex.Unlock()

		if len(out.lines) == 0 {
			return false
		}
		pid, _ = strconv.Atoi(out.lines[0])

		return pid > 0
	}, 5*time.Second, 10*time.Millisecond)

	return pid
}

func gone(pid int) func() bool {
	return func() bool { return errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) }
}

// A stop reaches what the command started: without a group of its own,
// signalling -pid would reach nothing and the sleep would live on.
func TestStoppingARunStopsItsGrandchildren(t *testing.T) {
	out := &runOutput{}
	proc, err := spawnProcess(exec.Command("sh", "-c", `sleep 30 & echo $!; wait`), out)
	require.NoError(t, err)
	pid := grandchild(t, out)

	proc.signal(syscall.SIGTERM)

	require.Error(t, proc.wait())
	require.Eventually(t, gone(pid), 5*time.Second, 10*time.Millisecond)
}

// A grandchild left holding the pipe keeps the run open no longer than runDrainLimit.
func TestAGrandchildHoldingThePipeDoesNotHoldTheRun(t *testing.T) {
	out := &runOutput{}
	proc, err := spawnProcess(exec.Command("sh", "-c", `sleep 30 & echo $!`), out)
	require.NoError(t, err)
	pid := grandchild(t, out)
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })

	started := time.Now()
	require.NoError(t, proc.wait())
	assert.Less(t, time.Since(started), 5*time.Second)
}

// A command that ignores SIGINT is killed by the second step: here d, then the timer.
func TestARunIgnoringSIGINTIsKilled(t *testing.T) {
	m, _ := dockModel(t)
	m.spawn = spawnProcess

	var ticks []tea.Msg
	m.after = func(_ time.Duration, msg tea.Msg) tea.Cmd {
		if _, ok := msg.(dockKillMsg); ok {
			ticks = append(ticks, msg)
		}
		return nil
	}

	cmd := exec.Command("sh", "-c", `trap "" INT; echo ready; sleep 30`)
	run(m, m.runWatched(cmd, "", "", &dockSpec{verb: "build", title: "build · web", lock: "web"}, func([]daemonFailure) tea.Cmd { return nil }))
	tab := m.activeTab()
	untilDock(t, m, func() bool { return strings.Contains(strings.Join(tab.lines, "\n"), "ready") })

	press(m, "t", "d", "y")
	require.Len(t, ticks, 1)
	assert.Equal(t, runStopping, tab.state)

	select {
	case <-tab.exited:
		t.Fatal("SIGINT ended a command that ignores it")
	case <-time.After(200 * time.Millisecond):
	}

	_, next := m.Update(ticks[0])
	run(m, next)
	untilDock(t, m, func() bool { return !tab.running() })
	assert.Equal(t, runStopped, tab.state)
}

// Quitting with a run going ends it, and the group with it.
func TestStopRunsEndsWhatIsStillRunning(t *testing.T) {
	m, _ := dockModel(t)
	m.spawn = spawnProcess

	cmd := exec.Command("sh", "-c", `sleep 30 & echo $!; wait`)
	run(m, m.runWatched(cmd, "", "", &dockSpec{verb: "up", title: "up · shop"}, func([]daemonFailure) tea.Cmd { return nil }))
	pid := grandchild(t, m.activeTab().out)

	m.stopRuns()

	<-m.activeTab().exited
	require.Eventually(t, gone(pid), 5*time.Second, 10*time.Millisecond)
}
