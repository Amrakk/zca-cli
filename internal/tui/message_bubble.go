package tui

import (
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/amrakk/zca-cli/internal/domain"
)

type MessageBubble struct {
	Message   *domain.Message
	Width     int
	FullWidth bool
}

func (bubble MessageBubble) View(theme theme) string {
	width := max(1, bubble.Width)
	message := bubble.Message
	sender := message.SenderName
	if message.IsSelf {
		sender = "You"
	} else if sender == "" {
		sender = message.SenderID
	}
	if sender == "" {
		sender = "Unknown"
	}
	timestamp := "--:--"
	if message.CreatedAt > 0 {
		timestamp = time.UnixMilli(message.CreatedAt).In(time.Local).Format("15:04")
	}
	body := strings.TrimSpace(message.Data)
	if body == "" {
		body = "[Empty message]"
	}
	maxWidth := width
	if !bubble.FullWidth && width >= 30 {
		maxWidth = max(1, width*2/3)
	}
	metadata := truncate(lipgloss.NewStyle().Bold(true).Render(sender)+theme.mutedText.Render(" · "+timestamp), maxWidth)
	wrapped := ansi.Wrap(body, max(1, maxWidth-2), "")
	contentWidth := 1
	for line := range strings.SplitSeq(wrapped, "\n") {
		contentWidth = max(contentWidth, lipgloss.Width(line))
	}
	bubbleWidth := min(maxWidth, max(contentWidth+2, lipgloss.Width(metadata)))
	surface := theme.incomingSurface
	if message.IsSelf {
		surface = theme.outgoingSurface
	}
	body = surface.Padding(0, 1).Width(bubbleWidth).Render(wrapped)

	align := lipgloss.Left
	if message.IsSelf {
		align = lipgloss.Right
	}
	row := lipgloss.NewStyle().Width(width).Align(align)
	return row.Render(metadata) + "\n" + row.Render(body)
}
