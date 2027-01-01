package tui

import (
	"slices"
	"strings"
	"unicode"

	"github.com/tallica/lazyincus/pkg/utils"
)

// panel is a side panel as data, plus its list's state.
type panel struct {
	name string
	// window, plainTitle and shortTitle are as on sidePanelDef.
	window     string
	plainTitle string
	shortTitle string
	title      func() string
	hidden     func() bool

	// cells are every item's columns, shown those on show; flex narrow.
	cells [][]string
	shown []int
	flex  func() []utils.FlexColumn
	// keep: an item it refuses is never shown.
	keep func(item int) bool
	// fuzzy: matching filterText or the cells.
	fuzzy bool
	// keepsOrder: fuzzy matches stay in list order.
	keepsOrder bool
	filterText func(item int) string
	// empty: main shows it, the list nothing.
	empty string
	// note: a line the list shows while it has no rows.
	note func() string
	// awaiting stands in for the list, and in main, until its first answer.
	awaiting string
	mainTabs func() []mainTab
	itemKey  func() string
	project  func() string

	// rows are cells rendered at rowsWidth, -1 once cells change.
	rows      []string
	rowsWidth int

	selected int
	origin   int
	mainTab  int
}

type mainTab struct {
	key   string
	title string
	// task makes, on the loop, the task that writes the tab off it.
	task func() mainTaskFunc
	// itemKey stands in for the panel's, for a tab that outlives some of the item's changes.
	itemKey    func() string
	wrap       bool
	autoscroll bool
}

func (p *panel) windowName() string {
	if p.window == "" {
		return p.name
	}

	return p.window
}

func (p *panel) isHidden() bool {
	return p.hidden != nil && p.hidden()
}

func (p *panel) count() int {
	return len(p.shown)
}

// item is the selected row's index into cells, -1 for none.
func (p *panel) item() int {
	if p.selected < 0 || p.selected >= len(p.shown) {
		return -1
	}

	return p.shown[p.selected]
}

// filter is a sorted list's filter: matched in the cells' text, as the
// main-panel search matches, the selection following its item; or fuzzily,
// best first, the selection on the first.
func (p *panel) filter(needle string, ignore []string) {
	item := p.item()
	fuzzy := p.fuzzy && needle != ""

	contains := func(cells []string, s string) bool {
		return slices.ContainsFunc(cells, func(cell string) bool { return strings.Contains(cell, s) })
	}

	want, fold := needle, !strings.ContainsFunc(needle, unicode.IsUpper)
	if fold {
		want = strings.ToLower(want)
	}
	matches := func(cells []string) bool {
		return slices.ContainsFunc(cells, func(cell string) bool {
			text := utils.Decolorise(cell)
			if fold {
				text = strings.ToLower(text)
			}

			return strings.Contains(text, want)
		})
	}

	p.shown = p.shown[:0]
	for i, cells := range p.cells {
		if p.keep != nil && !p.keep(i) {
			continue
		}
		if slices.ContainsFunc(ignore, func(s string) bool { return contains(cells, s) }) {
			continue
		}
		if needle != "" && !fuzzy && !matches(cells) {
			continue
		}
		p.shown = append(p.shown, i)
	}
	p.rowsWidth = -1

	if fuzzy {
		p.fuzzyFilter(needle)
		if !p.keepsOrder {
			return
		}
	}

	if i := slices.Index(p.shown, item); item >= 0 && i >= 0 {
		p.selected = i
	}
	p.selected = max(min(p.selected, len(p.shown)-1), 0)
}

func (p *panel) fuzzyFilter(needle string) {
	texts := make([]string, len(p.shown))
	for i, item := range p.shown {
		if p.filterText != nil {
			texts[i] = p.filterText(item)
		}
		if texts[i] == "" {
			texts[i] = utils.Decolorise(strings.Join(p.cells[item], " "))
		}
	}

	ranked := utils.FuzzyRank(texts, needle)
	if p.keepsOrder {
		slices.Sort(ranked)
	}
	shown := make([]int, len(ranked))
	for i, index := range ranked {
		shown[i] = p.shown[index]
	}
	p.shown = shown
	p.selected = 0
}

// fit renders the rows to width, each cut row
// marked with an ellipsis; a no-op at the width they're already at.
func (p *panel) fit(width int) {
	if width == p.rowsWidth {
		return
	}
	p.rowsWidth = width

	var flex []utils.FlexColumn
	if p.flex != nil {
		flex = p.flex()
	}

	cells := make([][]string, len(p.shown))
	for i, item := range p.shown {
		cells[i] = p.cells[item]
	}

	table, err := utils.RenderTableToWidth(cells, width, flex)
	if err != nil {
		p.rows = []string{err.Error()}
		return
	}

	p.rows = nil
	if len(cells) == 0 {
		switch {
		case p.awaiting != "":
			p.rows = []string{utils.Truncate(p.awaiting, width)}
		case p.note != nil && p.note() != "":
			p.rows = []string{utils.Truncate(p.note(), width)}
		}
		return
	}
	for _, row := range strings.Split(table, "\n") {
		p.rows = append(p.rows, utils.Truncate(row, width))
	}
}

// refill sets and redraws a list: replace swaps the items
// and returns their cells, the selection kept on the item key named.
func (m *Model) refill(p *panel, key func(item int) string, replace func() [][]string) {
	selected := ""
	if item := p.item(); item >= 0 && item < len(p.cells) {
		selected = key(item)
	}

	p.awaiting = ""
	p.cells = replace()
	m.filterList(p)
	if row := slices.IndexFunc(p.shown, func(item int) bool { return key(item) == selected }); selected != "" && row >= 0 {
		p.selected = row
	}
	p.selectRow(p.selected, m.listRows(p))
}

