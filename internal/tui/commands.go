package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/amrakk/zca-cli/internal/domain"
)

type chatsLoadedMsg struct {
	chats []*domain.Chat
	err   error
}

type messagesLoadedMsg struct {
	chatID   string
	messages []*domain.Message
	err      error
}

type (
	messageSentMsg        struct{ err error }
	statusLoadedMsg       struct{ status domain.AppStatus }
	contactSyncStartedMsg struct{ started bool }
	refreshMsg            struct{}
)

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
	if chat == nil || !m.conversation.BeginLoading(chat.ID) {
		return nil
	}
	return m.loadMessages(chat)
}

func (m Model) loadStatus() tea.Cmd {
	return func() tea.Msg { return statusLoadedMsg{status: m.backend.Status()} }
}

func (m *Model) retryReads() tea.Cmd {
	if m.chatList.Error() != "" && !m.chatList.Loading() {
		m.chatList.SetLoading(true)
		return m.loadChats()
	}
	if m.conversation.Error() != "" {
		return m.beginLoadMessages(m.chatList.Selected())
	}
	return nil
}

func (m *Model) startContactSync() tea.Cmd {
	if m.backend == nil || m.manualSync || m.status.Contacts == domain.ContactSyncRunning {
		return nil
	}
	m.manualSync = true
	return func() tea.Msg {
		return contactSyncStartedMsg{started: m.backend.StartContactSync(m.ctx)}
	}
}

func (m Model) sendText(chat *domain.Chat, text string) tea.Cmd {
	return func() tea.Msg { return messageSentMsg{err: m.backend.SendText(m.ctx, chat, text)} }
}

func refresh() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return refreshMsg{} })
}
