package tui

import (
	"fmt"
	"slices"
	"unicode"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	filterView       = "filter"
	filterPrefixView = "filterPrefix"
	// promptColour is the foreground of the filter views.
	promptColour = "\x1b[32m"
)

// filter is the footer prompt: a list's filter, or the main panel's search.
type filter struct {
	active bool
	search bool
	// dock: the search is the dock's active tab's, not main's.
	dock bool
	// panel is the list being filtered, "" while searching.
	panel string
	input textinput.Model
	// ox is the view origin that keeps the cursor in sight.
	ox int
}

// newEditorInput is the input a prompt types into.
func newEditorInput() textinput.Model {
	input := textinput.New()
	input.Prompt = ""
	input.SetVirtualCursor(false)
	input.KeyMap = editorKeys()
	input.Focus()

	return input
}

// editorKeys are the line editor's, as far as textinput has them;
// its yank (ctrl+y) and overwrite (insert) it hasn't.
func editorKeys() textinput.KeyMap {
	keys := textinput.DefaultKeyMap()
	keys.WordForward.SetKeys("alt+right", "alt+f")
	keys.WordBackward.SetKeys("alt+left", "alt+b")
	keys.DeleteWordBackward.SetKeys("alt+backspace", "ctrl+w")
	keys.DeleteWordForward.SetEnabled(false)
	keys.Paste.SetEnabled(false)
	keys.AcceptSuggestion.SetEnabled(false)
	keys.NextSuggestion.SetEnabled(false)
	keys.PrevSuggestion.SetEnabled(false)

	return keys
}

// altLetter is SimpleEditor typing alt+letter, bar the word keys.
func altLetter(msg tea.KeyPressMsg) (tea.KeyPressMsg, bool) {
	if msg.Mod != tea.ModAlt || msg.Text != "" || !unicode.IsPrint(msg.Code) ||
		key.Matches(msg, editorKeys().WordForward, editorKeys().WordBackward) {
		return msg, false
	}

	return tea.KeyPressMsg{Code: msg.Code, Text: string(msg.Code)}, true
}

// isEditorKey is whether SimpleEditor takes msg: a key it doesn't falls
// through to the global bindings.
func isEditorKey(msg tea.KeyPressMsg) bool {
	if _, ok := altLetter(msg); ok || msg.Text != "" {
		return true
	}

	k := editorKeys()
	bindings := []key.Binding{
		k.CharacterForward, k.CharacterBackward, k.WordForward, k.WordBackward,
		k.DeleteWordBackward, k.DeleteAfterCursor, k.DeleteBeforeCursor,
		k.DeleteCharacterBackward, k.DeleteCharacterForward, k.LineStart, k.LineEnd,
		key.NewBinding(key.WithKeys("ctrl+y", "insert")),
	}

	return key.Matches(msg, bindings...)
}

// openFilter: what was typed before stays.
func (m *Model) openFilter(p *panel) {
	m.filter.active = true
	m.filter.panel = p.name
	m.focusView(filterView)
}

func (m *Model) openSearch() {
	if m.filter.active {
		m.clearFilter()
	}

	m.filter.active = true
	m.filter.search = true
	m.filter.dock = m.currentView() == dockView
	m.searched().autoscroll = false
	m.focusView(filterView)
}

// searched is the pane the search is on.
func (m *Model) searched() *pane {
	if tab := m.activeTab(); m.filter.dock && tab != nil {
		return &tab.pane
	}

	return &m.main
}

func (m *Model) searchView() string {
	if m.filter.dock {
		return dockView
	}

	return mainView
}

func (m *Model) editFilter(msg tea.Msg) tea.Cmd {
	before := m.filter.input.Value()

	var cmd tea.Cmd
	m.filter.input, cmd = m.filter.input.Update(msg)
	if needle := m.filter.input.Value(); needle != before {
		m.onNeedle(needle)
	}

	return cmd
}

func (m *Model) onNeedle(needle string) {
	if !m.filter.search {
		m.refilter(m.filter.panel)
		return
	}

	if needle == "" {
		m.searched().clearSearch()
		return
	}

	m.searched().find(needle)
}

// searchKey is n, N and esc for a view being searched, ahead
// of any binding.
func (m *Model) searchKey(key string) bool {
	var searched *pane
	switch view, tab := m.currentView(), m.activeTab(); {
	case view == mainView:
		searched = &m.main
	case view == dockView && tab != nil:
		searched = &tab.pane
	}
	if searched == nil || !searched.searching() {
		return false
	}

	switch key {
	case "n":
		searched.nextMatch(1)
	case "N":
		searched.nextMatch(-1)
	case "esc":
		searched.clearSearch()
		if m.filter.search {
			m.clearFilter()
		}
	default:
		return false
	}

	return true
}

