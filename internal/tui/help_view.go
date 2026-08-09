package tui

import (
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
)

type helpGroup struct {
	title    string
	bindings []key.Binding
}

func (m Model) helpView() string {
	closeHelp := m.keys.help.Help().Key + " or " + m.keys.back.Help().Key + " close"
	if m.width < 50 || m.height < 16 {
		body := m.theme.title.Render("Keyboard shortcuts") + "\n\nResize to at least 50×16 to view help\n\n" + m.theme.mutedText.Render(closeHelp)
		return lipgloss.NewStyle().Width(m.width).Height(m.height).
			Align(lipgloss.Center).AlignVertical(lipgloss.Center).Render(body)
	}
	groups := m.keys.helpGroups(m.focused)
	columns := make([]string, 0, len(groups))
	for _, group := range groups {
		columns = append(columns, helpColumn(m.theme, group))
	}

	shortcuts := lipgloss.JoinHorizontal(lipgloss.Top, columns...)
	body := m.theme.title.Render("Keyboard shortcuts") + "\n\n" + shortcuts + "\n\n" + m.theme.mutedText.Render(closeHelp)
	cardWidth := min(m.width-4, max(30, lipgloss.Width(shortcuts)+4))
	cardHeight := min(m.height-2, lipgloss.Height(body)+2)
	card := pane(m.theme, cardWidth, cardHeight, body, true)
	return lipgloss.NewStyle().Width(m.width).Height(m.height).
		Align(lipgloss.Center).AlignVertical(lipgloss.Center).Render(card)
}

func helpColumn(theme theme, group helpGroup) string {
	keys := make([]string, 0, len(group.bindings))
	descriptions := make([]string, 0, len(group.bindings))
	for _, binding := range group.bindings {
		help := binding.Help()
		keys = append(keys, help.Key)
		descriptions = append(descriptions, help.Desc)
	}
	content := lipgloss.JoinHorizontal(lipgloss.Top,
		theme.title.Render(strings.Join(append([]string{group.title, ""}, keys...), "\n")),
		"  ",
		strings.Join(append([]string{"", ""}, descriptions...), "\n"),
	)
	return lipgloss.NewStyle().PaddingRight(4).Render(content)
}
