package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	composerHeight    = 4
	footerHeight      = 1
	wideLayoutWidth   = 80
	minTerminalWidth  = 40
	minTerminalHeight = 10
	sidebarMinWidth   = 28
	sidebarMaxWidth   = 36
)

func (m Model) View() tea.View {
	view := tea.NewView(m.viewContent())
	view.AltScreen = true
	return view
}

func (m Model) viewContent() string {
	if m.width <= 0 || m.height <= 0 {
		return "Loading..."
	}
	if m.width < minTerminalWidth || m.height < minTerminalHeight {
		return minimumSizeView(m.width, m.height)
	}
	workspaceHeight := m.workspaceHeight()
	var workspace string
	if m.isWide() {
		sidebarWidth := m.sidebarWidth()
		mainWidth := m.mainWidth()
		messagesHeight := m.messagePaneHeight()
		inputHeight := workspaceHeight - messagesHeight
		sidebar := pane(m.theme, sidebarWidth, workspaceHeight, m.chatList.View(m.theme, paneContentWidth(m.theme, sidebarWidth), workspaceHeight-2, time.Now()), m.focused == focusChats)
		messages := pane(m.theme, mainWidth, messagesHeight, m.conversation.View(m.chatList.Selected(), m.theme, paneContentWidth(m.theme, mainWidth)), m.focused == focusMessages)
		composer := pane(m.theme, mainWidth, inputHeight, m.composer.View(m.chatList.Selected(), m.theme, paneContentWidth(m.theme, mainWidth)), m.focused == focusComposer)
		workspace = lipgloss.JoinHorizontal(lipgloss.Top, sidebar, lipgloss.JoinVertical(lipgloss.Left, messages, composer))
	} else {
		contentWidth := paneContentWidth(m.theme, m.width)
		if m.focused == focusChats {
			workspace = pane(m.theme, m.width, workspaceHeight, m.chatList.View(m.theme, contentWidth, workspaceHeight-2, time.Now()), true)
		} else {
			messagesHeight := m.messagePaneHeight()
			messages := pane(m.theme, m.width, messagesHeight, m.conversation.View(m.chatList.Selected(), m.theme, contentWidth), m.focused == focusMessages)
			composer := pane(m.theme, m.width, workspaceHeight-messagesHeight, m.composer.View(m.chatList.Selected(), m.theme, contentWidth), m.focused == focusComposer)
			workspace = lipgloss.JoinVertical(lipgloss.Left, messages, composer)
		}
	}
	footer := m.footer.View(m.status, m.chatList, m.conversation, m.composer, m.keys, m.focused, m.theme, m.width)
	base := lipgloss.JoinVertical(lipgloss.Left, workspace, footer)
	if !m.help.Visible() {
		return base
	}
	return lipgloss.NewCompositor(
		lipgloss.NewLayer(base),
		m.help.Layer(m.theme, m.width, workspaceHeight),
	).Render()
}

func truncate(text string, width int) string {
	if width <= 0 {
		return ""
	}
	return ansi.Truncate(text, width, "…")
}

func pane(theme theme, width, height int, content string, focused bool) string {
	style := theme.pane
	if focused {
		style = style.Border(lipgloss.ThickBorder()).BorderForeground(theme.accent)
	}
	return style.
		Width(max(0, width)).
		Height(max(0, height)).
		Render(strings.TrimSpace(content))
}

func paneContentWidth(theme theme, width int) int {
	return max(0, width-theme.pane.GetHorizontalFrameSize())
}

func (m Model) isWide() bool {
	return m.width >= m.wideBreakpoint
}

func (m Model) workspaceHeight() int {
	return max(0, m.height-footerHeight)
}

func (m Model) sidebarWidth() int {
	if !m.isWide() {
		return m.width
	}
	if m.sidebarPreferred > 0 {
		return min(m.width/2, max(sidebarMinWidth, m.sidebarPreferred))
	}
	return min(sidebarMaxWidth, max(sidebarMinWidth, m.width/3))
}

func (m Model) mainWidth() int {
	if !m.isWide() {
		return m.width
	}
	return m.width - m.sidebarWidth()
}

func (m Model) messagePaneHeight() int {
	return max(0, m.workspaceHeight()-composerHeight)
}

func (m Model) chatListContentHeight() int {
	return max(0, m.workspaceHeight()-m.theme.pane.GetVerticalBorderSize())
}

func minimumSizeView(width, height int) string {
	lines := []string{truncate("Terminal too small", width)}
	if height > 1 {
		lines = append(lines, truncate(fmt.Sprintf("Resize to at least %d×%d", minTerminalWidth, minTerminalHeight), width))
	}
	return lipgloss.NewStyle().
		Width(max(0, width)).
		Height(max(0, height)).
		Align(lipgloss.Center).
		AlignVertical(lipgloss.Center).
		Render(strings.Join(lines, "\n"))
}
