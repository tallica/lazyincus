package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/fatih/color"
	"github.com/tallica/lazyincus/pkg/presentation"
	"github.com/tallica/lazyincus/pkg/utils"
)

func (m *Model) openPaletteKey() {
	if len(m.popups) > 0 || m.currentView() == filterView {
		return
	}

	m.openPalette(m.currentView(), "")
}

// openPalette: scoped to item, only view's actions on it.
func (m *Model) openPalette(view, item string) {
	m.openPaletteItems(item, m.paletteItems(view, item != ""))
}

func (m *Model) openPaletteItems(item string, items []*menuItem) {
	m.takeFilterPrompt()

	title, hint := m.tr.CommandPaletteTitle, m.tr.CommandPaletteHint
	if item != "" {
		title, hint = fmt.Sprintf("%s: %s", title, item), m.tr.CommandPaletteItemHint
	}

	m.openMenu(menuOptions{title: title, subtitle: hint, items: items, hideCancel: true})
}

// takeFilterPrompt is for a menu filtered as typed, from a list's filter or a search.
func (m *Model) takeFilterPrompt() {
	if m.filter.active {
		m.clearFilter()
	}

	m.filter.active = true
	m.filter.panel = menuView
}

// paletteOpen is true of T's menu too, which is typed into like the palette.
func (m *Model) paletteOpen() bool {
	mn := m.topMenu()

	return m.filter.panel == menuView && (mn == nil || !mn.daemon)
}

// paletteTab: the selected item's actions, else tab's own.
func (m *Model) paletteTab() tea.Cmd {
	if m.daemon.filtering {
		return nil
	}

	if !m.paletteOpen() {
		m.cycleWindows(1)
		return nil
	}

	item := m.topMenu().selectedItem()
	if item == nil || item.onTab == nil {
		return nil
	}

	m.closeMenu()

	return item.onTab(m)
}

// paletteItems: a row per action, then unless scoped per item.
func (m *Model) paletteItems(view string, scoped bool) []*menuItem {
	scopes := map[string]string{"": m.tr.CommandPaletteGlobal, mainView: m.tr.MainTitle, dockView: m.tr.DockTitle}
	for _, p := range m.visiblePanels() {
		scopes[p.name] = p.title()
	}
	scopes[servicesView] = m.tr.ServicesTitle

	sources := m.paletteSources()
	sideView := m.currentSideView()

	var items []*menuItem
	seen := map[[2]string]bool{}
	// A key shown dimmed is that panel's, not one to press here.
	add := func(b *binding, view string, here bool, run func(*Model) tea.Cmd) {
		key := [2]string{b.view, b.description}
		if !b.listed() || b.key == "ctrl+p" || seen[key] {
			return
		}

		if view == mainView || view == dockView {
			view = sideView
		}

		target := ""
		var stillSelected func() bool
		// The dock's own keys act on its tab, not on the list's selected row.
		if source, ok := sources[view]; ok && b.view != "" && b.view != dockView {
			var selected bool
			if target, stillSelected, selected = source.selected(); !selected && !b.noSelection {
				return
			}
		}
		// A refresh can move the cursor off the row the palette named.
		if stillSelected != nil && !b.noSelection {
			named, act := target, run
			run = func(m *Model) tea.Cmd {
				if !stillSelected() {
					m.openError(fmt.Sprintf(m.tr.PaletteSelectionGone, named))
					return nil
				}

				return act(m)
			}
		}
		if scoped {
			target = ""
		}
		seen[key] = true

		// The dock's own keys act on its tab's remote, not the side list's.
		acts := view
		if b.view == dockView {
			acts = dockView
		}
		if b.mutates && m.isReadOnly(m.actionRemote(acts)) {
			target += " " + utils.ColoredString(m.tr.ReadOnly, color.FgYellow)
		}

		label := b.label()
		if !here {
			label = utils.ColoredString(label, color.FgHiBlack)
		}

		items = append(items, &menuItem{
			labelColumns: []string{label, scopes[b.view], b.description, target},
			filterText:   b.description + " " + scopes[b.view],
			onPress:      run,
		})
	}

	focused := map[string]bool{view: true}
	for _, b := range m.optionsBindings(view) {
		if scoped && b.view != view {
			continue
		}

		focused[b.view] = true
		add(b, view, true, b.handler)
	}

	if scoped {
		return items
	}

	bindings := m.bindings()
	for _, p := range m.visiblePanels() {
		if focused[p.name] {
			continue
		}

		for _, b := range bindings {
			if b.view != p.name {
				continue
			}

			add(b, p.name, false, func(m *Model) tea.Cmd {
				m.focusView(p.name)
				return b.handler(m)
			})
		}
	}

	// An item's row goes to it on enter, and on tab lists view's actions there.
	addItem := func(view, name, detail, filterText string, goTo func(*Model) bool) {
		items = append(items, &menuItem{
			labelColumns:      []string{"", scopes[view], utils.ColoredString(name, color.FgCyan), detail},
			filterText:        filterText + " " + scopes[view],
			hideUntilFiltered: true,
			onPress: func(m *Model) tea.Cmd {
				goTo(m)
				return nil
			},
			onTab: func(m *Model) tea.Cmd {
				if goTo(m) {
					m.openPalette(view, name)
				}
				return nil
			},
		})
	}

	for _, p := range m.visiblePanels() {
		source, ok := sources[p.name]
		if !ok {
			continue
		}

		for _, entry := range source.items() {
			addItem(p.name, entry.name, entry.detail, entry.name, func(m *Model) bool {
				if !entry.goTo() {
					m.openError(fmt.Sprintf(m.tr.PaletteItemGone, entry.name))
					return false
				}

				m.focusView(p.name)
				return true
			})
			if p.name == remotesView {
				m.remotePaletteItem(items[len(items)-1], entry.name)
			}
		}
	}

	for i, tab := range m.dock.tabs {
		name, id := m.stripLabel(i), tab.id
		addItem(dockView, name, strings.Join(tab.args[1:], " "), tab.nameAndArgs(name),
			func(m *Model) bool { return m.goToTab(id, name) })
	}

	return items
}

