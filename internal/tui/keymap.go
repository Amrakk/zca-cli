package tui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	up       key.Binding
	down     key.Binding
	pageUp   key.Binding
	pageDown key.Binding
	first    key.Binding
	last     key.Binding
	open     key.Binding
	compose  key.Binding
	send     key.Binding
	back     key.Binding
	search   key.Binding
	apply    key.Binding
	retry    key.Binding
	nextPane key.Binding
	prevPane key.Binding
	quit     key.Binding
}

func newKeyMap() keyMap {
	return keyMap{
		up:       key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		down:     key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		pageUp:   key.NewBinding(key.WithKeys("pgup"), key.WithHelp("pgup", "page up")),
		pageDown: key.NewBinding(key.WithKeys("pgdown"), key.WithHelp("pgdn", "page down")),
		first:    key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "first")),
		last:     key.NewBinding(key.WithKeys("G"), key.WithHelp("G", "last")),
		open:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "open")),
		compose:  key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "compose")),
		send:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "send")),
		back:     key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		search:   key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
		apply:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "apply")),
		retry:    key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "retry")),
		nextPane: key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next pane")),
		prevPane: key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "previous pane")),
		quit:     key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "quit")),
	}
}

func (k keyMap) shortHelp(focus focusPane, searching bool) []key.Binding {
	if searching {
		return []key.Binding{k.apply, k.back, k.quit}
	}
	switch focus {
	case focusChats:
		return []key.Binding{k.up, k.down, k.open, k.search, k.nextPane, k.quit}
	case focusMessages:
		return []key.Binding{k.up, k.down, k.pageUp, k.pageDown, k.last, k.compose, k.back, k.quit}
	case focusComposer:
		return []key.Binding{k.send, k.back, k.nextPane, k.quit}
	default:
		return []key.Binding{k.quit}
	}
}
