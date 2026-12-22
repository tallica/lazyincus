package tui

import (
	"io"
	"math"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/charmbracelet/x/ansi/parser"
	"github.com/creack/pty"
)

const (
	// runKillAfter is how long an interrupted run has before SIGKILL.
	runKillAfter = 5 * time.Second
	// runDrainLimit: a grandchild holding the tty open can't keep a run going.
	runDrainLimit = 500 * time.Millisecond
	// runCoalesce gathers a run's writes into one message to the loop.
	runCoalesce = 50 * time.Millisecond
	// runRows is taller than any dock: a tab scrolls, so nothing needs leaving out.
	runRows       = 500
	runLineLimit  = 4096
	runLinesLimit = 5000
	// runParamsLimit bounds a control sequence; a longer one is dropped.
	runParamsLimit = 64
)

// process is a run's child, started.
type process interface {
	// wait blocks until the child has exited and its output is in.
	wait() error
	// signal signals the child's process group.
	signal(sig syscall.Signal)
	resize(columns int)
}

type childProcess struct {
	cmd *exec.Cmd
	// drained closes once the child's output has all been read.
	drained chan struct{}
	tty     *os.File

	// mutex keeps a resize off a master that has been closed.
	mutex  sync.Mutex
	master *os.File
}

// spawnProcess starts cmd in a session of its own, so a signal to its group
// reaches whatever it started too, and no child can open the terminal
// lazyincus is drawing on. Its stdout and stderr are a pty columns wide, for
// the progress it shows people; stdin is /dev/null, as nothing can answer it.
func spawnProcess(cmd *exec.Cmd, out io.Writer, columns int) (process, error) {
	master, tty, err := pty.Open()
	if err != nil {
		return nil, err
	}

	c := &childProcess{cmd: cmd, drained: make(chan struct{}), tty: tty, master: master}
	c.resize(columns)

	cmd.Stdin = nil
	cmd.Stdout, cmd.Stderr = tty, tty
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	if err := cmd.Start(); err != nil {
		_ = tty.Close()
		_ = master.Close()

		return nil, err
	}

	go func() {
		defer close(c.drained)
		// Ends in EIO on Linux, EOF on macOS, once nothing holds the tty.
		_, _ = io.Copy(out, master)

		c.mutex.Lock()
		defer c.mutex.Unlock()
		_ = c.master.Close()
		c.master = nil
	}()

	return c, nil
}

func (c *childProcess) wait() error {
	err := c.cmd.Wait()
	// Held until now: macOS can drop unread output once the last tty is closed.
	_ = c.tty.Close()

	select {
	case <-c.drained:
	case <-time.After(runDrainLimit):
	}

	return err
}

func (c *childProcess) resize(columns int) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.master != nil {
		_ = pty.Setsize(c.master, &pty.Winsize{Rows: runRows, Cols: uint16(min(max(columns, 1), math.MaxUint16))}) //nolint:gosec // bounded
	}
}

// signal: the group's ID is the child's, as the leader of its session.
func (c *childProcess) signal(sig syscall.Signal) {
	_ = syscall.Kill(-c.cmd.Process.Pid, sig)
}

// runOutput is a run's output as lines. Of the escape sequences it keeps
// colours, follows those that redraw a block of whole lines, and strips the
// rest. Write runs on the copying goroutine, take on the loop.
type runOutput struct {
	mutex sync.Mutex
	lines []string
	// dropped is how many lines went off the front for runLinesLimit.
	dropped int
	// line is the cursor's, up rows above the end of lines.
	line []byte
	up   int
	// overwrite: the cursor is back at the line's start, so the next text replaces it.
	overwrite bool
	// params is the CSI sequence being read, without its final byte.
	params  []byte
	state   parser.State
	char    []byte
	charLen int
	changed bool
	nudge   func()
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

// feed parses a byte at a time, the state kept between writes.
func (o *runOutput) feed(b byte) {
	if o.state == parser.Utf8State {
		o.char = append(o.char, b)
		if len(o.char) == o.charLen {
			o.text(o.char)
			o.state = parser.GroundState
		}

		return
	}

	from := o.state
	state, action := parser.Table.Transition(from, b)
	o.state = state

	switch action {
	case parser.ClearAction:
		o.params = o.params[:0]
	case parser.PrefixAction, parser.ParamAction:
		o.param(b)
	case parser.DispatchAction:
		switch from {
		case parser.CsiEntryState, parser.CsiParamState, parser.CsiIntermediateState:
			o.control(b)
		}
	case parser.CollectAction:
		if state != parser.Utf8State {
			o.param(b)
		}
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

func (o *runOutput) param(b byte) {
	if len(o.params) < runParamsLimit {
		o.params = append(o.params, b)
	}
}

func (o *runOutput) control(final byte) {
	params := string(o.params)
	if strings.Trim(params, "0123456789;:") != "" || len(params) == runParamsLimit {
		return
	}

	switch final {
	case 'm':
		o.style(params)
	case 'A':
		n, _ := strconv.Atoi(params)
		o.cursorUp(max(n, 1))
	case 'G':
		if params == "" || params == "0" || params == "1" {
			o.overwrite = true
		}
	case 'K':
		if params == "2" || o.overwrite && strings.Trim(params, "0") == "" {
			o.line = o.line[:0]
		}
	}
}

func (o *runOutput) style(params string) {
	if strings.Trim(params, "0") == "" {
		// Nothing to reset at a line's start, and it mustn't replace the line.
		if o.overwrite {
			return
		}
		params = "0"
	}

	o.text([]byte("\x1b[" + params + "m"))
}

func (o *runOutput) cursorUp(n int) {
	if o.up > 0 {
		o.lines[len(o.lines)-o.up] = closeStyle(o.line)
	} else if len(o.line) > 0 {
		o.lines = append(o.lines, closeStyle(o.line))
		o.up = 1
	}

	o.up = min(o.up+n, len(o.lines))
	o.toRow()
}

func (o *runOutput) toRow() {
	o.line, o.overwrite = o.line[:0], false
	if o.up > 0 {
		o.line, o.overwrite = append(o.line, o.lines[len(o.lines)-o.up]...), true
	}
}

// closeStyle ends line's colours with it: each line is drawn on its own.
func closeStyle(line []byte) string {
	if s := string(line); strings.Contains(s, "\x1b") && !strings.HasSuffix(s, reset) {
		return s + reset
	}

	return string(line)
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
	if o.up > 0 {
		o.lines[len(o.lines)-o.up] = closeStyle(o.line)
		o.up--
		o.toRow()

		return
	}

	o.lines = append(o.lines, closeStyle(o.line))
	o.toRow()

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
	if o.up > 0 {
		lines[len(lines)-o.up] = closeStyle(o.line)
		// Rows a shrunken block erased, still below the cursor.
		for i := o.up; i > 0 && lines[len(lines)-1] == ""; i-- {
			lines = lines[:len(lines)-1]
		}
	} else if len(o.line) > 0 {
		lines = append(lines, closeStyle(o.line))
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
