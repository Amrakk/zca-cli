package tui

import (
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/amrakk/zca-cli/internal/domain"
)

const messageHeaderHeight = 2

type Conversation struct {
	messages      []*domain.Message
	viewport      viewport.Model
	loading       bool
	loadingChatID string
	activeChatID  string
	err           string
	newMessages   int
	fullWidth     bool
}

func newConversation() Conversation {
	return Conversation{viewport: viewport.New()}
}

func (c *Conversation) Resize(width, height int, fullWidth bool, theme theme, now time.Time) {
	wasAtBottom := c.viewport.AtBottom()
	offset := c.viewport.YOffset()
	c.viewport.SetWidth(width)
	c.viewport.SetHeight(max(0, height-messageHeaderHeight))
	c.fullWidth = fullWidth
	c.viewport.SetContent(formatMessages(c.messages, theme, width, fullWidth, now))
	if wasAtBottom {
		c.viewport.GotoBottom()
	} else {
		c.viewport.SetYOffset(offset)
	}
}

func (c *Conversation) BeginLoading(chatID string) bool {
	if chatID == "" || (c.loading && c.loadingChatID == chatID) {
		return false
	}
	c.loading = true
	c.loadingChatID = chatID
	return true
}

func (c *Conversation) FinishLoading(chatID string) {
	if chatID == c.loadingChatID {
		c.loading = false
		c.loadingChatID = ""
	}
}

func (c *Conversation) SetMessages(chatID string, messages []*domain.Message, theme theme, now time.Time) {
	reset := chatID != c.activeChatID
	wasAtBottom := c.viewport.AtBottom()
	offset := c.viewport.YOffset()
	if !reset && !wasAtBottom {
		c.newMessages += addedMessages(c.messages, messages)
	}
	c.messages = messages
	c.activeChatID = chatID
	c.viewport.SetContent(formatMessages(messages, theme, c.viewport.Width(), c.fullWidth, now))
	if reset || wasAtBottom {
		c.viewport.GotoBottom()
		c.newMessages = 0
	} else {
		c.viewport.SetYOffset(offset)
	}
}

func (c *Conversation) Reset() {
	c.messages = nil
	c.activeChatID = ""
	c.newMessages = 0
	c.loading = false
	c.loadingChatID = ""
	c.err = ""
	c.viewport.SetContent("")
	c.viewport.GotoTop()
}

func (c *Conversation) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	c.viewport, cmd = c.viewport.Update(msg)
	if c.viewport.AtBottom() {
		c.newMessages = 0
	}
	return cmd
}

func (c *Conversation) GotoTop() {
	c.viewport.GotoTop()
}

func (c *Conversation) GotoBottom() {
	c.viewport.GotoBottom()
	c.newMessages = 0
}

func (c *Conversation) Reflow(theme theme, now time.Time) {
	c.Resize(c.viewport.Width(), c.viewport.Height()+messageHeaderHeight, c.fullWidth, theme, now)
}

func (c Conversation) Error() string { return c.err }

func (c *Conversation) SetError(err error) {
	c.err = ""
	if err != nil {
		c.err = err.Error()
	}
}

func (c Conversation) View(chat *domain.Chat, theme theme, width int) string {
	if chat == nil {
		return "Conversation\n\nSelect a chat to start messaging"
	}
	header := theme.title.Render(truncate(chatName(chat)+" · "+chatType(chat), width))
	marker := ""
	if c.newMessages > 0 {
		marker = theme.mutedText.Render(lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Render(strconv.Itoa(c.newMessages) + " new ↓"))
	}
	return strings.Join([]string{header, marker, c.viewport.View()}, "\n")
}

func formatMessages(messages []*domain.Message, theme theme, width int, fullWidth bool, now time.Time) string {
	if len(messages) == 0 {
		return "No messages yet"
	}
	width = max(1, width)
	parts := make([]string, 0, len(messages)*2)
	previousDate := ""
	for _, message := range messages {
		stamp := time.UnixMilli(message.CreatedAt).In(time.Local)
		date := stamp.Format("2006-01-02")
		if message.CreatedAt <= 0 {
			date = "unknown"
		}
		if date != previousDate {
			separator := lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Render(messageDate(stamp, message.CreatedAt, now))
			parts = append(parts, theme.mutedText.Render(separator))
		}
		parts = append(parts, (MessageBubble{Message: message, Width: width, FullWidth: fullWidth}).View(theme))
		previousDate = date
	}
	return strings.Join(parts, "\n\n")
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