// paletteSource: a panel's selection and its items.
type paletteSource struct {
	selected func() (name string, stillSelected func() bool, ok bool)
	items    func() []paletteEntry
}

type paletteEntry struct {
	name, detail string
	goTo         func() bool
}

// paletteSources is a source for each panel.
func (m *Model) paletteSources() map[string]paletteSource {
	return map[string]paletteSource{
		remotesView: m.sourceOf(m.panelNamed(remotesView),
			m.remoteList.keyOf,
			func(item int) string { return m.remoteList.items[item].Name },
			func(item int) string { return m.remoteList.items[item].Addr }),
		stacksView: m.sourceOf(m.panelNamed(stacksView),
			m.stacks.keyOf,
			func(item int) string { return m.onRemote(m.stacks.items[item].Name, m.stacks.items[item].Remote) }, nil),
		servicesView: m.sourceOf(m.panelNamed(servicesView),
			m.serviceRows.keyOf,
			func(item int) string {
				row := m.serviceRows.items[item]
				name := row.Service.Name
				if row.Instance != nil {
					name = row.Instance.Name
				}

				return m.onRemote(name, m.actionRemote(servicesView))
			}, nil),
		instancesView: m.sourceOf(m.panelNamed(instancesView),
			m.instances.keyOf,
			func(item int) string { return m.onRemote(m.instances.items[item].Name, m.instances.items[item].Remote) },
			func(item int) string { return m.instances.items[item].Project }),
		imagesView: m.sourceOf(m.panelNamed(imagesView),
			m.images.keyOf,
			func(item int) string { return m.images.items[item].Label() }, nil),
		volumesView: m.sourceOf(m.panelNamed(volumesView),
			m.volumes.keyOf,
			func(item int) string { return m.volumes.items[item].Name },
			func(item int) string { return m.volumes.items[item].Pool }),
		networksView: m.sourceOf(m.panelNamed(networksView),
			m.networks.keyOf,
			func(item int) string { return m.networks.items[item].Name }, nil),
		profilesView: m.sourceOf(m.panelNamed(profilesView),
			m.profiles.keyOf,
			func(item int) string { return m.profiles.items[item].Name }, nil),
		backupsView: m.sourceOf(m.panelNamed(backupsView),
			m.backups.keyOf,
			func(item int) string {
				return m.onRemote(presentation.BackupLabel(m.backups.items[item]), m.actionRemote(backupsView))
			}, nil),
		snapshotsView: m.sourceOf(m.panelNamed(snapshotsView),
			m.snapshots.keyOf,
			func(item int) string {
				return m.onRemote(m.snapshots.items[item].Owner+"/"+m.snapshots.items[item].Name, m.actionRemote(snapshotsView))
			}, nil),
	}
}

// sourceOf: items told apart by key; detail can be nil.
func (m *Model) sourceOf(p *panel, key, name, detail func(item int) string) paletteSource {
	rowOf := func(k string) int {
		return slices.IndexFunc(p.shown, func(item int) bool { return key(item) == k })
	}

	return paletteSource{
		selected: func() (string, func() bool, bool) {
			item := p.item()
			if item < 0 {
				return "", nil, false
			}

			k := key(item)
			still := func() bool {
				item := p.item()
				return item >= 0 && key(item) == k
			}

			return name(item), still, true
		},
		items: func() []paletteEntry {
			entries := make([]paletteEntry, 0, p.count())
			for _, item := range p.shown {
				k := key(item)
				entry := paletteEntry{name: name(item), goTo: func() bool {
					row := rowOf(k)
					if row < 0 {
						return false
					}
					p.selectRow(row, m.listRows(p))
					return true
				}}
				if detail != nil {
					entry.detail = detail(item)
				}
				entries = append(entries, entry)
			}

			return entries
		},
	}
}

// onRemote: what, naming its remote unless it's the session's.
func (m *Model) onRemote(what, remote string) string {
	if remote == "" || remote == m.incus.RemoteName() {
		return what
	}

	return fmt.Sprintf(m.tr.OnRemote, what, remote)
}
