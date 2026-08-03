package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestLayout(t *testing.T) {
	model, _ := New().Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	view := model.View()

	if width := lipgloss.Width(view); width != 120 {
		t.Fatalf("width = %d, want 120", width)
	}
	if height := lipgloss.Height(view); height != 30 {
		t.Fatalf("height = %d, want 30", height)
	}
	for _, label := range []string{"Chats", "Conversation", "Message"} {
		if !strings.Contains(view, label) {
			t.Errorf("layout does not contain %q", label)
		}
	}
}
