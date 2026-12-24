package tui

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/tallica/lazyincus/pkg/commands"
	"github.com/tallica/lazyincus/pkg/config"
)

// typedCommand: never through a shell.
func (m *Model) typedCommand() tea.Cmd {
	// A global key reaches a popup that isn't editable too.
	if len(m.popups) > 0 {
		return nil
	}

	view := m.currentSideView()
	remote := m.actionRemote(view)

	seed := projectCLIArgs(m.typedCommandProject(view))
	initial := ""
	if len(seed) > 0 {
		initial = strings.Join(seed, " ") + " "
	}

	m.textPrompt(m.onRemote(m.tr.TypedCommandTitle, remote), m.tr.TypedCommandHint, initial, typedLineCheck(initial),
		func(m *Model, line string) tea.Cmd {
			cmd, err := m.typedCommandCmd(line, remote, seed)
			if err != nil {
				m.openError(err.Error())
				return nil
			}

			return m.runTyped(cmd, line, config.IncusHistory, remote, nil)
		})
	m.bindPromptCompletion(m.incusCompleter(remote, seed))
	m.bindPromptHistory(config.IncusHistory, initial)

	return nil
}

// typedComposeCommand: a service's name is offered after the cursor, for the verb typed before it.
func typedComposeCommand(m *Model, target composeTarget) tea.Cmd {
	initial := ""
	if target.service != "" {
		initial = " " + target.service
	}

	title := m.onRemote(fmt.Sprintf(m.tr.TypedComposeCommandTitle, target.project), target.remote)
	m.textPrompt(title, m.tr.TypedCommandHint, initial, typedLineCheck(initial), func(m *Model, line string) tea.Cmd {
		cmd, err := m.typedComposeCmd(line, target)
		if err != nil {
			m.openError(err.Error())
			return nil
		}

		return m.runTyped(cmd, line, config.ComposeHistory, target.remote, &target)
	})
	m.topPrompt().input.CursorStart()
	m.bindPromptCompletion(m.composeCompleter(target))
	m.bindPromptHistory(config.ComposeHistory, initial)

	return nil
}

// bindPromptHistory: beyond initial, only lines starting with the cursor's left are stepped to.
func (m *Model) bindPromptHistory(history config.History, initial string) {
	lines, err := m.cfg.LoadHistory(history)
	if err != nil {
		m.incus.Log.Warn().Err(err).Msg("reading command history")

		return
	}

	p := m.topPrompt()
	at, draft, prefix, tail := len(lines), "", "", ""

	step := func(by int) func(*Model) tea.Cmd {
		return func(m *Model) tea.Cmd {
			if at == len(lines) {
				draft = p.input.Value()
				prefix, tail = historyPrefix(p.input, draft, initial)
			}

			next := at + by
			for next >= 0 && next < len(lines) && (!strings.HasPrefix(lines[next], prefix) || lines[next] == draft) {
				next += by
			}

			if next < 0 || (next > len(lines) && at == len(lines)) {
				return nil
			}

			at = min(next, len(lines))
			text := draft
			if at < len(lines) {
				text = lines[at]
			}

			p.input.SetValue(text)
			p.input.SetCursor(len([]rune(text)))
			p.subtitle = m.tr.TypedCommandHint
			// The draft's cursor where it was: before a service on ;.
			if at == len(lines) {
				p.input.SetCursor(len([]rune(draft)) - len([]rune(tail)))
			}

			return nil
		}
	}

	for _, b := range []struct {
		key string
		by  int
	}{{"up", -1}, {"down", 1}} {
		p.bindings = append(p.bindings, &binding{view: confirmationView, key: b.key, handler: step(b.by)})
	}
}

// historyPrefix is what a line must start with to be stepped to, and the draft after the cursor.
func historyPrefix(input *textinput.Model, draft, initial string) (string, string) {
	before, after := splitAtCursor(input, draft)

	if typed := strings.TrimSpace(before); typed == "" || typed == strings.TrimSpace(initial) {
		return "", after
	}

	return before, after
}

