package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const composerHeight = 3

var paneStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	Padding(0, 1)

type Model struct {
	width  int
	height int
}

func New() Model {
	return Model{}
}

func (Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" || msg.String() == "q" {
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m Model) View() string {
	if m.width <= 0 || m.height <= 0 {
		return "Loading..."
	}

	sidebarWidth := m.width / 3
	mainWidth := m.width - sidebarWidth
	inputHeight := min(composerHeight, m.height)
	messagesHeight := m.height - inputHeight

	sidebar := pane(sidebarWidth, m.height, "Chats\n\nNo conversations")
	messages := pane(mainWidth, messagesHeight, "Conversation\n\nSelect a chat to start messaging")
	composer := pane(mainWidth, inputHeight, "Message")

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		sidebar,
		lipgloss.JoinVertical(lipgloss.Left, messages, composer),
	)
}

func pane(width, height int, content string) string {
	contentWidth := max(0, width-paneStyle.GetHorizontalBorderSize())
	contentHeight := max(0, height-paneStyle.GetVerticalBorderSize())

	return paneStyle.
		Width(contentWidth).
		Height(contentHeight).
		Render(strings.TrimSpace(content))
}
