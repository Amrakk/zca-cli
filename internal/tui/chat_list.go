package tui

import (
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/amrakk/zca-cli/internal/domain"
)

const chatListHeaderHeight = 3

type ChatList struct {
	chats     []*domain.Chat
	selected  int
	offset    int
	search    textinput.Model
	searching bool
	loading   bool
	err       string
}

func newChatList() ChatList {
	search := textinput.New()
	search.Prompt = "/ "
	search.Placeholder = "Search chats"
	return ChatList{search: search}
}

func (l *ChatList) applyTheme(theme theme, isDark bool) {
	applyInputTheme(&l.search, theme, isDark)
}

func (l ChatList) filteredChats() []*domain.Chat {
	query := strings.ToLower(strings.TrimSpace(l.search.Value()))
	if query == "" {
		return l.chats
	}
	filtered := make([]*domain.Chat, 0, len(l.chats))
	for _, chat := range l.chats {
		if strings.Contains(strings.ToLower(chatName(chat)+" "+chat.LastMessage), query) {
			filtered = append(filtered, chat)
		}
	}
	return filtered
}

func (l ChatList) Selected() *domain.Chat {
	chats := l.filteredChats()
	if l.selected < 0 || l.selected >= len(chats) {
		return nil
	}
	return chats[l.selected]
}

func (l ChatList) selectedID() string {
	if chat := l.Selected(); chat != nil {
		return chat.ID
	}
	return ""
}

func (l *ChatList) SetChats(chats []*domain.Chat, pageSize int) {
	selectedID := l.selectedID()
	l.chats = chats
	l.normalizeSelection(selectedID, pageSize)
}

func (l *ChatList) normalizeSelection(preferredID string, pageSize int) {
	chats := l.filteredChats()
	if len(chats) == 0 {
		l.selected = 0
		l.offset = 0
		return
	}
	l.selected = 0
	for i, chat := range chats {
		if chat.ID == preferredID {
			l.selected = i
			break
		}
	}
	l.ensureSelectedVisible(pageSize)
}

func (l *ChatList) Select(index, pageSize int) {
	chats := l.filteredChats()
	if len(chats) == 0 {
		l.selected = 0
		l.offset = 0
		return
	}
	l.selected = min(max(0, index), len(chats)-1)
	l.ensureSelectedVisible(pageSize)
}

func (l *ChatList) ensureSelectedVisible(pageSize int) {
	pageSize = max(1, pageSize)
	if l.selected < l.offset {
		l.offset = l.selected
	}
	if l.selected >= l.offset+pageSize {
		l.offset = l.selected - pageSize + 1
	}
	maxOffset := max(0, len(l.filteredChats())-pageSize)
	l.offset = min(max(0, l.offset), maxOffset)
}

func (ChatList) PageSize(height int) int {
	return max(1, height-chatListHeaderHeight)
}

func (l *ChatList) StartSearch() tea.Cmd {
	l.searching = true
	l.search.CursorEnd()
	return l.search.Focus()
}

func (l *ChatList) ApplySearch() {
	l.searching = false
	l.search.Blur()
}

func (l *ChatList) ClearSearch(pageSize int) {
	selectedID := l.selectedID()
	l.searching = false
	l.search.Reset()
	l.search.Blur()
	l.normalizeSelection(selectedID, pageSize)
}

func (l *ChatList) UpdateSearch(msg tea.KeyPressMsg, pageSize int) (tea.Cmd, bool) {
	selectedID := l.selectedID()
	var cmd tea.Cmd
	l.search, cmd = l.search.Update(msg)
	l.normalizeSelection(selectedID, pageSize)
	return cmd, l.selectedID() != selectedID
}

func (l *ChatList) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	l.search, cmd = l.search.Update(msg)
	return cmd
}

func (l ChatList) View(theme theme, width, height int, now time.Time) string {
	lines := []string{theme.title.Render("Chats"), theme.mutedText.Render(truncate(l.searchView(), width)), ""}
	chats := l.filteredChats()
	switch {
	case len(l.chats) == 0:
		return strings.Join(append(lines, "No conversations yet"), "\n")
	case len(chats) == 0:
		return strings.Join(append(lines, "No matching chats"), "\n")
	}

	start := min(l.offset, len(chats)-1)
	end := min(len(chats), start+l.PageSize(height))
	for i := start; i < end; i++ {
		lines = append(lines, (ChatItem{Chat: chats[i], Selected: i == l.selected, Width: width, Now: now}).View(theme))
	}
	return strings.Join(lines, "\n")
}

func (l ChatList) searchView() string {
	if l.searching {
		return l.search.View()
	}
	if query := l.search.Value(); query != "" {
		return "/ " + query
	}
	return "/ Search chats"
}

func (l *ChatList) Resize(searchWidth, height int) {
	l.search.SetWidth(searchWidth)
	l.ensureSelectedVisible(l.PageSize(height))
}

func (l ChatList) Count() int         { return len(l.filteredChats()) }
func (l ChatList) Index() int         { return l.selected }
func (l ChatList) Searching() bool    { return l.searching }
func (l ChatList) HasSearch() bool    { return l.search.Value() != "" }
func (l ChatList) Loading() bool      { return l.loading }
func (l ChatList) Error() string      { return l.err }
func (l *ChatList) SetLoading(v bool) { l.loading = v }

func (l *ChatList) SetError(err error) {
	l.err = ""
	if err != nil {
		l.err = err.Error()
	}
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
