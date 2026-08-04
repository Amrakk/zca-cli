package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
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
	ctx           context.Context
	backend       Backend
	chats         []*domain.Chat
	messages      []*domain.Message
	selected      int
	chatOffset    int
	input         textinput.Model
	search        textinput.Model
	viewport      viewport.Model
	searching     bool
	help          help.Model
	keys          keyMap
	focused       focusPane
	err           string
	sending       bool
	width         int
	height        int
	messageChatID string
	newMessages   int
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
	search := textinput.New()
	search.Prompt = "/ "
	search.Placeholder = "Search chats"
	return Model{
		ctx: ctx, backend: backend, input: input, search: search,
		viewport: viewport.New(0, 0), help: help.New(), keys: newKeyMap(), focused: focusChats,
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
		m.search.Width = max(1, m.width/3-6)
		m.help.Width = max(0, mainWidth-4)
		m.ensureSelectedChatVisible()
		m.resizeMessageViewport()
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
		m.normalizeChatSelection(selectedID)
		if chat := m.selectedChat(); chat != nil {
			return m, m.loadMessages(chat)
		}
		m.resetMessages()
	case messagesLoadedMsg:
		if msg.err != nil {
			m.err = msg.err.Error()
			return m, nil
		}
		if chat := m.selectedChat(); chat != nil && chat.ID == msg.chatID {
			m.setMessages(msg.chatID, msg.messages)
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
		if m.searching {
			return m.updateSearch(msg)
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
				if m.search.Value() != "" {
					return m, m.clearSearch()
				}
				return m, nil
			}
		}
		if m.sending {
			return m, nil
		}
		switch m.focused {
		case focusChats:
			chatCount := len(m.filteredChats())
			switch {
			case key.Matches(msg, m.keys.search):
				m.searching = true
				m.search.CursorEnd()
				return m, m.search.Focus()
			case key.Matches(msg, m.keys.up):
				if m.selected > 0 {
					return m, m.selectChat(m.selected - 1)
				}
			case key.Matches(msg, m.keys.down):
				if m.selected+1 < chatCount {
					return m, m.selectChat(m.selected + 1)
				}
			case key.Matches(msg, m.keys.pageUp):
				return m, m.selectChat(m.selected - m.chatPageSize())
			case key.Matches(msg, m.keys.pageDown):
				return m, m.selectChat(m.selected + m.chatPageSize())
			case key.Matches(msg, m.keys.first):
				return m, m.selectChat(0)
			case key.Matches(msg, m.keys.last):
				return m, m.selectChat(chatCount - 1)
			case key.Matches(msg, m.keys.open):
				if m.selectedChat() != nil {
					return m, m.setFocus(focusMessages)
				}
			}
		case focusMessages:
			switch {
			case key.Matches(msg, m.keys.compose) && m.selectedChat() != nil:
				return m, m.setFocus(focusComposer)
			case key.Matches(msg, m.keys.first):
				m.viewport.GotoTop()
				return m, nil
			case key.Matches(msg, m.keys.last):
				m.viewport.GotoBottom()
				m.newMessages = 0
				return m, nil
			default:
				var cmd tea.Cmd
				m.viewport, cmd = m.viewport.Update(msg)
				if m.viewport.AtBottom() {
					m.newMessages = 0
				}
				return m, cmd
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
	if m.searching {
		var cmd tea.Cmd
		m.search, cmd = m.search.Update(msg)
		return m, cmd
	}
	if m.focused == focusComposer {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m Model) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.keys.back) {
		return m, m.clearSearch()
	}
	if key.Matches(msg, m.keys.apply) {
		m.searching = false
		m.search.Blur()
		m.resetMessages()
		return m, m.loadMessages(m.selectedChat())
	}
	selectedID := ""
	if chat := m.selectedChat(); chat != nil {
		selectedID = chat.ID
	}
	var cmd tea.Cmd
	m.search, cmd = m.search.Update(msg)
	m.normalizeChatSelection(selectedID)
	if chat := m.selectedChat(); chat == nil || chat.ID != selectedID {
		m.resetMessages()
	}
	return m, cmd
}

func (m *Model) clearSearch() tea.Cmd {
	selectedID := ""
	if chat := m.selectedChat(); chat != nil {
		selectedID = chat.ID
	}
	m.searching = false
	m.search.Reset()
	m.search.Blur()
	m.normalizeChatSelection(selectedID)
	m.resetMessages()
	return m.loadMessages(m.selectedChat())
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

func (m Model) messagesView(width, _ int) string {
	chat := m.selectedChat()
	if chat == nil {
		return "Conversation\n\nSelect a chat to start messaging"
	}
	header := chatName(chat) + " · " + chatType(chat)
	if m.newMessages > 0 {
		header += fmt.Sprintf(" · %d new ↓", m.newMessages)
	}
	return strings.Join([]string{truncate(header, width), "", m.viewport.View()}, "\n")
}

func (m Model) composerView(width int) string {
	title := "Message"
	if m.sending {
		title += " (sending...)"
	}
	status := m.help.ShortHelpView(m.keys.shortHelp(m.focused, m.searching))
	if m.err != "" {
		status = "Error: " + m.err
	}
	return strings.Join([]string{
		truncate(title, width),
		truncate(m.input.View(), width),
		truncate(status, width),
	}, "\n")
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
