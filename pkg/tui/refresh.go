package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/tallica/lazyincus/pkg/commands"
)

// A fetch runs off the loop; Update makes it, issuing its ticket, and runs apply.
type fetch func() (apply func(), err error)

type refreshMsg struct {
	applies []func()
	err     error
	// quiet logs err instead of reporting it: a poll's.
	quiet bool
	// round is the groups of refreshAll or a change of scope yet to land.
	round *refreshRound
	// next runs whatever the fetches found: a poll re-arming.
	next tea.Cmd
	// ending is the operations' marks to take off once the listing lands.
	ending []func()
}

func refresh(fetches ...fetch) tea.Cmd {
	return func() tea.Msg {
		applies, err := gather(fetches)

		return refreshMsg{applies: applies, err: err}
	}
}

// refreshQuiet is refresh for a poll, which then runs next.
func refreshQuiet(next tea.Cmd, fetches ...fetch) tea.Cmd {
	return func() tea.Msg {
		applies, err := gather(fetches)

		return refreshMsg{applies: applies, err: err, quiet: true, next: next}
	}
}

func gather(fetches []fetch) ([]func(), error) {
	applies := make([]func(), 0, len(fetches))

	var firstErr error

	for _, fetch := range fetches {
		apply, err := fetch()
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}

			continue
		}

		applies = append(applies, apply)
	}

	return applies, firstErr
}

// refreshRound is one read of every panel: its status, if any, comes off
// and its first error is reported once the last group has landed.
type refreshRound struct {
	left   int
	err    error
	status string
}

// refreshAll reads every panel, each group shown as soon as it's read.
func (m *Model) refreshAll() tea.Cmd {
	return m.refreshGroups("")
}

// reloadAll is refreshAll under a waiting status, one popup for a remote that's gone.
func (m *Model) reloadAll(status string) tea.Cmd {
	m.addStatus(appStatus{name: status, waiting: true})

	return tea.Batch(m.spin(), m.refreshGroups(status))
}

func (m *Model) refreshGroups(status string) tea.Cmd {
	groups := m.fetchGroups()
	round := &refreshRound{left: len(groups), status: status}

	cmds := make([]tea.Cmd, len(groups))
	for i, group := range groups {
		cmds[i] = func() tea.Msg {
			applies, err := gather(group)

			return refreshMsg{applies: applies, err: err, quiet: true, round: round}
		}
	}

	return tea.Batch(cmds...)
}

func (m *Model) fetchGroups() [][]fetch {
	l := m.incus.NewListing()

	return [][]fetch{
		{m.fetchRemotes()},
		m.instanceFetchesIn(l),
		{m.images.fetchIn(m, l)},
		{m.volumes.fetch(m)},
		{m.networks.fetch(m)},
		{m.profiles.fetch(m)},
		{m.fetchOperations()},
		{m.fetchWarnings()},
	}
}

func (m *Model) applyRefresh(msg refreshMsg) tea.Cmd {
	for _, apply := range msg.applies {
		apply()
	}

	if len(msg.ending) > 0 {
		for _, end := range msg.ending {
			end()
		}
		m.rerenderInstances()
	}

	if round := msg.round; round != nil {
		round.left--
		if msg.err != nil && round.err == nil {
			round.err = msg.err
		}

		if round.left == 0 {
			m.stopAwaiting()

			if round.status != "" {
				m.removeStatus(round.status)

				if round.err != nil {
					m.handleError(round.err)
				}
			}
		}
	}

	if msg.err != nil {
		if msg.quiet {
			m.incus.Log.Warn().Err(msg.err).Send()
		} else {
			m.handleError(msg.err)
		}
	}

	return msg.next
}

// stopAwaiting has a panel no read answered say it's empty, not loading.
func (m *Model) stopAwaiting() {
	for _, p := range m.panels {
		if p.awaiting != "" {
			p.awaiting = ""
			p.rowsWidth = -1
		}
	}
}

// handleError: an unreachable daemon is the footer's to report.
func (m *Model) handleError(err error) {
	m.incus.Log.Error().Err(err).Send()

	if commands.IsConnectionError(err) {
		m.incus.NoteError(err)
		return
	}

	m.openError(err.Error())
}

// tick is tea.Tick unless a test has replaced it to fire ticks itself.
func (m *Model) tick(d time.Duration, msg tea.Msg) tea.Cmd {
	if m.after != nil {
		return m.after(d, msg)
	}

	return tea.Tick(d, func(time.Time) tea.Msg { return msg })
}

// refreshSeq keeps a slow fetch from undoing a later one of the same kind.
type refreshSeq struct {
	issued, applied uint64
}

// invalidate turns away every fetch issued so far.
func (s *refreshSeq) invalidate() {
	s.applied = s.issue()
}

func (s *refreshSeq) issue() uint64 {
	s.issued++

	return s.issued
}

func (s *refreshSeq) admit(ticket uint64) bool {
	if ticket < s.applied {
		return false
	}

	s.applied = ticket

	return true
}

type refreshSeqs struct {
	remotes      refreshSeq
	stacks       refreshSeq
	services     refreshSeq
	backups      refreshSeq
	instances    refreshSeq
	images       refreshSeq
	volumes      refreshSeq
	networks     refreshSeq
	profiles     refreshSeq
	imageUpdates refreshSeq
	operations   refreshSeq
	warnings     refreshSeq
}

// invalidateAll turns away every fetch in flight but the image check, which
// a change of scope doesn't concern.
func (s *refreshSeqs) invalidateAll() {
	for _, seq := range []*refreshSeq{&s.stacks, &s.services, &s.backups, &s.instances, &s.images, &s.volumes, &s.networks, &s.profiles, &s.operations, &s.warnings} {
		seq.invalidate()
	}
}

// refreshEnding: ends come off even when a fetch fails.
func refreshEnding(ends []func(), fetches ...fetch) tea.Cmd {
	return func() tea.Msg {
		applies, err := gather(fetches)

		return refreshMsg{applies: applies, err: err, ending: ends}
	}
}

// instanceFetches reads what an instance change moves, from one listing.
func (m *Model) instanceFetches() []fetch {
	return m.instanceFetchesIn(m.incus.NewListing())
}

func (m *Model) instanceFetchesIn(l *commands.Listing) []fetch {
	return []fetch{m.fetchStacks(l), m.fetchInstances(l), m.fetchServices(l)}
}

// rebuildFetches adds the images, no event announcing a rebuild's pull: docs/Incus.md, "Rebuild".
func (m *Model) rebuildFetches() []fetch {
	l := m.incus.NewListing()

	return append(m.instanceFetchesIn(l), m.images.fetchIn(m, l))
}
