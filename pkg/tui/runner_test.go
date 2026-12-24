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
	proc, err := spawnProcess(exec.Command("sh", "-c", script), out, 80)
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

func TestARunKeepsColourAndStripsOtherEscapeSequences(t *testing.T) {
	lines, _, err := runScript(t, `printf 'a\033]52;c;aGVsbG8=\007b\033[31mc\033[0m\033]0;title\033\\d\n'`)

	require.NoError(t, err)
	assert.Equal(t, []string{"ab\x1b[31mc\x1b[0md\x1b[0m"}, lines)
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

// The sequences are the ones incus-compose's progress block is painted with.
func TestARunRedrawsAProgressBlockInPlace(t *testing.T) {
	const hide, show, erase = "\x1b[?25l", "\x1b[?25h", "\x1b[2K"

	out := &runOutput{}
	step := func(written string, want ...string) {
		t.Helper()
		_, _ = out.Write([]byte(written))
		lines, _, ok := out.take()
		require.True(t, ok)
		assert.Equal(t, want, lines)
	}

	step("pulling\n", "pulling")
	step(hide+"\x1b[1G"+erase+"[+] up 0/2\n"+erase+" - web\n"+erase+" - db\n"+show,
		"pulling", "[+] up 0/2", " - web", " - db")
	step(hide+"\x1b[3A\x1b[1G"+erase+"[+] up 1/2\n\n"+erase+" \x1b[32m+\x1b[0m db\n"+show,
		"pulling", "[+] up 1/2", " - web", " \x1b[32m+\x1b[0m db\x1b[0m")
	// A block a row shorter.
	step(hide+"\x1b[3A\x1b[1G"+erase+"[+] up 2/2\n"+erase+" + web\n"+erase+"\n\x1b[1A"+show,
		"pulling", "[+] up 2/2", " + web")
	// A log line above it, the block cleared and painted again.
	step(hide+"\x1b[2A\x1b[1G"+erase+"\n"+erase+"\n\x1b[2A\x1b[1G"+show+"a warning\n"+
		hide+"\x1b[1G"+erase+"[+] up 2/2\n"+erase+" + web\n"+show,
		"pulling", "a warning", "[+] up 2/2", " + web")
}

func TestTheCursorStopsAtTheFirstLine(t *testing.T) {
	out := &runOutput{}
	_, _ = out.Write([]byte("a\nb\nc\x1b[99Ax\n"))

	lines, _, _ := out.take()
	assert.Equal(t, []string{"x", "b", "c"}, lines)
}

func TestAColourLeftOpenEndsWithItsLine(t *testing.T) {
	out := &runOutput{}
	_, _ = out.Write([]byte("\x1b[31mred\nplain\n"))

	lines, _, _ := out.take()
	assert.Equal(t, []string{"\x1b[31mred" + reset, "plain"}, lines)
}

func TestARunHasATerminalAsWideAsTheDock(t *testing.T) {
	out := &runOutput{}
	proc, err := spawnProcess(exec.Command("sh", "-c", `test -t 1 && test -t 2 && ! test -t 0 && stty size <&1; echo ready; for i in $(seq 200); do [ "$(stty size <&2)" = "500 61" ] && echo resized && break; sleep 0.02; done`), out, 47)
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		out.mutex.Lock()
		defer out.mutex.Unlock()

		return len(out.lines) == 2
	}, 5*time.Second, 10*time.Millisecond)

	proc.resize(61)

	require.NoError(t, proc.wait())
	lines, _, _ := out.take()
	assert.Equal(t, []string{"500 47", "ready", "resized"}, lines)

	proc.resize(80) // after its end: nothing to resize
}

// macOS drops what's unread when the last tty closes.
func TestARunsLastLinesSurviveItsExit(t *testing.T) {
	for range 50 {
		lines, _, err := runScript(t, `i=0; while [ $i -lt 300 ]; do echo $i; i=$((i+1)); done`)

		require.NoError(t, err)
		require.Len(t, lines, 300)
	}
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
	proc, err := spawnProcess(exec.Command("sh", "-c", `sleep 30 & echo $!; wait`), out, 80)
	require.NoError(t, err)
	pid := grandchild(t, out)

	proc.signal(syscall.SIGTERM)

	require.Error(t, proc.wait())
	require.Eventually(t, gone(pid), 5*time.Second, 10*time.Millisecond)
}

// A grandchild left holding the tty keeps the run open no longer than runDrainLimit.
func TestAGrandchildHoldingTheTTYDoesNotHoldTheRun(t *testing.T) {
	out := &runOutput{}
	proc, err := spawnProcess(exec.Command("sh", "-c", `sleep 30 & echo $!`), out, 80)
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
	run(m, m.runWatched(cmd, "", "", &dockSpec{verb: "build", title: "build web", lock: "web"}, func([]daemonFailure) tea.Cmd { return nil }))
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
	run(m, m.runWatched(cmd, "", "", &dockSpec{verb: "up", title: "up shop"}, func([]daemonFailure) tea.Cmd { return nil }))
	pid := grandchild(t, m.activeTab().out)

	m.stopRuns()

	<-m.activeTab().exited
	require.Eventually(t, gone(pid), 5*time.Second, 10*time.Millisecond)
}
