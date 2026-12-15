package tui

import (
	"errors"
	"io"
	"os/exec"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/charmbracelet/x/ansi/parser"
)

const (
	// runKillAfter is how long an interrupted run has before SIGKILL.
	runKillAfter = 5 * time.Second
	// runDrainLimit: a grandchild holding the pipe open can't keep a run going.
	runDrainLimit = 500 * time.Millisecond
	// runCoalesce gathers a run's writes into one message to the loop.
	runCoalesce   = 50 * time.Millisecond
	runLineLimit  = 4096
	runLinesLimit = 5000
)

// process is a run's child, started.
type process interface {
	// wait blocks until the child has exited and its output is in.
	wait() error
	// signal signals the child's process group.
	signal(sig syscall.Signal)
}

type childProcess struct{ cmd *exec.Cmd }

// spawnProcess starts cmd in a session of its own, so a signal to its group
// reaches whatever it started too, and no child can open the terminal
// lazyincus is drawing on: stdin is /dev/null, stdout and stderr one pipe.
func spawnProcess(cmd *exec.Cmd, out io.Writer) (process, error) {
	cmd.Stdin = nil
	cmd.Stdout, cmd.Stderr = out, out
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.WaitDelay = runDrainLimit
	// incus-compose drops colour on NO_COLOR being set at all.
	cmd.Env = append(cmd.Environ(), "NO_COLOR=1")

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	return &childProcess{cmd: cmd}, nil
}

func (c *childProcess) wait() error {
	err := c.cmd.Wait()
	// The child exited 0; only a grandchild still held the pipe.
	if errors.Is(err, exec.ErrWaitDelay) {
		return nil
	}

	return err
}

// signal: the group's ID is the child's, as the leader of its session.
func (c *childProcess) signal(sig syscall.Signal) {
	_ = syscall.Kill(-c.cmd.Process.Pid, sig)
}

// runOutput is a run's output as lines, escape sequences stripped; Write
// runs on exec's copying goroutine, take on the loop.
type runOutput struct {
	mutex sync.Mutex
	lines []string
	// dropped is how many lines went off the front for runLinesLimit.
	dropped int
	line    []byte
	// overwrite: a lone \r went by, so the next text replaces line.
	overwrite bool
	state     parser.State
	char      []byte
	charLen   int
	changed   bool
	nudge     func()
}

func (o *runOutput) Write(p []byte) (int, error) {
	o.mutex.Lock()
	for _, b := range p {
		o.feed(b)
	}
	o.changed = true
	o.mutex.Unlock()

	if o.nudge != nil {
		o.nudge()
	}

	return len(p), nil
}

// feed is ansi.Strip a byte at a time, the parser's state kept between writes.
func (o *runOutput) feed(b byte) {
	if o.state == parser.Utf8State {
		o.char = append(o.char, b)
		if len(o.char) == o.charLen {
			o.text(o.char)
			o.state = parser.GroundState
		}

		return
	}

	state, action := parser.Table.Transition(o.state, b)
	o.state = state

	switch action {
	case parser.CollectAction:
		if state == parser.Utf8State {
			o.char, o.charLen = append(o.char[:0], b), utf8Len(b)
			if o.charLen < 2 {
				o.state = parser.GroundState
			}
		}
	case parser.PrintAction:
		o.text([]byte{b})
	case parser.ExecuteAction:
		switch b {
		case '\n':
			o.endLine()
		case '\r':
			o.overwrite = true
		case '\t':
			o.text([]byte{b})
		}
	}
}

func utf8Len(b byte) int {
	switch {
	case b >= 0xc0 && b <= 0xdf:
		return 2
	case b >= 0xe0 && b <= 0xef:
		return 3
	case b >= 0xf0 && b <= 0xf7:
		return 4
	}

	return 0
}

func (o *runOutput) text(b []byte) {
	if o.overwrite {
		o.line, o.overwrite = o.line[:0], false
	}

	if len(o.line)+len(b) <= runLineLimit {
		o.line = append(o.line, b...)
	}
}

func (o *runOutput) endLine() {
	o.lines = append(o.lines, string(o.line))
	o.line, o.overwrite = o.line[:0], false

	// Trimmed in batches, so a long run doesn't copy the lines on every one.
	if len(o.lines) >= 2*runLinesLimit {
		n := len(o.lines) - runLinesLimit
		o.dropped += n
		o.lines = slices.Clone(o.lines[n:])
	}
}

// take is the last runLinesLimit lines, the one being written included,
// and how many went before them; ok is false when nothing has changed.
func (o *runOutput) take() (lines []string, dropped int, ok bool) {
	o.mutex.Lock()
	defer o.mutex.Unlock()

	if !o.changed {
		return nil, 0, false
	}
	o.changed = false

	lines = slices.Clone(o.lines)
	if len(o.line) > 0 {
		lines = append(lines, string(o.line))
	}

	start := max(len(lines)-runLinesLimit, 0)

	return lines[start:], o.dropped + start, true
}

// notifier gathers a run's writes into one message at a time: pending is
// set while one waits for the loop, which clears it before it takes.
type notifier struct {
	nudges  chan struct{}
	pending atomic.Bool
}

func newNotifier() *notifier {
	return &notifier{nudges: make(chan struct{}, 1)}
}

func (n *notifier) nudge() {
	select {
	case n.nudges <- struct{}{}:
	default:
	}
}

// run sends after each burst of writes until stop closes, or send fails.
func (n *notifier) run(delay time.Duration, send func() bool, stop <-chan struct{}) {
	for {
		select {
		case <-n.nudges:
		case <-stop:
			return
		}

		select {
		case <-time.After(delay):
		case <-stop:
			return
		}

		if n.pending.CompareAndSwap(false, true) && !send() {
			return
		}
	}
}
