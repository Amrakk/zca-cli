package tui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	up       key.Binding
	down     key.Binding
	open     key.Binding
	compose  key.Binding
	send     key.Binding
	back     key.Binding
	nextPane key.Binding
	prevPane key.Binding
	quit     key.Binding
}

func newKeyMap() keyMap {
	return keyMap{
		up:       key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		down:     key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		open:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "open")),
		compose:  key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "compose")),
		send:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "send")),
		back:     key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		nextPane: key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next pane")),
		prevPane: key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "previous pane")),
		quit:     key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "quit")),
	}
}

func (k keyMap) shortHelp(focus focusPane) []key.Binding {
	switch focus {
	case focusChats:
		return []key.Binding{k.up, k.down, k.open, k.nextPane, k.quit}
	case focusMessages:
		return []key.Binding{k.compose, k.back, k.nextPane, k.quit}
	case focusComposer:
		return []key.Binding{k.send, k.back, k.nextPane, k.quit}
	default:
		return []key.Binding{k.quit}
	}
}
