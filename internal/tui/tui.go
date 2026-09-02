package tui

import (
	"context"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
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
	StartContactSync(context.Context) bool
}

type Options struct {
	Keys            map[string][]string
	SidebarWidth    int
	WideLayoutWidth int
	Version         string
}

type Model struct {
	ctx              context.Context
	backend          Backend
	chatList         ChatList
	conversation     Conversation
	composer         Composer
	footer           Footer
	helpVisible      bool
	keys             keyMap
	focused          focusPane
	status           domain.AppStatus
	width            int
	height           int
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

type contactSyncStartedMsg struct {
	started bool
}

type refreshMsg struct{}

func New(ctx context.Context, backend Backend, options ...Options) Model {
	if ctx == nil {
		ctx = context.Background()
	}
	var opts Options
	if len(options) > 0 {
		opts = options[0]
	}
	if opts.WideLayoutWidth <= 0 {
		opts.WideLayoutWidth = wideLayoutWidth
	}
	model := Model{
		ctx: ctx, backend: backend, chatList: newChatList(), conversation: newConversation(), composer: newComposer(),
		footer: newFooter(opts.Version), keys: newKeyMap(opts.Keys), focused: focusChats,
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
	case tea.ColorProfileMsg:
		m.footer.setColorProfile(msg.Profile)
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.composer.setWidth(max(1, paneContentWidth(m.theme, m.mainWidth())-2))
		m.chatList.search.SetWidth(max(1, paneContentWidth(m.theme, m.sidebarWidth())-2))
		m.footer.setWidth(m.width)
		m.chatList.ensureSelectedVisible(m.chatList.pageSize(m.chatListContentHeight()))
		m.conversation.resize(paneContentWidth(m.theme, m.mainWidth()), max(0, m.messagePaneHeight()-2), m.theme, time.Now())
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
		m.conversation.reset()
	case messagesLoadedMsg:
		m.conversation.finishLoading(msg.chatID)
		chat := m.chatList.selectedChat()
		if chat == nil || chat.ID != msg.chatID {
			return m, nil
		}
		if msg.err != nil {
			m.conversation.err = msg.err.Error()
			return m, nil
		}
		m.conversation.err = ""
		m.conversation.setMessages(msg.chatID, msg.messages, m.theme, time.Now())
	case messageSentMsg:
		m.composer.finishSend(msg.err)
		if msg.err != nil {
			return m, nil
		}
		if m.chatList.loading {
			return m, nil
		}
		m.chatList.loading = true
		return m, m.loadChats()
	case statusLoadedMsg:
		m.status = msg.status
		if m.footer.manualSync && msg.status.Contacts != domain.ContactSyncRunning {
			m.footer.finishManualSync()
			if msg.status.Contacts == domain.ContactSyncDone && !m.chatList.loading {
				m.chatList.loading = true
				return m, m.loadChats()
			}
		}
	case contactSyncStartedMsg:
		if msg.started {
			m.status.Contacts = domain.ContactSyncRunning
			m.status.ContactError = ""
			return m, m.footer.startManualSync()
		}
	case spinner.TickMsg:
		return m, tea.Batch(m.composer.Update(msg), m.footer.updateSpinner(msg))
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
		if key.Matches(msg, m.keys.help) && (m.focused != focusComposer || m.composer.empty()) {
			m.helpVisible = true
			m.composer.blur()
			return m, nil
		}
		if m.focused != focusComposer && key.Matches(msg, m.keys.retry) {
			if m.chatList.err != "" || m.conversation.err != "" {
				return m, m.retryReads()
			}
			return m, m.startContactSync()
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
				m.conversation.gotoTop()
				return m, nil
			case key.Matches(msg, m.keys.last):
				m.conversation.gotoBottom()
				return m, nil
			default:
				return m, m.conversation.update(msg)
			}
		case focusComposer:
			if key.Matches(msg, m.keys.send) {
				chat := m.chatList.selectedChat()
				if chat != nil && m.backend != nil {
					if text, tick, ok := m.composer.beginSend(); ok {
						return m, tea.Batch(m.sendText(chat, text), tick)
					}
				}
				return m, nil
			}
			return m, m.composer.Update(msg)
		}
	}
	if m.chatList.searching {
		return m, m.chatList.update(msg)
	}
	if m.focused == focusComposer {
		return m, m.composer.Update(msg)
	}

	return m, nil
}

func (m Model) updateSearch(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.keys.back) {
		return m, m.clearSearch()
	}
	if key.Matches(msg, m.keys.apply) {
		m.chatList.applySearch()
		m.conversation.reset()
		return m, m.beginLoadMessages(m.chatList.selectedChat())
	}
	cmd, selectionChanged := m.chatList.updateSearch(msg, m.chatList.pageSize(m.chatListContentHeight()))
	if selectionChanged {
		m.conversation.reset()
	}
	return m, cmd
}

func (m *Model) clearSearch() tea.Cmd {
	m.chatList.clearSearch(m.chatList.pageSize(m.chatListContentHeight()))
	m.conversation.reset()
	return m.beginLoadMessages(m.chatList.selectedChat())
}

func (m *Model) selectChat(index int) tea.Cmd {
	m.chatList.selectChat(index, m.chatList.pageSize(m.chatListContentHeight()))
	m.conversation.reset()
	return m.beginLoadMessages(m.chatList.selectedChat())
}

func (m *Model) moveFocus(direction int) tea.Cmd {
	next := (int(m.focused) + direction + 3) % 3
	return m.setFocus(focusPane(next))
}

func (m *Model) setFocus(focus focusPane) tea.Cmd {
	m.focused = focus
	m.conversation.resize(paneContentWidth(m.theme, m.mainWidth()), max(0, m.messagePaneHeight()-2), m.theme, time.Now())
	if focus == focusComposer {
		return m.composer.focus()
	}
	m.composer.blur()
	return nil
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
	if chat == nil || !m.conversation.beginLoading(chat.ID) {
		return nil
	}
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
	if m.conversation.err != "" {
		return m.beginLoadMessages(m.chatList.selectedChat())
	}
	return nil
}

func (m Model) startContactSync() tea.Cmd {
	if m.backend == nil || m.footer.manualSync || m.status.Contacts == domain.ContactSyncRunning {
		return nil
	}
	return func() tea.Msg {
		return contactSyncStartedMsg{started: m.backend.StartContactSync(m.ctx)}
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
