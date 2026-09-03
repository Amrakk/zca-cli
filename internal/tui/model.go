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

type Model struct {
	ctx              context.Context
	backend          Backend
	chatList         ChatList
	conversation     Conversation
	composer         Composer
	footer           Footer
	help             HelpOverlay
	keys             keyMap
	focused          focusPane
	status           domain.AppStatus
	manualSync       bool
	width            int
	height           int
	sidebarPreferred int
	wideBreakpoint   int
	theme            theme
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
		m.footer.SetColorProfile(msg.Profile)
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.composer.SetWidth(max(1, paneContentWidth(m.theme, m.mainWidth())-2))
		m.chatList.Resize(max(1, paneContentWidth(m.theme, m.sidebarWidth())-2), m.chatListContentHeight())
		m.footer.SetWidth(m.width)
		m.conversation.Resize(paneContentWidth(m.theme, m.mainWidth()), max(0, m.messagePaneHeight()-2), !m.isWide(), m.theme, time.Now())
		m.help.Resize(m.width, m.workspaceHeight(), m.keys, m.focused, m.theme)
	case refreshMsg:
		if m.backend != nil {
			commands := []tea.Cmd{m.loadStatus(), refresh()}
			if !m.chatList.Loading() {
				m.chatList.SetLoading(true)
				commands = append(commands, m.loadChats())
			}
			return m, tea.Batch(commands...)
		}
	case chatsLoadedMsg:
		m.chatList.SetLoading(false)
		m.chatList.SetError(msg.err)
		if msg.err != nil {
			return m, nil
		}
		m.chatList.SetChats(msg.chats, m.chatList.PageSize(m.chatListContentHeight()))
		if chat := m.chatList.Selected(); chat != nil {
			return m, m.beginLoadMessages(chat)
		}
		m.conversation.Reset()
	case messagesLoadedMsg:
		m.conversation.FinishLoading(msg.chatID)
		chat := m.chatList.Selected()
		if chat == nil || chat.ID != msg.chatID {
			return m, nil
		}
		m.conversation.SetError(msg.err)
		if msg.err != nil {
			return m, nil
		}
		m.conversation.SetMessages(msg.chatID, msg.messages, m.theme, time.Now())
	case messageSentMsg:
		m.composer.FinishSend(msg.err)
		if msg.err != nil || m.chatList.Loading() {
			return m, nil
		}
		m.chatList.SetLoading(true)
		return m, m.loadChats()
	case statusLoadedMsg:
		m.status = msg.status
		if m.manualSync && msg.status.Contacts != domain.ContactSyncRunning {
			m.manualSync = false
			if msg.status.Contacts == domain.ContactSyncDone && !m.chatList.Loading() {
				m.chatList.SetLoading(true)
				return m, m.loadChats()
			}
		}
	case contactSyncStartedMsg:
		m.manualSync = msg.started
		if msg.started {
			m.status.Contacts = domain.ContactSyncRunning
			m.status.ContactError = ""
		}
	case spinner.TickMsg:
		return m, m.composer.Update(msg)
	case tea.MouseWheelMsg:
		if m.help.Visible() {
			return m, m.help.Update(msg)
		}
	case tea.KeyPressMsg:
		return m.updateKey(msg)
	}
	if m.chatList.Searching() {
		return m, m.chatList.Update(msg)
	}
	if m.focused == focusComposer {
		return m, m.composer.Update(msg)
	}
	return m, nil
}

