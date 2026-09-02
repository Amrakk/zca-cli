package tui

import (
	"strings"

	"charm.land/bubbles/v2/key"
)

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
	help     key.Binding
	nextPane key.Binding
	prevPane key.Binding
	quit     key.Binding
}

func newKeyMap(overrides map[string][]string) keyMap {
	return keyMap{
		up:       configuredBinding(overrides, "up", []string{"up", "k"}, "↑/k", "up"),
		down:     configuredBinding(overrides, "down", []string{"down", "j"}, "↓/j", "down"),
		pageUp:   configuredBinding(overrides, "page_up", []string{"pgup"}, "pgup", "page up"),
		pageDown: configuredBinding(overrides, "page_down", []string{"pgdown"}, "pgdn", "page down"),
		first:    configuredBinding(overrides, "first", []string{"g"}, "g", "first"),
		last:     configuredBinding(overrides, "last", []string{"G"}, "G", "last"),
		open:     configuredBinding(overrides, "open", []string{"enter"}, "enter", "open"),
		compose:  configuredBinding(overrides, "compose", []string{"enter"}, "enter", "compose"),
		send:     configuredBinding(overrides, "send", []string{"enter"}, "enter", "send"),
		back:     configuredBinding(overrides, "back", []string{"esc"}, "esc", "back"),
		search:   configuredBinding(overrides, "search", []string{"/"}, "/", "search"),
		apply:    configuredBinding(overrides, "apply", []string{"enter"}, "enter", "apply"),
		retry:    configuredBinding(overrides, "retry", []string{"r"}, "r", "refresh/retry"),
		help:     configuredBinding(overrides, "help", []string{"?"}, "?", "all shortcuts"),
		nextPane: configuredBinding(overrides, "next_pane", []string{"tab"}, "tab", "next pane"),
		prevPane: configuredBinding(overrides, "previous_pane", []string{"shift+tab"}, "shift+tab", "previous pane"),
		quit:     quitBinding(overrides),
	}
}

func quitBinding(overrides map[string][]string) key.Binding {
	keys := append([]string{"ctrl+c"}, overrides["quit"]...)
	return key.NewBinding(key.WithKeys(keys...), key.WithHelp(strings.Join(keys, "/"), "quit"))
}

func configuredBinding(overrides map[string][]string, action string, defaults []string, label, description string) key.Binding {
	keys := overrides[action]
	if len(keys) == 0 {
		keys = defaults
	} else {
		label = strings.Join(keys, "/")
	}
	return key.NewBinding(key.WithKeys(keys...), key.WithHelp(label, description))
}

func (k keyMap) shortHelp(focus focusPane, searching bool) []key.Binding {
	if searching {
		return []key.Binding{k.apply, k.back, k.quit}
	}
	switch focus {
	case focusChats:
		return []key.Binding{k.up, k.down, k.open, k.search, k.retry, k.help, k.nextPane, k.quit}
	case focusMessages:
		return []key.Binding{k.up, k.down, k.pageUp, k.pageDown, k.last, k.compose, k.retry, k.help, k.back, k.quit}
	case focusComposer:
		return []key.Binding{k.send, k.back, k.help, k.nextPane, k.quit}
	default:
		return []key.Binding{k.quit}
	}
}

func (k keyMap) helpGroups(focus focusPane) []helpGroup {
	current := helpGroup{"Composer", []key.Binding{k.send, k.back}}
	switch focus {
	case focusChats:
		current = helpGroup{"Chats", []key.Binding{k.up, k.down, k.pageUp, k.pageDown, k.first, k.last, k.open, k.search}}
	case focusMessages:
		current = helpGroup{"Messages", []key.Binding{k.up, k.down, k.pageUp, k.pageDown, k.first, k.last, k.compose}}
	}
	return []helpGroup{current, {"Global", []key.Binding{k.nextPane, k.prevPane, k.retry, k.help, k.back, k.quit}}}
}
