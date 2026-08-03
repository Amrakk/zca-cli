package tui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/amrakk/zca-cli/internal/domain"
)

func TestLayout(t *testing.T) {
	model, _ := New(context.Background(), nil).Update(tea.WindowSizeMsg{Width: 120, Height: 30})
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

func TestSendText(t *testing.T) {
	chat := &domain.Chat{ID: "chat-1", ThreadID: "thread-1", Name: "Friend"}
	backend := &fakeBackend{}
	model := New(context.Background(), backend)

	updated, _ := model.Update(chatsLoadedMsg{chats: []*domain.Chat{chat}})
	model = updated.(Model)
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("hello")})
	model = updated.(Model)
	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(Model)
	if cmd == nil {
		t.Fatal("enter did not send")
	}
	updated, _ = model.Update(cmd())
	model = updated.(Model)

	if backend.chat != chat || backend.text != "hello" {
		t.Fatalf("sent chat=%+v text=%q", backend.chat, backend.text)
	}
	if model.input != "" || model.sending {
		t.Fatalf("composer was not reset: input=%q sending=%v", model.input, model.sending)
	}
}

type fakeBackend struct {
	chat *domain.Chat
	text string
}

func (*fakeBackend) ListChats(context.Context) ([]*domain.Chat, error) {
	return nil, nil
}

func (*fakeBackend) ListMessages(context.Context, *domain.Chat) ([]*domain.Message, error) {
	return nil, nil
}

func (b *fakeBackend) SendText(_ context.Context, chat *domain.Chat, text string) error {
	b.chat = chat
	b.text = text
	return nil
}