func (m Model) updateKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.keys.quit) {
		return m, tea.Quit
	}
	if m.help.Visible() {
		if key.Matches(msg, m.keys.help) || key.Matches(msg, m.keys.back) {
			m.help.Close()
			return m, nil
		}
		return m, m.help.Update(msg)
	}
	if m.chatList.Searching() {
		return m.updateSearch(msg)
	}
	if key.Matches(msg, m.keys.help) && (m.focused != focusComposer || m.composer.Empty()) {
		m.help.Open(m.width, m.workspaceHeight(), m.keys, m.focused, m.theme)
		return m, nil
	}
	if m.focused != focusComposer && key.Matches(msg, m.keys.retry) {
		if m.chatList.Error() != "" || m.conversation.Error() != "" {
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
			if m.chatList.HasSearch() {
				return m, m.clearSearch()
			}
			return m, nil
		}
	}

	switch m.focused {
	case focusChats:
		switch {
		case key.Matches(msg, m.keys.search):
			return m, m.chatList.StartSearch()
		case key.Matches(msg, m.keys.up):
			if m.chatList.Index() > 0 {
				return m, m.selectChat(m.chatList.Index() - 1)
			}
		case key.Matches(msg, m.keys.down):
			if m.chatList.Index()+1 < m.chatList.Count() {
				return m, m.selectChat(m.chatList.Index() + 1)
			}
		case key.Matches(msg, m.keys.pageUp):
			return m, m.selectChat(m.chatList.Index() - m.chatList.PageSize(m.chatListContentHeight()))
		case key.Matches(msg, m.keys.pageDown):
			return m, m.selectChat(m.chatList.Index() + m.chatList.PageSize(m.chatListContentHeight()))
		case key.Matches(msg, m.keys.first):
			return m, m.selectChat(0)
		case key.Matches(msg, m.keys.last):
			return m, m.selectChat(m.chatList.Count() - 1)
		case key.Matches(msg, m.keys.open):
			if m.chatList.Selected() != nil {
				return m, m.setFocus(focusMessages)
			}
		}
	case focusMessages:
		switch {
		case key.Matches(msg, m.keys.compose) && m.chatList.Selected() != nil:
			return m, m.setFocus(focusComposer)
		case key.Matches(msg, m.keys.first):
			m.conversation.GotoTop()
			return m, nil
		case key.Matches(msg, m.keys.last):
			m.conversation.GotoBottom()
			return m, nil
		default:
			return m, m.conversation.Update(msg)
		}
	case focusComposer:
		if key.Matches(msg, m.keys.send) {
			chat := m.chatList.Selected()
			if chat != nil && m.backend != nil {
				if text, tick, ok := m.composer.BeginSend(); ok {
					return m, tea.Batch(m.sendText(chat, text), tick)
				}
			}
			return m, nil
		}
		return m, m.composer.Update(msg)
	}
	return m, nil
}

func (m Model) updateSearch(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.keys.back) {
		return m, m.clearSearch()
	}
	if key.Matches(msg, m.keys.apply) {
		m.chatList.ApplySearch()
		m.conversation.Reset()
		return m, m.beginLoadMessages(m.chatList.Selected())
	}
	cmd, selectionChanged := m.chatList.UpdateSearch(msg, m.chatList.PageSize(m.chatListContentHeight()))
	if selectionChanged {
		m.conversation.Reset()
	}
	return m, cmd
}

func (m *Model) clearSearch() tea.Cmd {
	m.chatList.ClearSearch(m.chatList.PageSize(m.chatListContentHeight()))
	m.conversation.Reset()
	return m.beginLoadMessages(m.chatList.Selected())
}

func (m *Model) selectChat(index int) tea.Cmd {
	m.chatList.Select(index, m.chatList.PageSize(m.chatListContentHeight()))
	m.conversation.Reset()
	return m.beginLoadMessages(m.chatList.Selected())
}

func (m *Model) moveFocus(direction int) tea.Cmd {
	next := (int(m.focused) + direction + 3) % 3
	return m.setFocus(focusPane(next))
}

func (m *Model) setFocus(focus focusPane) tea.Cmd {
	m.focused = focus
	m.conversation.Resize(paneContentWidth(m.theme, m.mainWidth()), max(0, m.messagePaneHeight()-2), !m.isWide(), m.theme, time.Now())
	if focus == focusComposer {
		return m.composer.Focus()
	}
	m.composer.Blur()
	return nil
}