func (m *Model) escapeFilterPrompt() {
	if m.paletteOpen() {
		m.closeMenu()
		return
	}

	if m.daemon.filtering {
		m.clearFilter()
		return
	}

	search, view, panel := m.filter.search, m.searchView(), m.filter.panel
	m.clearFilter()
	if panel == remotesView {
		m.selectRemoteRow(m.incus.RemoteName())
	}

	if search {
		m.leaveSearchPrompt(view)
		return
	}

	m.returnFocus()
}

func (m *Model) commitFilter() tea.Cmd {
	if m.paletteOpen() {
		return m.pressMenu()
	}

	search, view := m.filter.search, m.searchView()
	if m.filter.input.Value() == "" {
		m.clearFilter()
	}

	if m.daemon.filtering {
		m.daemon.filtering = false
		return nil
	}

	if search {
		m.leaveSearchPrompt(view)
		return nil
	}

	m.returnFocus()

	return nil
}

// leaveSearchPrompt: back to the view searched, the prompt off the stack,
// or its esc would return to it.
func (m *Model) leaveSearchPrompt(view string) {
	m.focusView(view)
	m.focus = slices.DeleteFunc(m.focus, func(view string) bool { return view == filterView })
}

func (m *Model) clearFilter() {
	if m.filter.search {
		m.searched().clearSearch()
	}

	m.filter.active = false
	m.filter.search = false
	m.filter.dock = false
	m.daemon.filtering = false
	m.filter.input.Reset()
	m.filter.ox = 0

	name := m.filter.panel
	m.filter.panel = ""
	m.refilter(name)
}

// filteredPanel is the list named, the palette's menu included.
func (m *Model) filteredPanel(name string) *panel {
	if name == menuView {
		if mn := m.topMenu(); mn != nil {
			return mn.list
		}
		return nil
	}

	return m.panelNamed(name)
}

// refilter resets a filtered list's origin and draws it again.
func (m *Model) refilter(name string) {
	p := m.filteredPanel(name)
	if p == nil {
		return
	}

	p.origin = 0
	m.filterList(p)
	p.selectRow(p.selected, m.listRows(p))
}

func (m *Model) moveFilteredSelection(step int) {
	if p := m.filteredPanel(m.filter.panel); p != nil {
		m.moveSelection(p, step)
	}
}

// filterFollowsFocus ends a filter once its
// list is off the stack, a search once main is.
func (m *Model) filterFollowsFocus() {
	switch {
	case m.filter.panel == menuView:
		if m.topMenu() == nil {
			m.clearFilter()
		}
	case m.filter.panel != "" && !slices.Contains(m.focus, m.filter.panel):
		m.clearFilter()
	case m.filter.search && !slices.Contains(m.focus, m.searchView()):
		m.clearFilter()
	}
}

func (m *Model) filterPrompt() string {
	if m.paletteOpen() {
		if mn := m.topMenu(); mn != nil && mn.prompt != "" {
			return mn.prompt + ": "
		}

		return m.tr.CommandPalettePrompt + ": "
	}

	if !m.filter.search {
		return m.tr.FilterPrompt + ": "
	}

	if !m.searched().searching() {
		return m.tr.SearchPrompt + ": "
	}

	index, total := m.searched().matchStatus()
	if total == 0 {
		return fmt.Sprintf("%s (%s): ", m.tr.SearchPrompt, m.tr.NoMatches)
	}

	return fmt.Sprintf("%s ("+m.tr.MatchOf+"): ", m.tr.SearchPrompt, index+1, total)
}

func (m *Model) filterCursorX() int {
	value := []rune(m.filter.input.Value())

	return ansi.StringWidth(string(value[:m.filter.input.Position()]))
}

// fitFilter keeps the filter prompt's cursor in sight.
func (m *Model) fitFilter() {
	d, ok := m.dims()[filterView]
	if !ok {
		return
	}
	w, _ := size(d)

	cursor, usable := m.filterCursorX(), w-1
	switch {
	case cursor > m.filter.ox+usable:
		m.filter.ox = cursor - usable
	case cursor < m.filter.ox:
		m.filter.ox = cursor
	}
}

func (m *Model) filterLine(width int) string {
	text := ansi.Cut(m.filter.input.Value(), m.filter.ox, m.filter.ox+width)
	if m.currentView() == filterView {
		if !m.theme.dark {
			return promptColour + text + reset
		}

		return bold + brighten(promptColour) + text + reset
	}

	return tint(text, promptColour)
}

func (m *Model) filterList(p *panel) {
	needle := ""
	if m.filter.panel == p.name {
		needle = m.filter.input.Value()
	}

	p.filter(needle, m.cfg.UserConfig.Ignore)
}

func typedKey(msg tea.KeyPressMsg) tea.KeyPressMsg {
	letter, _ := altLetter(msg)
	return letter
}
