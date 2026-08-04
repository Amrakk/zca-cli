package tui

import (
	"context"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/amrakk/zca-cli/internal/domain"
)

const composerHeight = 5

type focusPane int

const (
	focusChats focusPane = iota
	focusMessages
	focusComposer
)

var paneStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	Padding(0, 1)

type Backend interface {
	ListChats(context.Context) ([]*domain.Chat, error)
	ListMessages(context.Context, *domain.Chat) ([]*domain.Message, error)
	SendText(context.Context, *domain.Chat, string) error
}

type Model struct {
	ctx      context.Context
	backend  Backend
	chats    []*domain.Chat
	messages []*domain.Message
	selected int
	input    textinput.Model
	help     help.Model
	keys     keyMap
	focused  focusPane
	err      string
	sending  bool
	width    int
	height   int
}

type chatsLoadedMsg struct {
	chats []*domain.Chat
	err   error
}

type messagesLoadedMsg struct {
	chatID   string
	messages []*domain.Message
	err      error
}

type messageSentMsg struct {
	err error
}

type refreshMsg struct{}

func New(ctx context.Context, backend Backend) Model {
	if ctx == nil {
		ctx = context.Background()
	}
	input := textinput.New()
	input.Placeholder = "Write a message…"
	return Model{
		ctx: ctx, backend: backend, input: input, help: help.New(), keys: newKeyMap(), focused: focusChats,
	}
}

func (m Model) Init() tea.Cmd {
	if m.backend == nil {
		return nil
	}
	return tea.Batch(m.loadChats(), refresh())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		mainWidth := m.width - m.width/3
		m.input.Width = max(1, mainWidth-6)
		m.help.Width = max(0, mainWidth-4)
	case refreshMsg:
		if m.backend != nil {
			return m, tea.Batch(m.loadChats(), refresh())
		}
	case chatsLoadedMsg:
		if msg.err != nil {
			m.err = msg.err.Error()
			return m, nil
		}
		selectedID := ""
		if chat := m.selectedChat(); chat != nil {
			selectedID = chat.ID
		}
		m.chats = msg.chats
		m.selected = 0
		for i, chat := range m.chats {
			if chat.ID == selectedID {
				m.selected = i
				break
			}
		}
		if chat := m.selectedChat(); chat != nil {
			return m, m.loadMessages(chat)
		}
		m.messages = nil
	case messagesLoadedMsg:
		if msg.err != nil {
			m.err = msg.err.Error()
			return m, nil
		}
		if chat := m.selectedChat(); chat != nil && chat.ID == msg.chatID {
			m.messages = msg.messages
		}
	case messageSentMsg:
		m.sending = false
		if msg.err != nil {
			m.err = msg.err.Error()
			return m, nil
		}
		m.input.Reset()
		m.err = ""
		return m, m.loadChats()
	case tea.KeyMsg:
		if key.Matches(msg, m.keys.quit) {
			return m, tea.Quit
		}
		if key.Matches(msg, m.keys.nextPane) {
			return m, m.moveFocus(1)
		}
		if key.Matches(msg, m.keys.prevPane) {
			return m, m.moveFocus(-1)
		}
		if key.Matches(msg, m.keys.back) {
			switch m.focused {
			case focusComposer:
				return m, m.setFocus(focusMessages)
			case focusMessages:
				return m, m.setFocus(focusChats)
			default:
				return m, nil
			}
		}
		if m.sending {
			return m, nil
		}
		switch m.focused {
		case focusChats:
			switch {
			case key.Matches(msg, m.keys.up):
				if m.selected > 0 {
					m.selected--
					m.messages = nil
					return m, m.loadMessages(m.selectedChat())
				}
			case key.Matches(msg, m.keys.down):
				if m.selected+1 < len(m.chats) {
					m.selected++
					m.messages = nil
					return m, m.loadMessages(m.selectedChat())
				}
			case key.Matches(msg, m.keys.open):
				if m.selectedChat() != nil {
					return m, m.setFocus(focusMessages)
				}
			}
		case focusMessages:
			if key.Matches(msg, m.keys.compose) && m.selectedChat() != nil {
				return m, m.setFocus(focusComposer)
			}
		case focusComposer:
			if key.Matches(msg, m.keys.send) {
				chat := m.selectedChat()
				text := m.input.Value()
				if chat != nil && strings.TrimSpace(text) != "" && m.backend != nil {
					m.sending = true
					m.err = ""
					return m, m.sendText(chat, text)
				}
				return m, nil
			}
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}
	}
	if m.focused == focusComposer {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m *Model) moveFocus(direction int) tea.Cmd {
	next := (int(m.focused) + direction + 3) % 3
	return m.setFocus(focusPane(next))
}

