package tui

import (
	"context"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/lxc/incus/v7/shared/api"
	"github.com/tallica/lazyincus/pkg/commands"
)

// failureWatches are the watched runs' failure watches; note runs on a listener's goroutine.
type failureWatches struct {
	mutex   sync.Mutex
	watches []*failureWatch
}

// failureWatch: see docs/Panels.md, "Services"; one run's, in project on remote, every project's for "".
type failureWatch struct {
	from    *failureWatches
	remote  string
	project string
	heard   chan struct{}

	mutex   sync.Mutex
	stopped bool
	kept    []daemonFailure
}

type daemonFailure struct {
	what string
	err  string
}

// failureGrace: the daemon's event and its answer to incus-compose come down different connections.
const failureGrace = 200 * time.Millisecond

// failureWaitLimit: something failing over and over in the project would never let the wait end.
const failureWaitLimit = time.Second

// watch starts a run's watch, which hears what note is given for remote until it stops.
func (w *failureWatches) watch(remote, project string) *failureWatch {
	watch := &failureWatch{from: w, remote: remote, project: project, heard: make(chan struct{}, 1)}

	w.mutex.Lock()
	defer w.mutex.Unlock()

	w.watches = append(w.watches, watch)

	return watch
}

// note hands an event from remote's stream to each watch on remote.
func (w *failureWatches) note(remote string, event commands.Event) {
	w.mutex.Lock()
	watches := slices.Clone(w.watches)
	w.mutex.Unlock()

	for _, watch := range watches {
		if watch.remote == remote {
			watch.note(event)
		}
	}
}

func (w *failureWatches) drop(watch *failureWatch) {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	w.watches = slices.DeleteFunc(w.watches, func(other *failureWatch) bool { return other == watch })
}

// stop ends the watch, waiting grace for a failure and again after each, up to failureWaitLimit.
func (f *failureWatch) stop(grace time.Duration) []daemonFailure {
	f.mutex.Lock()
	stopped := f.stopped
	f.mutex.Unlock()

	if !stopped && grace > 0 {
		limit := time.After(failureWaitLimit)

		for waiting := true; waiting; {
			select {
			case <-f.heard:
			case <-time.After(grace):
				waiting = false
			case <-limit:
				waiting = false
			}
		}
	}

	f.from.drop(f)

	f.mutex.Lock()
	defer f.mutex.Unlock()

	kept := f.kept
	f.stopped, f.kept = true, nil

	return kept
}

// note keeps a failure in the watched project once: something retrying a start would repeat it.
func (f *failureWatch) note(event commands.Event) {
	if event.Status != api.Failure || event.Details == nil || event.Details.Operation.Err == "" || event.Details.IsToken() {
		return
	}

	f.mutex.Lock()
	defer f.mutex.Unlock()

	if f.stopped || (f.project != "" && event.Project != f.project) {
		return
	}

	failure := daemonFailure{
		what: strings.TrimSpace(event.Action + " " + strings.Join(event.Instances, ", ")),
		err:  event.Details.Operation.Err,
	}

	if slices.Contains(f.kept, failure) {
		return
	}

	f.kept = append(f.kept, failure)

	select {
	case f.heard <- struct{}{}:
	default:
	}
}

// streamWait is how long a verb waits for a stream of its own before it runs anyway.
const streamWait = time.Second

// followingVerbs run until the user stops them, so a failure meanwhile is some other client's.
var followingVerbs = []string{"logs", "exec", "console", "monitor"}

// cliVerb is the first of args that is neither a flag nor --project's value.
func cliVerb(args []string) string {
	for i := 0; i < len(args); i++ {
		switch arg := args[i]; {
		case arg == "--project":
			i++
		case strings.HasPrefix(arg, "-"):
		default:
			return arg
		}
	}

	return ""
}

func cliProject(args []string) string {
	project := ""

	for i, arg := range args {
		if arg == "--project" && i+1 < len(args) {
			project = args[i+1]
		} else if value, ok := strings.CutPrefix(arg, "--project="); ok {
			project = value
		}
	}

	return project
}

// eventsCover is whether the session's open stream hears project.
func (m *Model) eventsCover(project string) bool {
	scope := m.incus.ProjectName()

	return m.eventsLive && (scope == "" || scope == project)
}

// watchReadyMsg is a failures stream open, or given up on: start runs the verb.
type watchReadyMsg struct {
	start func() tea.Cmd
}

