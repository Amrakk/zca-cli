package tui

import (
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/amrakk/zca-cli/internal/domain"
)

const messageHeaderHeight = 2

func (m *Model) resizeMessageViewport() {
	wasAtBottom := m.viewport.AtBottom()
	offset := m.viewport.YOffset()
	m.viewport.SetWidth(paneContentWidth(m.theme, m.mainWidth()))
	m.viewport.SetHeight(max(0, m.messagePaneHeight()-2-messageHeaderHeight))
	m.viewport.SetContent(formatMessages(m.messages, m.viewport.Width(), time.Now()))
	if wasAtBottom {
		m.viewport.GotoBottom()
	} else {
		m.viewport.SetYOffset(offset)
	}
}

func (m *Model) setMessages(chatID string, messages []*domain.Message) {
	reset := chatID != m.messageChatID
	wasAtBottom := m.viewport.AtBottom()
	offset := m.viewport.YOffset()
	if !reset && !wasAtBottom {
		m.newMessages += addedMessages(m.messages, messages)
	}
	m.messages = messages
	m.messageChatID = chatID
	m.viewport.SetContent(formatMessages(messages, m.viewport.Width(), time.Now()))
	if reset || wasAtBottom {
		m.viewport.GotoBottom()
		m.newMessages = 0
	} else {
		m.viewport.SetYOffset(offset)
	}
}

func (m *Model) resetMessages() {
	m.messages = nil
	m.messageChatID = ""
	m.newMessages = 0
	m.messagesLoading = false
	m.loadingChatID = ""
	m.messageErr = ""
	m.viewport.SetContent("")
	m.viewport.GotoTop()
}

func addedMessages(old, current []*domain.Message) int {
	known := make(map[string]struct{}, len(old))
	for _, message := range old {
		if message.ID != "" {
			known[message.ID] = struct{}{}
		}
	}
	added := 0
	for _, message := range current {
		if message.ID != "" {
			if _, ok := known[message.ID]; !ok {
				added++
			}
		}
	}
	if len(known) == 0 {
		return max(0, len(current)-len(old))
	}
	return added
}

func formatMessages(messages []*domain.Message, width int, now time.Time) string {
	if len(messages) == 0 {
		return "No messages yet"
	}
	width = max(1, width)
	lines := make([]string, 0, len(messages)*3)
	previousDate, previousSender := "", ""
	for _, message := range messages {
		stamp := time.UnixMilli(message.CreatedAt).In(time.Local)
		date := stamp.Format("2006-01-02")
		if message.CreatedAt <= 0 {
			date = "unknown"
		}
		if date != previousDate {
			if len(lines) > 0 {
				lines = append(lines, "")
			}
			lines = append(lines, truncate("── "+messageDate(stamp, message.CreatedAt, now)+" ──", width))
			previousSender = ""
		}

		sender := message.SenderName
		marker := "< "
		if message.IsSelf {
			sender, marker = "You", "> "
		} else if sender == "" {
			sender = message.SenderID
		}
		if sender == "" {
			sender = "Unknown"
		}
		senderKey := message.SenderID
		if message.IsSelf {
			senderKey = "self"
		} else if senderKey == "" {
			senderKey = sender
		}
		timestamp := "--:--"
		if message.CreatedAt > 0 {
			timestamp = stamp.Format("15:04")
		}
		if senderKey != previousSender {
			lines = append(lines, truncate(sender+" · "+timestamp, width))
		} else {
			lines = append(lines, "  "+timestamp)
		}

		body := strings.TrimSpace(message.Data)
		if body == "" {
			body = "[Empty message]"
		}
		wrapped := strings.Split(ansi.Wrap(body, max(1, width-len(marker)), ""), "\n")
		for _, line := range wrapped {
			lines = append(lines, marker+line)
		}
		previousDate, previousSender = date, senderKey
	}
	return strings.Join(lines, "\n")
}

func messageDate(stamp time.Time, timestamp int64, now time.Time) string {
	if timestamp <= 0 {
		return "Unknown date"
	}
	now = now.In(time.Local)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	day := time.Date(stamp.Year(), stamp.Month(), stamp.Day(), 0, 0, 0, 0, time.Local)
	switch {
	case day.Equal(today):
		return "Today"
	case day.Equal(today.AddDate(0, 0, -1)):
		return "Yesterday"
	default:
		return stamp.Format("Mon, Jan 2, 2006")
	}
}