func (m *Model) setFocus(focus focusPane) tea.Cmd {
	m.focused = focus
	if focus == focusComposer {
		return m.input.Focus()
	}
	m.input.Blur()
	return nil
}

func (m Model) View() string {
	if m.width <= 0 || m.height <= 0 {
		return "Loading..."
	}

	sidebarWidth := m.width / 3
	mainWidth := m.width - sidebarWidth
	inputHeight := min(composerHeight, m.height)
	messagesHeight := max(0, m.height-inputHeight)

	sidebar := pane(sidebarWidth, m.height, m.sidebarView(sidebarWidth-4, m.height-2))
	messages := pane(mainWidth, messagesHeight, m.messagesView(mainWidth-4, messagesHeight-2))
	composer := pane(mainWidth, inputHeight, m.composerView(mainWidth-4))

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		sidebar,
		lipgloss.JoinVertical(lipgloss.Left, messages, composer),
	)
}

func (m Model) sidebarView(width, height int) string {
	lines := []string{"Chats"}
	if len(m.chats) == 0 {
		return strings.Join(append(lines, "", "No conversations"), "\n")
	}
	for i, chat := range m.chats {
		if len(lines) >= height {
			break
		}
		prefix := "  "
		if i == m.selected {
			prefix = "> "
		}
		name := chat.Name
		if name == "" {
			name = chat.ThreadID
		}
		line := prefix + name
		if chat.LastMessage != "" {
			line += " — " + compact(chat.LastMessage)
		}
		lines = append(lines, truncate(line, width))
	}
	return strings.Join(lines, "\n")
}

func (m Model) messagesView(width, height int) string {
	chat := m.selectedChat()
	if chat == nil {
		return "Conversation\n\nSelect a chat to start messaging"
	}
	name := chat.Name
	if name == "" {
		name = chat.ThreadID
	}
	lines := []string{truncate(name, width), ""}
	available := max(0, height-len(lines))
	start := max(0, len(m.messages)-available)
	for _, message := range m.messages[start:] {
		sender := message.SenderName
		if message.IsSelf {
			sender = "You"
		} else if sender == "" {
			sender = message.SenderID
		}
		lines = append(lines, truncate(sender+": "+compact(message.Data), width))
	}
	return strings.Join(lines, "\n")
}

func (m Model) composerView(width int) string {
	title := "Message"
	if m.sending {
		title += " (sending...)"
	}
	status := m.help.ShortHelpView(m.keys.shortHelp(m.focused))
	if m.err != "" {
		status = "Error: " + m.err
	}
	return strings.Join([]string{
		truncate(title, width),
		truncate(m.input.View(), width),
		truncate(status, width),
	}, "\n")
}

func (m Model) selectedChat() *domain.Chat {
	if m.selected < 0 || m.selected >= len(m.chats) {
		return nil
	}
	return m.chats[m.selected]
}

func (m Model) loadChats() tea.Cmd {
	return func() tea.Msg {
		chats, err := m.backend.ListChats(m.ctx)
		return chatsLoadedMsg{chats: chats, err: err}
	}
}

func (m Model) loadMessages(chat *domain.Chat) tea.Cmd {
	if chat == nil {
		return nil
	}
	return func() tea.Msg {
		messages, err := m.backend.ListMessages(m.ctx, chat)
		return messagesLoadedMsg{chatID: chat.ID, messages: messages, err: err}
	}
}

func (m Model) sendText(chat *domain.Chat, text string) tea.Cmd {
	return func() tea.Msg {
		return messageSentMsg{err: m.backend.SendText(m.ctx, chat, text)}
	}
}

func refresh() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return refreshMsg{} })
}

func compact(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func truncate(text string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(text) <= width {
		return text
	}
	runes := []rune(text)
	for len(runes) > 0 && lipgloss.Width(string(runes)+"…") > width {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "…"
}

func pane(width, height int, content string) string {
	contentWidth := max(0, width-paneStyle.GetHorizontalBorderSize())
	contentHeight := max(0, height-paneStyle.GetVerticalBorderSize())

	return paneStyle.
		Width(contentWidth).
		Height(contentHeight).
		Render(strings.TrimSpace(content))
}
