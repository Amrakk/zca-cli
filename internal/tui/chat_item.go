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
	timestamp := relativeInteractionTime(item.Chat.LastInteraction, item.Now)
	if item.Selected {
		background := theme.selected.GetBackground()
		rightText := truncate(timestamp, item.Width)
		separator := 0
		if rightText != "" {
			separator = 1
		}
		leftWidth := max(0, item.Width-lipgloss.Width(rightText)-separator)
		marker := truncate("› ", leftWidth)
		name := truncate(chatName(item.Chat), max(0, leftWidth-lipgloss.Width(marker)))
		left := lipgloss.NewStyle().Foreground(theme.accent).Background(background).Render(marker) +
			theme.title.Background(background).Render(name)
		right := theme.mutedText.Background(background).Render(rightText)
		gap := max(0, item.Width-lipgloss.Width(left)-lipgloss.Width(right))
		return left + theme.selected.Render(strings.Repeat(" ", gap)) + right
	}
	if timestamp != "" {
		timestamp = theme.mutedText.Render(timestamp)
	}
	return joinColumns("  "+chatName(item.Chat), timestamp, item.Width)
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
