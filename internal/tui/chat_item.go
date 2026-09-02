package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/amrakk/zca-cli/internal/domain"
)

type ChatItem struct {
	Chat     *domain.Chat
	Selected bool
	Width    int
	Now      time.Time
}

func (item ChatItem) View(theme theme) string {
	marker := "  "
	if item.Selected {
		marker = "› "
	}
	timestamp := relativeInteractionTime(item.Chat.LastInteraction, item.Now)
	if timestamp != "" {
		timestamp = theme.mutedText.Render(timestamp)
	}
	line := joinColumns(marker+chatName(item.Chat), timestamp, item.Width)
	if item.Selected {
		return theme.selected.Width(item.Width).Render(line)
	}
	return line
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
