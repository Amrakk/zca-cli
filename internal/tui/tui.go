package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/amrakk/zca-cli/internal/domain"
)

type focusPane int

const (
	focusChats focusPane = iota
	focusMessages
	focusComposer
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
	chatList         ChatList
	messages         []*domain.Message
	input            textinput.Model
	viewport         viewport.Model
	helpVisible      bool
	help             help.Model
	keys             keyMap
	focused          focusPane
	status           domain.AppStatus
	messagesLoading  bool
	loadingChatID    string
	sending          bool
	messageErr       string
	sendErr          string
	width            int
	height           int
	messageChatID    string
	newMessages      int
	sidebarPreferred int
	wideBreakpoint   int
	theme            theme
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
	var opts Options
	if len(options) > 0 {
		opts = options[0]
	}
	if opts.WideLayoutWidth <= 0 {
		opts.WideLayoutWidth = wideLayoutWidth
	}
	model := Model{
		ctx: ctx, backend: backend, chatList: newChatList(), input: input,
		viewport: viewport.New(), help: help.New(), keys: newKeyMap(opts.Keys), focused: focusChats,
		sidebarPreferred: opts.SidebarWidth, wideBreakpoint: opts.WideLayoutWidth,
	}
	model.chatList.loading = backend != nil
	model.applyTheme(true)
	return model
}

