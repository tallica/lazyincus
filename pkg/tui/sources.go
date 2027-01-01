package tui

import (
	"fmt"

	"github.com/tallica/lazyincus/pkg/commands"
	"github.com/tallica/lazyincus/pkg/i18n"
)

// sources is what a fetch reads off the loop, each set once in NewModel or self-synchronising.
type sources struct {
	incus              *commands.IncusCommand
	tr                 *i18n.TranslationSet
	remotes            *remoteCommands
	stacks             *stackCache
	localStackDir      string
	localStackExplicit bool
	loadStack          func(dir string) *commands.ComposeStack
	loadBackups        func(command *commands.IncusCommand, dir string) ([]*commands.ComposeBackup, error)
}

func (m *Model) sources() sources {
	return sources{
		incus: m.incus, tr: m.tr, remotes: m.remotes, stacks: m.stackCache,
		localStackDir: m.localStackDir, localStackExplicit: m.localStackExplicit,
		loadStack: m.loadStack, loadBackups: m.loadBackups,
	}
}

func (m *Model) commandFor(remote string) (*commands.IncusCommand, error) {
	return m.sources().commandFor(remote)
}

func (m *Model) onSessionRemote(remote string) bool { return m.sources().onSessionRemote(remote) }

func (m *Model) unknownRemote(remote string) error { return m.sources().unknownRemote(remote) }

// commandFor is the command a run pinned to remote goes through: the
// session's own for no remote, or for the session's remote by name. The
// first call for another remote starts connecting to it, and answers
// errConnecting until that's done.
func (s sources) commandFor(remote string) (*commands.IncusCommand, error) {
	if s.onSessionRemote(remote) {
		return s.incus, nil
	}

	if !s.remotes.known(remote) {
		return nil, s.unknownRemote(remote)
	}

	return s.remotes.get(remote)
}

// unknownRemote is a remote gone from the CLI's config.
func (s sources) unknownRemote(remote string) error {
	return fmt.Errorf(s.tr.UnknownRemote, remote)
}

// onSessionRemote is whether a stack pinned to remote belongs to the remote
// the panels show.
func (s sources) onSessionRemote(remote string) bool {
	return remote == "" || remote == s.incus.RemoteName()
}

// upstreamTargets are the session's remote's images to check.
func (s sources) upstreamTargets() ([]commands.UpstreamTarget, error) {
	return s.incus.UpstreamTargets()
}

// listStacks: every stack on the session's remote with its config, each a copy of the cached one.
func (s sources) listStacks(saved []string) []*commands.ComposeStack {
	stacks := []*commands.ComposeStack{}
	byRef := map[string]*commands.ComposeStack{}

	// Keyed by the remote each is on now, so the local stack and the same
	// directory saved for the session's remote are one row.
	add := func(remote, dir string, local bool) {
		on := remote
		if on == "" {
			on = s.incus.RemoteName()
		}

		ref := commands.StackRef(on, dir)
		if existing, ok := byRef[ref]; ok {
			existing.Local = existing.Local || local
			existing.Saved = existing.Saved || !local

			if !local {
				existing.Remote = remote
			}

			return
		}

		cached := s.stacks.get(dir, !local || s.localStackExplicit, s.loadStack)
		if local && !s.localStackExplicit && cached.Err != nil {
			return
		}

		stack := *cached
		stack.Remote = remote
		stack.Local, stack.Saved = local, !local
		byRef[ref] = &stack
		stacks = append(stacks, &stack)
	}

	if s.localStackDir != "" {
		add("", s.localStackDir, true)
	}

	for _, ref := range saved {
		remote, dir := commands.ParseStackRef(ref)
		if !s.onSessionRemote(remote) {
			continue
		}
		add(remote, dir, false)
	}

	return stacks
}

// stacksSavedOn reports whether saved or the local stack holds a stack on remote.
func (s sources) stacksSavedOn(saved []string, remote string) bool {
	if s.localStackDir != "" {
		cached := s.stacks.get(s.localStackDir, s.localStackExplicit, s.loadStack)
		if s.localStackExplicit || cached.Err == nil {
			return true
		}
	}

	for _, ref := range saved {
		pinned, _ := commands.ParseStackRef(ref)
		if pinned == "" || pinned == remote {
			return true
		}
	}

	return false
}

// readStackStatuses asks the session's remote for every listed stack's compose statuses.
func (s sources) readStackStatuses(stacks []*commands.ComposeStack, l *commands.Listing) error {
	if len(stacks) == 0 {
		return nil
	}

	byProject, err := s.incus.GetComposeStatuses(l)
	for _, stack := range stacks {
		stack.StatusErr = err

		if stack.Name != "" {
			project := byProject[stack.Name]
			stack.Statuses, stack.Images, stack.Hashes = project.Statuses, project.Images, project.Hashes
			stack.Beacon = project.Beacon
		}
	}

	return err
}
