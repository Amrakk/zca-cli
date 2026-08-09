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
	"github.com/charmbracelet/x/ansi"

	"github.com/amrakk/zca-cli/internal/domain"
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

type focusPane int

const (
	focusChats focusPane = iota
	focusMessages
	focusComposer
)

var (
	accentColor = lipgloss.AdaptiveColor{Light: "#5A56E0", Dark: "#7D7AFF"}
	mutedColor  = lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#9CA3AF"}
	errorColor  = lipgloss.AdaptiveColor{Light: "#B42318", Dark: "#FF6B6B"}

	paneStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(mutedColor).
			Padding(0, 1)
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(accentColor)
	mutedStyle    = lipgloss.NewStyle().Foreground(mutedColor)
	selectedStyle = lipgloss.NewStyle().Bold(true).Foreground(accentColor)
	errorStyle    = lipgloss.NewStyle().Foreground(errorColor)
)

type Backend interface {
	ListChats(context.Context) ([]*domain.Chat, error)
	ListMessages(context.Context, *domain.Chat) ([]*domain.Message, error)
	SendText(context.Context, *domain.Chat, string) error
	Status() domain.AppStatus
}

type Options struct {
	Keys            map[string][]string
	SidebarWidth    int
	WideLayoutWidth int
}

type Model struct {
	ctx              context.Context
	backend          Backend
	chats            []*domain.Chat
	messages         []*domain.Message
	selected         int
	chatOffset       int
	input            textinput.Model
	search           textinput.Model
	viewport         viewport.Model
	searching        bool
	helpVisible      bool
	help             help.Model
	keys             keyMap
	focused          focusPane
	status           domain.AppStatus
	chatsLoading     bool
	messagesLoading  bool
	loadingChatID    string
	sending          bool
	chatErr          string
	messageErr       string
	sendErr          string
	width            int
	height           int
	messageChatID    string
	newMessages      int
	sidebarPreferred int
	wideBreakpoint   int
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

type statusLoadedMsg struct {
	status domain.AppStatus
}

type refreshMsg struct{}

func New(ctx context.Context, backend Backend, options ...Options) Model {
	if ctx == nil {
		ctx = context.Background()
	}
	input := textinput.New()
	input.Placeholder = "Write a message…"
	input.PromptStyle = titleStyle
	input.PlaceholderStyle = mutedStyle
	search := textinput.New()
	search.Prompt = "/ "
	search.Placeholder = "Search chats"
	search.PromptStyle = titleStyle
	search.PlaceholderStyle = mutedStyle
	var opts Options
	if len(options) > 0 {
		opts = options[0]
	}
	if opts.WideLayoutWidth <= 0 {
		opts.WideLayoutWidth = wideLayoutWidth
	}
	return Model{
		ctx: ctx, backend: backend, input: input, search: search,
		viewport: viewport.New(0, 0), help: help.New(), keys: newKeyMap(opts.Keys), focused: focusChats,
		chatsLoading:     backend != nil,
		sidebarPreferred: opts.SidebarWidth, wideBreakpoint: opts.WideLayoutWidth,
	}
}

func (m Model) Init() tea.Cmd {
	if m.backend == nil {
		return nil
	}
	return tea.Batch(m.loadChats(), m.loadStatus(), refresh())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.input.Width = max(1, paneContentWidth(m.mainWidth())-2)
		m.search.Width = max(1, paneContentWidth(m.sidebarWidth())-2)
		m.help.Width = max(0, m.width-2)
		m.ensureSelectedChatVisible()
		m.resizeMessageViewport()
	case refreshMsg:
		if m.backend != nil {
			commands := []tea.Cmd{m.loadStatus(), refresh()}
			if !m.chatsLoading {
				m.chatsLoading = true
				commands = append(commands, m.loadChats())
			}
			return m, tea.Batch(commands...)
		}
	case chatsLoadedMsg:
		m.chatsLoading = false
		if msg.err != nil {
			m.chatErr = msg.err.Error()
			return m, nil
		}
		m.chatErr = ""
		selectedID := ""
		if chat := m.selectedChat(); chat != nil {
			selectedID = chat.ID
		}
		m.chats = msg.chats
		m.normalizeChatSelection(selectedID)
		if chat := m.selectedChat(); chat != nil {
			return m, m.beginLoadMessages(chat)
		}
		m.resetMessages()
	case messagesLoadedMsg:
		if msg.chatID == m.loadingChatID {
			m.messagesLoading = false
			m.loadingChatID = ""
		}
		chat := m.selectedChat()
		if chat == nil || chat.ID != msg.chatID {
			return m, nil
		}
		if msg.err != nil {
			m.messageErr = msg.err.Error()
			return m, nil
		}
		m.messageErr = ""
		m.setMessages(msg.chatID, msg.messages)
	case messageSentMsg:
		m.sending = false
		if msg.err != nil {
			m.sendErr = msg.err.Error()
			return m, nil
		}
		m.input.Reset()
		m.sendErr = ""
		if m.chatsLoading {
			return m, nil
		}
		m.chatsLoading = true
		return m, m.loadChats()
	case statusLoadedMsg:
		m.status = msg.status
	case tea.KeyMsg:
		if key.Matches(msg, m.keys.quit) {
			return m, tea.Quit
		}
		if m.helpVisible {
			if key.Matches(msg, m.keys.help) || key.Matches(msg, m.keys.back) {
				m.helpVisible = false
				return m, m.setFocus(m.focused)
			}
			return m, nil
		}
		if m.searching {
			return m.updateSearch(msg)
		}
		if key.Matches(msg, m.keys.help) && (m.focused != focusComposer || m.input.Value() == "") {
			m.helpVisible = true
			m.input.Blur()
			return m, nil
		}
		if m.focused != focusComposer && key.Matches(msg, m.keys.retry) && (m.chatErr != "" || m.messageErr != "") {
			return m, m.retryReads()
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
				if m.sending {
					return m, nil
				}
				chat := m.selectedChat()
				text := m.input.Value()
				if chat != nil && strings.TrimSpace(text) != "" && m.backend != nil {
					m.sending = true
					m.sendErr = ""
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
		return m, m.beginLoadMessages(m.selectedChat())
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
	return m.beginLoadMessages(m.selectedChat())
}

func (m *Model) moveFocus(direction int) tea.Cmd {
	next := (int(m.focused) + direction + 3) % 3
	return m.setFocus(focusPane(next))
}

func (m *Model) setFocus(focus focusPane) tea.Cmd {
	m.focused = focus
	m.resizeMessageViewport()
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
	if m.width < minTerminalWidth || m.height < minTerminalHeight {
		return minimumSizeView(m.width, m.height)
	}
	if m.helpVisible {
		return m.helpView()
	}

	workspaceHeight := m.workspaceHeight()
	var workspace string
	if m.isWide() {
		sidebarWidth := m.sidebarWidth()
		mainWidth := m.mainWidth()
		messagesHeight := m.messagePaneHeight()
		inputHeight := workspaceHeight - messagesHeight
		sidebar := pane(sidebarWidth, workspaceHeight, m.sidebarView(paneContentWidth(sidebarWidth), workspaceHeight-2), m.focused == focusChats)
		messages := pane(mainWidth, messagesHeight, m.messagesView(paneContentWidth(mainWidth), messagesHeight-2), m.focused == focusMessages)
		composer := pane(mainWidth, inputHeight, m.composerView(paneContentWidth(mainWidth)), m.focused == focusComposer)
		workspace = lipgloss.JoinHorizontal(lipgloss.Top, sidebar, lipgloss.JoinVertical(lipgloss.Left, messages, composer))
	} else {
		contentWidth := paneContentWidth(m.width)
		switch m.focused {
		case focusMessages:
			workspace = pane(m.width, workspaceHeight, m.messagesView(contentWidth, workspaceHeight-2), true)
		case focusComposer:
			workspace = pane(m.width, workspaceHeight, m.composerView(contentWidth), true)
		default:
			workspace = pane(m.width, workspaceHeight, m.sidebarView(contentWidth, workspaceHeight-2), true)
		}
	}
	return lipgloss.JoinVertical(lipgloss.Left, workspace, m.statusView(m.width))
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
	return strings.Join([]string{titleStyle.Render(truncate(header, width)), "", m.viewport.View()}, "\n")
}

func (m Model) composerView(width int) string {
	title := "Message"
	if chat := m.selectedChat(); chat != nil {
		title += " to " + chatName(chat)
	}
	if m.sending {
		title += " (sending...)"
	}
	return strings.Join([]string{
		titleStyle.Render(truncate(title, width)),
		truncate(m.input.View(), width),
	}, "\n")
}

func (m Model) statusView(width int) string {
	status := m.operationalStatus() + " · " + m.help.ShortHelpView(m.keys.shortHelp(m.focused, m.searching))
	style := mutedStyle
	switch {
	case m.sendErr != "":
		status = "Send failed: " + m.sendErr + " · enter retry"
		style = errorStyle
	case m.messageErr != "":
		status = "Messages: " + m.messageErr + " · r retry"
		style = errorStyle
	case m.chatErr != "":
		status = "Chats: " + m.chatErr + " · r retry"
		style = errorStyle
	case m.status.ContactError != "":
		status = "Contacts: " + m.status.ContactError
		style = errorStyle
	case m.status.ListenerError != "":
		status = "Listener: " + m.status.ListenerError
		style = errorStyle
	case m.sending:
		status = "Sending message…"
		style = titleStyle
	case m.messagesLoading:
		status = "Loading messages… · " + m.operationalStatus()
		style = titleStyle
	case m.chatsLoading:
		status = "Refreshing chats… · " + m.operationalStatus()
		style = titleStyle
	}
	return lipgloss.NewStyle().Width(width).Render(style.Render(truncate(status, width)))
}

func (m Model) operationalStatus() string {
	listener := "Listener offline"
	switch m.status.Listener {
	case domain.ListenerConnecting:
		listener = "Listener connecting"
	case domain.ListenerConnected:
		listener = "Live"
	case domain.ListenerDisconnected:
		listener = "Listener disconnected"
	}
	contacts := "Contacts idle"
	switch m.status.Contacts {
	case domain.ContactSyncRunning:
		contacts = "Contacts syncing"
	case domain.ContactSyncDone:
		contacts = "Contacts synced"
	case domain.ContactSyncFailed:
		contacts = "Contacts unavailable"
	}
	return listener + " · " + contacts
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

func (m *Model) beginLoadMessages(chat *domain.Chat) tea.Cmd {
	if chat == nil || (m.messagesLoading && m.loadingChatID == chat.ID) {
		return nil
	}
	m.messagesLoading = true
	m.loadingChatID = chat.ID
	return m.loadMessages(chat)
}

func (m Model) loadStatus() tea.Cmd {
	return func() tea.Msg {
		return statusLoadedMsg{status: m.backend.Status()}
	}
}

func (m *Model) retryReads() tea.Cmd {
	if m.chatErr != "" && !m.chatsLoading {
		m.chatsLoading = true
		return m.loadChats()
	}
	if m.messageErr != "" {
		return m.beginLoadMessages(m.selectedChat())
	}
	return nil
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
	return ansi.Truncate(text, width, "…")
}

func pane(width, height int, content string, focused bool) string {
	style := paneStyle
	if focused {
		style = style.Border(lipgloss.ThickBorder()).BorderForeground(accentColor)
	}
	contentWidth := max(0, width-style.GetHorizontalBorderSize())
	contentHeight := max(0, height-style.GetVerticalBorderSize())

	return style.
		Width(contentWidth).
		Height(contentHeight).
		Render(strings.TrimSpace(content))
}

func paneContentWidth(width int) int {
	return max(0, width-paneStyle.GetHorizontalFrameSize())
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
	if !m.isWide() {
		return m.workspaceHeight()
	}
	return max(0, m.workspaceHeight()-composerHeight)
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