// selectRow clamps the selection and scrolls just enough to show it, and to fill the rows.
func (p *panel) selectRow(row, rows int) {
	p.selected = max(min(row, p.count()-1), 0)
	if p.selected < p.origin {
		p.origin = p.selected
	}
	if rows > 0 && p.selected >= p.origin+rows {
		p.origin = p.selected - rows + 1
	}
	if rows > 0 {
		p.origin = min(p.origin, p.count()-rows)
	}
	p.origin = max(p.origin, 0)
}

const (
	remotesView   = "remotes"
	stacksView    = "stacks"
	servicesView  = "services"
	instancesView = "instances"
	snapshotsView = "snapshots"
	backupsView   = "backups"
	imagesView    = "images"
	volumesView   = "volumes"
	networksView  = "networks"
	profilesView  = "profiles"
)

const (
	snapshotsWindow = "restorePoints"
	resourcesWindow = "resources"
)

// newPanels are the side panels, in order.
func (m *Model) newPanels() []*panel {
	tr := m.tr
	static := func(s string) func() string { return func() string { return s } }

	panels := []*panel{
		{
			name: remotesView, title: static(tr.RemotesTitle), empty: tr.NoRemotes,
			flex: m.remoteFlex, mainTabs: m.remoteMainTabs, itemKey: m.remoteList.itemKey,
		},
		{
			name: stacksView, title: static(tr.StacksTitle), hidden: m.composeUnavailable, empty: tr.NoStacks,
			mainTabs: m.stackMainTabs, itemKey: m.stacks.itemKey,
			project: m.stacks.selectedProject,
		},
		{
			name: servicesView, title: m.servicesTitle, hidden: m.composeUnavailable, empty: tr.NoStackSelected,
			mainTabs: m.serviceMainTabs, itemKey: m.serviceRows.itemKey, flex: m.serviceFlex,
			project: m.serviceRows.selectedProject,
		},
		{
			name: instancesView, title: m.instancesTitle, empty: tr.NoInstances,
			flex: m.instanceFlex, mainTabs: m.instanceMainTabs, itemKey: m.instances.itemKey, keep: m.keepInstance,
			project: m.instances.selectedProject,
		},
		{
			name: snapshotsView, title: m.snapshotsTitle, window: snapshotsWindow,
			plainTitle: tr.SnapshotsTitle, shortTitle: tr.SnapshotsShort, empty: tr.NoSnapshots,
			flex: m.snapshotFlex, mainTabs: m.snapshotMainTabs, itemKey: m.snapshots.itemKey,
			project: m.snapshots.selectedProject,
		},
		{
			name: backupsView, title: m.backupsTitle, hidden: m.backupsAway, window: snapshotsWindow,
			plainTitle: tr.BackupsTitle, shortTitle: tr.BackupsShort, empty: tr.NoBackups,
			flex: m.backupFlex, mainTabs: m.backupMainTabs, itemKey: m.backups.itemKey,
			// A backup's row is a run, not the stack it belongs to.
			project: func() string {
				if target, ok := m.selectedStackTarget(); ok {
					return target.project
				}

				return ""
			},
		},
		{
			name: imagesView, title: static(tr.ImagesTitle), window: resourcesWindow, shortTitle: tr.ImagesShort, empty: tr.NoImages,
			flex: m.imageFlex, mainTabs: m.imageMainTabs, itemKey: m.images.itemKey,
			project: m.images.selectedProject,
		},
		{
			name: volumesView, title: static(tr.VolumesTitle), window: resourcesWindow, shortTitle: tr.VolumesShort, empty: tr.NoVolumes,
			flex: m.volumeFlex, mainTabs: m.volumeMainTabs, itemKey: m.volumes.itemKey,
			project: m.volumes.selectedProject,
		},
		{
			name: networksView, title: static(tr.NetworksTitle), window: resourcesWindow, shortTitle: tr.NetworksShort, empty: tr.NoNetworks,
			mainTabs: m.networkMainTabs, itemKey: m.networks.itemKey, keep: m.keepNetwork,
			project: m.networks.selectedProject,
		},
		{
			name: profilesView, title: static(tr.ProfilesTitle), window: resourcesWindow, shortTitle: tr.ProfilesShort, empty: tr.NoProfiles,
			flex: m.profileFlex, mainTabs: m.profileMainTabs, itemKey: m.profiles.itemKey,
			project: m.profiles.selectedProject,
		},
	}
	for _, p := range panels {
		p.awaiting = tr.Loading

		switch p.name {
		case remotesView:
			m.remoteList = m.newRemotes(p)
		case stacksView:
			m.stacks = m.newStacks(p)
		case backupsView:
			m.backups = m.newBackups(p)
		case servicesView:
			m.serviceRows = m.newServiceRows(p)
		case instancesView:
			m.instances = m.newInstances(p)
		case snapshotsView:
			m.snapshots = m.newSnapshots(p)
		case imagesView:
			m.images = m.newImages(p)
		case volumesView:
			m.volumes = m.newVolumes(p)
		case networksView:
			m.networks = m.newNetworks(p)
		case profilesView:
			m.profiles = m.newProfiles(p)
		}
	}

	return panels
}

func (m *Model) composeUnavailable() bool {
	return !m.composeAvailable || !m.incus.SupportsOCI()
}

func (m *Model) backupsAway() bool {
	return m.composeUnavailable() || m.stacksAway()
}

func (m *Model) stacksAway() bool {
	return !m.stacksHere && m.cfg.UserConfig.Gui.CollapseStacksElsewhere
}
