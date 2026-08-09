package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/amrakk/zca-cli/internal/domain"
)

const chatListHeaderHeight = 3

func (m Model) filteredChats() []*domain.Chat {
	query := strings.ToLower(strings.TrimSpace(m.search.Value()))
	if query == "" {
		return m.chats
	}
	filtered := make([]*domain.Chat, 0, len(m.chats))
	for _, chat := range m.chats {
		if strings.Contains(strings.ToLower(chatName(chat)+" "+chat.LastMessage), query) {
			filtered = append(filtered, chat)
		}
	}
	return filtered
}

func (m Model) selectedChat() *domain.Chat {
	chats := m.filteredChats()
	if m.selected < 0 || m.selected >= len(chats) {
		return nil
	}
	return chats[m.selected]
}

func (m *Model) normalizeChatSelection(preferredID string) {
	chats := m.filteredChats()
	if len(chats) == 0 {
		m.selected = 0
		m.chatOffset = 0
		return
	}
	m.selected = 0
	for i, chat := range chats {
		if chat.ID == preferredID {
			m.selected = i
			break
		}
	}
	m.ensureSelectedChatVisible()
}

func (m *Model) selectChat(index int) tea.Cmd {
	chats := m.filteredChats()
	if len(chats) == 0 {
		m.selected = 0
		m.chatOffset = 0
		m.resetMessages()
		return nil
	}
	m.selected = min(max(0, index), len(chats)-1)
	m.ensureSelectedChatVisible()
	m.resetMessages()
	return m.beginLoadMessages(m.selectedChat())
}

func (m *Model) ensureSelectedChatVisible() {
	pageSize := m.chatPageSize()
	if m.selected < m.chatOffset {
		m.chatOffset = m.selected
	}
	if m.selected >= m.chatOffset+pageSize {
		m.chatOffset = m.selected - pageSize + 1
	}
	maxOffset := max(0, len(m.filteredChats())-pageSize)
	m.chatOffset = min(max(0, m.chatOffset), maxOffset)
}

func (m Model) chatPageSize() int {
	contentHeight := max(0, m.workspaceHeight()-m.theme.pane.GetVerticalBorderSize())
	return max(1, (contentHeight-chatListHeaderHeight)/2)
}

func (m Model) sidebarView(width, height int) string {
	lines := []string{m.theme.title.Render("Chats"), m.theme.mutedText.Render(truncate(m.searchView(), width)), ""}
	chats := m.filteredChats()
	switch {
	case len(m.chats) == 0:
		return strings.Join(append(lines, "No conversations yet"), "\n")
	case len(chats) == 0:
		return strings.Join(append(lines, "No matching chats"), "\n")
	}

	pageSize := max(1, (height-chatListHeaderHeight)/2)
	start := min(m.chatOffset, len(chats)-1)
	end := min(len(chats), start+pageSize)
	now := time.Now()
	for i := start; i < end; i++ {
		chat := chats[i]
		marker := "  "
		if i == m.selected {
			marker = "> "
		}
		primary := joinColumns(marker+chatName(chat), relativeInteractionTime(chat.LastInteraction, now), width)
		if i == m.selected {
			primary = m.theme.selected.Render(primary)
		}
		lines = append(lines, primary, m.theme.mutedText.Render(truncate("  "+chatType(chat)+" · "+chatPreview(chat), width)))
	}
	return strings.Join(lines, "\n")
}

func (m Model) searchView() string {
	if m.searching {
		return m.search.View()
	}
	if query := m.search.Value(); query != "" {
		return "/ " + query
	}
	return "/ Search chats"
}

func chatName(chat *domain.Chat) string {
	if chat.Name != "" {
		return chat.Name
	}
	return chat.ThreadID
}

func chatType(chat *domain.Chat) string {
	if chat.ThreadType == domain.ThreadTypeGroup {
		return "Group"
	}
	return "Direct"
}

func chatPreview(chat *domain.Chat) string {
	if preview := strings.Join(strings.Fields(chat.LastMessage), " "); preview != "" {
		return preview
	}
	return "No messages yet"
}

func relativeInteractionTime(timestamp int64, now time.Time) string {
	if timestamp <= 0 {
		return ""
	}
	age := now.Sub(time.UnixMilli(timestamp))
	switch {
	case age < time.Minute:
		return "now"
	case age < time.Hour:
		return fmt.Sprintf("%dm", int(age.Minutes()))
	case age < 24*time.Hour:
		return fmt.Sprintf("%dh", int(age.Hours()))
	case age < 7*24*time.Hour:
		return fmt.Sprintf("%dd", int(age.Hours()/24))
	case time.UnixMilli(timestamp).Year() == now.Year():
		return time.UnixMilli(timestamp).Format("Jan 2")
	default:
		return time.UnixMilli(timestamp).Format("2006-01-02")
	}
}

func joinColumns(left, right string, width int) string {
	if right == "" {
		return truncate(left, width)
	}
	right = truncate(right, width)
	left = truncate(left, max(0, width-lipgloss.Width(right)-1))
	space := max(1, width-lipgloss.Width(left)-lipgloss.Width(right))
	return truncate(left+strings.Repeat(" ", space)+right, width)
}