func (m *Model) runTyped(cmd *exec.Cmd, line string, history config.History, remote string, stack *composeTarget) tea.Cmd {
	if cmd == nil {
		return nil
	}

	if err := m.cfg.RecordCommand(history, line); err != nil {
		m.incus.Log.Warn().Err(err).Msg("saving command history")
	}

	project := cliProject(cmd.Args[1:])

	var spec *dockSpec
	if stack != nil {
		project = stack.project

		verb, following, dock := composeLine(cmd.Args[1:])
		following = following || !dock && slices.Contains(followingVerbs, verb)

		title := strings.TrimSpace(line)
		if stack.service == "" || !slices.Contains(cmd.Args[1:], stack.service) {
			title += " " + stack.project
		}

		spec = m.stackSpec(*stack, verb, title, following)
		if !dock {
			if refusal := m.dockRefusal(spec, false); refusal != "" {
				m.openError(refusal)
				return nil
			}

			spec = nil
		}
	}

	return m.runWatched(cmd, remote, project, spec, func(failures []daemonFailure) tea.Cmd {
		if stack != nil {
			m.stackCache.forget(stack.dir)
		}

		next := m.refreshAll()
		m.showFailures(failures, remote)

		return next
	})
}

// typedLineCheck refuses enter on the seed alone and on a line that doesn't split.
func typedLineCheck(initial string) func(string) error {
	return func(text string) error {
		if text == strings.TrimSpace(initial) {
			return errKeepPrompt
		}

		_, err := splitArgs(text)

		return err
	}
}

func typedArgs(line string, seed []string, binary string) ([]string, error) {
	args, err := splitArgs(line)
	if err != nil {
		return nil, err
	}

	return dropBinary(args, seed, binary), nil
}

// dropBinary is args without the binary typed out of habit after the seed.
func dropBinary(args, seed []string, binary string) []string {
	at := 0
	if len(seed) > 0 && len(args) >= len(seed) && slices.Equal(args[:len(seed)], seed) {
		at = len(seed)
	}

	if at < len(args) && args[at] == binary {
		args = slices.Delete(slices.Clone(args), at, at+1)
	}

	return args
}

// splitArgs splits on whitespace outside quotes; a backslash is ordinary, an unclosed quote an error.
func splitArgs(line string) ([]string, error) {
	var (
		args    []string
		current strings.Builder
		quote   rune
		started bool
	)

	for _, r := range line {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote != 0:
			current.WriteRune(r)
		case r == '"' || r == '\'':
			quote, started = r, true
		case unicode.IsSpace(r):
			if started {
				args = append(args, current.String())
				current.Reset()
				started = false
			}
		default:
			current.WriteRune(r)
			started = true
		}
	}

	if quote != 0 {
		return nil, fmt.Errorf("unterminated %c quote", quote)
	}

	if started {
		args = append(args, current.String())
	}

	return args, nil
}

func (m *Model) typedCommandCmd(line, remote string, seed []string) (*exec.Cmd, error) {
	args, err := typedArgs(line, seed, "incus")
	if err != nil {
		return nil, err
	}

	if len(args) == 0 {
		return nil, nil
	}

	return commands.WithRemote(m.os.NewCmd("incus", args...), remote), nil
}

// typedComposeCmd is line in target's stack; no seed, the service is offered after the line.
func (m *Model) typedComposeCmd(line string, target composeTarget) (*exec.Cmd, error) {
	args, err := typedArgs(line, nil, "incus-compose")
	if err != nil {
		return nil, err
	}

	if len(args) == 0 {
		return nil, nil
	}

	return commands.WithRemote(m.incus.ComposeCmd(target.dir, args...), target.remote), nil
}