func (m Model) Init() tea.Cmd {
	if m.backend == nil {
		return tea.RequestBackgroundColor
	}
	return tea.Batch(tea.RequestBackgroundColor, m.loadChats(), m.loadStatus(), refresh())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		m.applyTheme(msg.IsDark())
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.input.SetWidth(max(1, paneContentWidth(m.theme, m.mainWidth())-2))
		m.chatList.search.SetWidth(max(1, paneContentWidth(m.theme, m.sidebarWidth())-2))
		m.help.SetWidth(max(0, m.width-2))
		m.chatList.ensureSelectedVisible(m.chatList.pageSize(m.chatListContentHeight()))
		m.resizeMessageViewport()
	case refreshMsg:
		if m.backend != nil {
			commands := []tea.Cmd{m.loadStatus(), refresh()}
			if !m.chatList.loading {
				m.chatList.loading = true
				commands = append(commands, m.loadChats())
			}
			return m, tea.Batch(commands...)
		}
	case chatsLoadedMsg:
		m.chatList.loading = false
		if msg.err != nil {
			m.chatList.err = msg.err.Error()
			return m, nil
		}
		m.chatList.err = ""
		m.chatList.setChats(msg.chats, m.chatList.pageSize(m.chatListContentHeight()))
		if chat := m.chatList.selectedChat(); chat != nil {
			return m, m.beginLoadMessages(chat)
		}
		m.resetMessages()
	case messagesLoadedMsg:
		if msg.chatID == m.loadingChatID {
			m.messagesLoading = false
			m.loadingChatID = ""
		}
		chat := m.chatList.selectedChat()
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
		if m.chatList.loading {
			return m, nil
		}
		m.chatList.loading = true
		return m, m.loadChats()
	case statusLoadedMsg:
		m.status = msg.status
	case tea.KeyPressMsg:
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
		if m.chatList.searching {
			return m.updateSearch(msg)
		}
		if key.Matches(msg, m.keys.help) && (m.focused != focusComposer || m.input.Value() == "") {
			m.helpVisible = true
			m.input.Blur()
			return m, nil
		}
		if m.focused != focusComposer && key.Matches(msg, m.keys.retry) && (m.chatList.err != "" || m.messageErr != "") {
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
				if m.chatList.search.Value() != "" {
					return m, m.clearSearch()
				}
				return m, nil
			}
		}
		switch m.focused {
		case focusChats:
			chatCount := len(m.chatList.filteredChats())
			switch {
			case key.Matches(msg, m.keys.search):
				return m, m.chatList.startSearch()
			case key.Matches(msg, m.keys.up):
				if m.chatList.selected > 0 {
					return m, m.selectChat(m.chatList.selected - 1)
				}
			case key.Matches(msg, m.keys.down):
				if m.chatList.selected+1 < chatCount {
					return m, m.selectChat(m.chatList.selected + 1)
				}
			case key.Matches(msg, m.keys.pageUp):
				return m, m.selectChat(m.chatList.selected - m.chatList.pageSize(m.chatListContentHeight()))
			case key.Matches(msg, m.keys.pageDown):
				return m, m.selectChat(m.chatList.selected + m.chatList.pageSize(m.chatListContentHeight()))
			case key.Matches(msg, m.keys.first):
				return m, m.selectChat(0)
			case key.Matches(msg, m.keys.last):
				return m, m.selectChat(chatCount - 1)
			case key.Matches(msg, m.keys.open):
				if m.chatList.selectedChat() != nil {
					return m, m.setFocus(focusMessages)
				}
			}
		case focusMessages:
			switch {
			case key.Matches(msg, m.keys.compose) && m.chatList.selectedChat() != nil:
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
				chat := m.chatList.selectedChat()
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
	if m.chatList.searching {
		return m, m.chatList.update(msg)
	}
	if m.focused == focusComposer {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m Model) updateSearch(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.keys.back) {
		return m, m.clearSearch()
	}
	if key.Matches(msg, m.keys.apply) {
		m.chatList.applySearch()
		m.resetMessages()
		return m, m.beginLoadMessages(m.chatList.selectedChat())
	}
	cmd, selectionChanged := m.chatList.updateSearch(msg, m.chatList.pageSize(m.chatListContentHeight()))
	if selectionChanged {
		m.resetMessages()
	}
	return m, cmd
}

func (m *Model) clearSearch() tea.Cmd {
	m.chatList.clearSearch(m.chatList.pageSize(m.chatListContentHeight()))
	m.resetMessages()
	return m.beginLoadMessages(m.chatList.selectedChat())
}

func (m *Model) selectChat(index int) tea.Cmd {
	m.chatList.selectChat(index, m.chatList.pageSize(m.chatListContentHeight()))
	m.resetMessages()
	return m.beginLoadMessages(m.chatList.selectedChat())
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

func (m Model) messagesView(width, _ int) string {
	chat := m.chatList.selectedChat()
	if chat == nil {
		return "Conversation\n\nSelect a chat to start messaging"
	}
	header := chatName(chat) + " · " + chatType(chat)
	if m.newMessages > 0 {
		header += fmt.Sprintf(" · %d new ↓", m.newMessages)
	}
	return strings.Join([]string{m.theme.title.Render(truncate(header, width)), "", m.viewport.View()}, "\n")
}

func (m Model) composerView(width int) string {
	title := "Message"
	if chat := m.chatList.selectedChat(); chat != nil {
		title += " to " + chatName(chat)
	}
	if m.sending {
		title += " (sending...)"
	}
	return strings.Join([]string{
		m.theme.title.Render(truncate(title, width)),
		truncate(m.input.View(), width),
	}, "\n")
}

func (m Model) statusView(width int) string {
	status := m.operationalStatus() + " · " + m.help.ShortHelpView(m.keys.shortHelp(m.focused, m.chatList.searching))
	style := m.theme.mutedText
	switch {
	case m.sendErr != "":
		status = "Send failed: " + m.sendErr + " · enter retry"
		style = m.theme.errorText
	case m.messageErr != "":
		status = "Messages: " + m.messageErr + " · r retry"
		style = m.theme.errorText
	case m.chatList.err != "":
		status = "Chats: " + m.chatList.err + " · r retry"
		style = m.theme.errorText
	case m.status.ContactError != "":
		status = "Contacts: " + m.status.ContactError
		style = m.theme.errorText
	case m.status.ListenerError != "":
		status = "Listener: " + m.status.ListenerError
		style = m.theme.errorText
	case m.sending:
		status = "Sending message…"
		style = m.theme.title
	case m.messagesLoading:
		status = "Loading messages… · " + m.operationalStatus()
		style = m.theme.title
	case m.chatList.loading:
		status = "Refreshing chats… · " + m.operationalStatus()
		style = m.theme.title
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
	if m.chatList.err != "" && !m.chatList.loading {
		m.chatList.loading = true
		return m.loadChats()
	}
	if m.messageErr != "" {
		return m.beginLoadMessages(m.chatList.selectedChat())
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
