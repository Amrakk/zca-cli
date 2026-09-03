package tui

import (
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type helpGroup struct {
	title    string
	bindings []key.Binding
}

type HelpOverlay struct {
	visible    bool
	help       help.Model
	viewport   viewport.Model
	cardWidth  int
	cardHeight int
}

func newHelpOverlay() HelpOverlay {
	return HelpOverlay{help: help.New(), viewport: viewport.New()}
}

func (h *HelpOverlay) applyTheme(isDark bool) {
	h.help.Styles = help.DefaultStyles(isDark)
}

func (h *HelpOverlay) Open(width, height int, keys keyMap, focus focusPane, theme theme) {
	h.visible = true
	h.resize(width, height, keys, focus, theme)
	h.viewport.GotoTop()
}

func (h *HelpOverlay) Close()       { h.visible = false }
func (h HelpOverlay) Visible() bool { return h.visible }

func (h *HelpOverlay) Resize(width, height int, keys keyMap, focus focusPane, theme theme) {
	if h.visible {
		h.resize(width, height, keys, focus, theme)
	}
}

func (h *HelpOverlay) resize(width, height int, keys keyMap, focus focusPane, theme theme) {
	frameWidth := theme.pane.GetHorizontalFrameSize()
	frameHeight := theme.pane.GetVerticalFrameSize()
	maxCardWidth := max(1, width-2)
	body := h.content(keys, focus, theme)

	h.cardWidth = min(maxCardWidth, max(30, lipgloss.Width(body)+frameWidth))
	h.viewport.SoftWrap = true
	h.viewport.SetWidth(max(1, h.cardWidth-frameWidth))
	h.viewport.SetContent(body)
	h.cardHeight = min(max(1, height-2), max(3, h.viewport.TotalLineCount()+frameHeight))
	h.viewport.SetHeight(max(1, h.cardHeight-frameHeight))
}

func (h HelpOverlay) content(keys keyMap, focus focusPane, theme theme) string {
	groups := keys.helpGroups(focus)
	sections := make([]string, 0, len(groups))
	for _, group := range groups {
		sections = append(sections, theme.title.Render(group.title)+"\n"+h.help.FullHelpView([][]key.Binding{group.bindings}))
	}
	closeHelp := keys.help.Help().Key + " or " + keys.back.Help().Key + " close"
	return theme.title.Render("Keyboard shortcuts") + "\n\n" + strings.Join(sections, "\n\n") + "\n\n" + theme.mutedText.Render(closeHelp)
}

func (h *HelpOverlay) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	h.viewport, cmd = h.viewport.Update(msg)
	return cmd
}

func (h HelpOverlay) Layer(theme theme, width, height int) *lipgloss.Layer {
	card := theme.pane.
		Border(lipgloss.ThickBorder()).
		BorderForeground(theme.accent).
		Width(h.cardWidth).
		Height(h.cardHeight).
		Render(h.viewport.View())
	return lipgloss.NewLayer(card).
		X(max(0, (width-lipgloss.Width(card))/2)).
		Y(max(0, (height-lipgloss.Height(card))/2)).
		Z(1)
}