// runWatched runs cmd, then gets what failed in project on remote while it
// ran, if cmd failed too; in the dock if spec allows and the config says so.
func (m *Model) runWatched(cmd *exec.Cmd, remote, project string, spec *dockSpec, then func(failures []daemonFailure) tea.Cmd) tea.Cmd {
	inDock := spec != nil && m.dockRuns()
	if len(cmd.Args) > 0 && slices.Contains(followingVerbs, cliVerb(cmd.Args[1:])) && !inDock {
		return m.runOnTerminal(cmd, nil, func(error) tea.Cmd { return then(nil) })
	}

	var tab *dockTab
	if spec != nil {
		if refusal := m.dockRefusal(spec, inDock); refusal != "" {
			m.openError(refusal)
			return nil
		}

		if inDock {
			tab = m.openTab(spec, cmd)
			// The dock shows what failed itself.
			tab.then = func() tea.Cmd { return then(nil) }

			// An exec.Cmd starts only once.
			fresh := &exec.Cmd{Path: cmd.Path, Args: cmd.Args, Dir: cmd.Dir, Env: cmd.Env, Err: cmd.Err}
			tab.again = func() tea.Cmd {
				// The session may be on another remote by now.
				spec := m.stackSpec(spec.target, spec.verb, spec.label, spec.following)
				return m.runWatched(fresh, spec.remote, project, spec, then)
			}

			if spec.following {
				return tea.Batch(m.spin(), m.startRun(tab, cmd, func(error) []daemonFailure { return nil }))
			}
		}
	}

	command, covered := m.incus, false
	if !m.onSessionRemote(remote) {
		// A remote not connected yet goes unwatched rather than hold the verb up.
		command, _ = m.commandFor(remote)
	} else {
		remote, covered = m.incus.RemoteName(), m.eventsCover(project)
	}

	watch := m.failures.watch(remote, project)

	var failures []daemonFailure

	run := func(stopListening func()) tea.Cmd {
		after := func(runErr error) {
			var grace time.Duration
			if runErr != nil {
				grace = failureGrace
			}

			failures = watch.stop(grace)
			stopListening()
		}

		if tab != nil {
			return m.startRun(tab, cmd, func(runErr error) []daemonFailure {
				after(runErr)
				if runErr == nil {
					return nil
				}

				return failures
			})
		}

		return m.runOnTerminal(cmd, after, func(runErr error) tea.Cmd {
			// The terminal may not have been released, and after not run.
			watch.stop(0)
			stopListening()

			if runErr == nil {
				return then(nil)
			}

			// With no prompt to return, nothing else says the command failed.
			if len(failures) == 0 && m.cfg.UserConfig.Gui.ReturnImmediately {
				failures = []daemonFailure{{what: strings.Join(cmd.Args, " "), err: fmt.Sprintf(m.tr.FailedOnTerminal, runErr)}}
			}

			return then(failures)
		})
	}

	var spin tea.Cmd
	if tab != nil {
		spin = m.spin()
	}

	switch {
	case covered:
		return tea.Batch(spin, run(func() {}))
	case command == nil:
		watch.stop(0)
		return tea.Batch(spin, run(func() {}))
	}

	return tea.Batch(spin, func() tea.Msg {
		stopListening, ok := listenForFailures(command, project, watch)
		if !ok {
			watch.stop(0)
			stopListening = func() {}
		}

		return watchReadyMsg{start: func() tea.Cmd { return run(stopListening) }}
	})
}

func listenForFailures(command *commands.IncusCommand, project string, watch *failureWatch) (func(), bool) {
	ctx, cancel := context.WithCancel(context.Background())
	opened, done := make(chan struct{}), make(chan struct{})

	go func() {
		defer close(done)

		err := command.ListenForEventsIn(ctx, project, []string{api.EventTypeOperation}, func() { close(opened) }, watch.note)
		if err != nil {
			command.Log.Warn().Err(err).Msg("failures stream")
		}
	}()

	// Open before the command runs, or a failure quicker than the dial is missed.
	select {
	case <-opened:
	case <-done:
		cancel()
		return nil, false
	case <-time.After(streamWait):
	}

	return cancel, true
}

// showFailures: one Error popup for every failure, if any.
func (m *Model) showFailures(failures []daemonFailure, remote string) {
	if len(failures) == 0 {
		return
	}

	m.openError(strings.Join(m.failureMessages(failures, remote), "\n\n"))
}

func (m *Model) failureMessages(failures []daemonFailure, remote string) []string {
	messages := make([]string, len(failures))
	for i, failure := range failures {
		messages[i] = m.onRemote(failure.what, remote) + ": " + failure.err
	}

	return messages
}