// typedCommandProject: the row's, else the session's on its own remote.
func (m *Model) typedCommandProject(view string) string {
	if p := m.panelNamed(view); p != nil && p.project != nil {
		if project := p.project(); project != "" {
			return project
		}
	}

	if m.incus.IsAllProjects() {
		return ""
	}

	if m.actionRemote(view) != m.incus.RemoteName() {
		return ""
	}

	return m.incus.ProjectName()
}

// composeFlags: urfave/cli lets every verb take incus-compose's global flags too.
var composeFlags = map[string]bool{
	"remote": true, "server-url": true, "client-cert-file": true, "client-key-file": true,
	"server-fingerprint": true, "ansi": true, "env-file": true, "profile": true,
	"project-directory": true, "P": true, "project-name": true, "p": true,
	"storage-pool": true, "image-cache": true, "global-project": true, "file": true, "f": true,
	"workers": true, "os-env": false, "E": false, "debug": false, "trace": false,
	"allow-remote-mounts": false,
}

// upFlags: an unknown flag might take a -d after it as its value.
var upFlags = map[string]bool{
	"recreate": false, "no-start": false, "timeout": true, "dependency-timeout": true,
	"scale": true, "pull": true, "build": false, "builder": true, "no-build": false,
	"no-deps": false, "detach": false, "d": false, "no-healthd": false,
	"external-healthd": false, "healthd-binary": true, "healthd-incus": true,
	"healthd-network": true, "healthd-scope": true, "no-dns": false,
	"network-driver": true, "network-uplink": true, "allow-local-storage": false,
	"remove-orphans": false,
}

var dockVerbs = []string{
	"ps", "list", "config", "version",
	"start", "stop", "restart", "kill", "pause", "unpause", "down", "pull", "build",
}

var dockBackupVerbs = []string{"create", "list", "delete", "verify"}

// composeLine: only a known verb may run in the dock, as an attached up there would be torn down by d.
func composeLine(args []string) (string, bool, bool) {
	at := composeVerbAt(args)
	if at < 0 {
		return "", false, false
	}

	verb, rest := args[at], args[at+1:]
	if end := slices.Index(rest, "--"); end >= 0 {
		rest = rest[:end]
	}

	switch {
	case slices.Contains(dockVerbs, verb):
		return verb, false, true
	case verb == "up":
		return verb, false, detached(rest)
	case verb == "logs":
		return verb, hasFlag(rest, "f", "follow"), true
	case verb != "backup":
		return verb, false, false
	}

	at = composeVerbAt(rest)
	if at < 0 {
		return verb, false, false
	}

	sub := rest[at]
	verb += " " + sub

	switch {
	case slices.Contains(dockBackupVerbs, sub):
		return verb, false, true
	case sub == "restore":
		return verb, false, hasFlag(rest[at+1:], "yes")
	}

	return verb, false, false
}

// flagName: urfave/cli reads "-x" and "--x" alike.
func flagName(arg string) (string, bool) {
	if arg == "-" || !strings.HasPrefix(arg, "-") {
		return "", false
	}

	name, _, inline := strings.Cut(strings.TrimPrefix(arg[1:], "-"), "=")

	return name, inline
}

func composeVerbAt(args []string) int {
	for i := 0; i < len(args); i++ {
		name, inline := flagName(args[i])
		if name == "" && args[i] != "--" {
			return i
		}

		valued, known := composeFlags[name]
		if !known {
			return -1
		}

		if valued && !inline {
			i++
		}
	}

	return -1
}

func detached(args []string) bool {
	detach := false

	for i := 0; i < len(args); i++ {
		name, inline := flagName(args[i])
		if name == "" {
			continue
		}

		valued, known := upFlags[name]
		if !known {
			valued, known = composeFlags[name]
		}

		switch {
		case !known:
			return false
		case name == "detach" || name == "d":
			detach = !inline
		case valued && !inline:
			i++
		}
	}

	return detach
}

func hasFlag(args []string, names ...string) bool {
	return slices.ContainsFunc(args, func(arg string) bool {
		name, inline := flagName(arg)
		return !inline && slices.Contains(names, name)
	})
}
