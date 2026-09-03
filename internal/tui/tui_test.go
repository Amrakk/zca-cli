package tui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/amrakk/zca-cli/internal/domain"
)

func TestLoginRendersQRPathAndCompletes(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 8, 8))
	for y := range 8 {
		for x := range 8 {
			if (x+y)%2 == 0 {
				img.SetGray(x, y, color.Gray{})
			} else {
				img.SetGray(x, y, color.Gray{Y: 255})
			}
		}
	}
	var pngData bytes.Buffer
	if err := png.Encode(&pngData, img); err != nil {
		t.Fatal(err)
	}

	result := make(chan error, 1)
	model := NewLogin(context.Background(), "/tmp/login-qr.png", result, nil)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	model = updated.(LoginModel)
	if generating := model.View().Content; !strings.Contains(generating, "Generating a secure QR") || !strings.Contains(generating, "/tmp/login-qr.png") {
		t.Fatalf("generating login lost status or fallback path:\n%s", generating)
	}
	updated, _ = model.Update(qrReadyMsg(pngData.Bytes()))
	model = updated.(LoginModel)
	loginView := model.View()
	if !loginView.AltScreen {
		t.Fatal("login view must declare alternate-screen mode")
	}
	view := loginView.Content
	if !strings.Contains(view, "Open Zalo and scan this code") || !strings.Contains(view, "/tmp/login-qr.png") || lipgloss.Width(view) != 80 || lipgloss.Height(view) != 24 {
		t.Fatalf("unexpected login view (%dx%d):\n%s", lipgloss.Width(view), lipgloss.Height(view), view)
	}
	plain := ansi.Strip(view)
	identityIndex := strings.Index(plain, "zca · Sign in with Zalo")
	qrIndex := strings.Index(plain, "▀")
	instructionsIndex := strings.Index(plain, "Open Zalo and scan")
	if strings.ContainsAny(plain, "╭╮╰╯│─") || identityIndex >= qrIndex || qrIndex >= instructionsIndex {
		t.Fatalf("narrow login is bordered or not stacked:\n%s", view)
	}

	updated, _ = model.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	model = updated.(LoginModel)
	wide := ansi.Strip(model.View().Content)
	leftX := firstDisplayColumn(wide, "zca")
	qrX := firstDisplayColumn(wide, "▀")
	rightX := firstDisplayColumn(wide, "1. Open Zalo")
	if strings.ContainsAny(wide, "╭╮╰╯│─") || leftX < 0 || qrX <= leftX || rightX <= qrX || lipgloss.Width(wide) != 120 || lipgloss.Height(wide) != 30 {
		t.Fatalf("wide login does not use three borderless regions (x=%d,%d,%d):\n%s", leftX, qrX, rightX, wide)
	}

	updated, _ = model.Update(tea.WindowSizeMsg{Width: 40, Height: 10})
	short := ansi.Strip(updated.(LoginModel).View().Content)
	if strings.ContainsAny(short, "█▀▄") || !strings.Contains(short, "/tmp/login-qr.png") || lipgloss.Width(short) != 40 || lipgloss.Height(short) != 10 {
		t.Fatalf("short login did not fall back to the QR path:\n%s", short)
	}

	updated, cmd := model.Update(loginResultMsg{})
	model = updated.(LoginModel)
	if !model.Authenticated() || cmd == nil {
		t.Fatal("successful login did not close the login screen")
	}

	model.authenticated = false
	model.err = errors.New("expired")
	model.authenticate = func(context.Context) error { return nil }
	updated, cmd = model.Update(keyPress("r"))
	model = updated.(LoginModel)
	if model.err != nil || cmd == nil {
		t.Fatal("retry did not clear the login error and restart authentication")
	}
}

func TestQRRendererPreservesDetectedModules(t *testing.T) {
	const (
		modules = 21
		pitch   = 4
		margin  = 8
	)
	img := image.NewRGBA(image.Rect(0, 0, modules*pitch+margin*2, modules*pitch+margin*2))
	drawModule := func(column, row int) {
		for y := margin + row*pitch; y < margin+(row+1)*pitch; y++ {
			for x := margin + column*pitch; x < margin+(column+1)*pitch; x++ {
				img.Set(x, y, color.Black)
			}
		}
	}
	for _, origin := range [][2]int{{0, 0}, {modules - 7, 0}, {0, modules - 7}} {
		for row := 0; row < 7; row++ {
			for column := 0; column < 7; column++ {
				if row == 0 || row == 6 || column == 0 || column == 6 || (row >= 2 && row <= 4 && column >= 2 && column <= 4) {
					drawModule(origin[0]+column, origin[1]+row)
				}
			}
		}
	}
	var data bytes.Buffer
	if err := png.Encode(&data, img); err != nil {
		t.Fatal(err)
	}

	qr := renderQRCodeWithin(data.Bytes(), modules+qrQuietZone*2, (modules+qrQuietZone*2+1)/2)
	if width, height := lipgloss.Width(qr), lipgloss.Height(qr); width != 29 || height != 15 {
		t.Fatalf("module-preserving QR = %dx%d, want 29x15", width, height)
	}
	if tooSmall := renderQRCodeWithin(data.Bytes(), 28, 15); tooSmall != "" {
		t.Fatal("renderer squeezed QR modules into an unsafe width")
	}
}

func TestCentralHelpAndConfiguredQuitKey(t *testing.T) {
	model := New(context.Background(), nil, Options{Keys: map[string][]string{"quit": {"q"}}})
	model.chatList.chats = []*domain.Chat{{ID: "alice", Name: "Alice"}}
	model.composer.input.SetValue("preserved draft")
	model.focused = focusMessages
	model.conversation.viewport.SetContent(strings.Repeat("message\n", 20))
	model.conversation.viewport.SetYOffset(2)
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	model = updated.(Model)
	beforeOffset := model.conversation.viewport.YOffset()
	updated, _ = model.Update(keyPress("?"))
	model = updated.(Model)
	for _, text := range []string{"Keyboard shortcuts", "Chats", "Alice", "Messages", "Global", "q"} {
		if !strings.Contains(model.View().Content, text) {
			t.Fatalf("help does not contain %q:\n%s", text, model.View().Content)
		}
	}
	if !model.help.Visible() || model.focused != focusMessages || model.composer.input.Value() != "preserved draft" || model.conversation.viewport.YOffset() != beforeOffset {
		t.Fatal("opening help changed underlying workspace state")
	}
	helpContent := ansi.Strip(model.help.content(model.keys, model.focused, model.theme))
	if strings.Contains(helpContent, "Listener:") || strings.Index(helpContent, "Global") < strings.Index(helpContent, "enter") {
		t.Fatalf("help is not keybindings-only in one column: %q", helpContent)
	}
	if card := model.help.Layer(model.theme, model.width, model.workspaceHeight()).GetContent(); strings.Contains(card, "\x1b[48;") {
		t.Fatal("help card contains a colored background")
	}
	for _, size := range []struct{ width, height int }{{40, 10}, {60, 20}, {100, 30}} {
		resized, _ := model.Update(tea.WindowSizeMsg{Width: size.width, Height: size.height})
		view := resized.(Model).View().Content
		if lipgloss.Width(view) != size.width || lipgloss.Height(view) != size.height {
			t.Fatalf("help size at %dx%d = %dx%d", size.width, size.height, lipgloss.Width(view), lipgloss.Height(view))
		}
	}
	resized, _ := model.Update(tea.WindowSizeMsg{Width: 40, Height: 10})
	model = resized.(Model)
	workspaceOffset := model.conversation.viewport.YOffset()
	if strings.Contains(model.View().Content, "Resize to at least") || model.help.viewport.TotalLineCount() <= model.help.viewport.Height() {
		t.Fatalf("small help is not using an overflow viewport:\n%s", model.View().Content)
	}
	updated, _ = model.Update(keyPress("down"))
	model = updated.(Model)
	if model.help.viewport.YOffset() == 0 || model.conversation.viewport.YOffset() != workspaceOffset {
		t.Fatal("help scrolling changed the workspace or did not scroll the overlay")
	}
	updated, _ = model.Update(keyPress("esc"))
	model = updated.(Model)
	if model.help.Visible() || model.focused != focusMessages || model.composer.input.Value() != "preserved draft" {
		t.Fatal("escape did not close help")
	}
	if _, cmd := model.Update(keyPress("ctrl+c")); cmd == nil {
		t.Fatal("ctrl+c must remain an unconditional quit key")
	}
	if _, cmd := model.Update(keyPress("q")); cmd == nil {
		t.Fatal("configured quit key did not quit")
	}
}

func TestUnicodeAndUnbrokenMessagesRespectWidth(t *testing.T) {
	formatted := formatMessages([]*domain.Message{{
		ID: "unicode", SenderName: "Nguyễn 界", Data: "Xin chào 🙂 " + strings.Repeat("x", 80), CreatedAt: time.Now().UnixMilli(),
	}}, newTheme(true), 20, false, time.Now())
	for _, line := range strings.Split(formatted, "\n") {
		if lipgloss.Width(line) > 20 {
			t.Fatalf("message line exceeds width: %q", line)
		}
	}
}

func TestLayout(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 30}, {80, 24}, {60, 20}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			model, _ := New(context.Background(), nil).Update(tea.WindowSizeMsg{
				Width: size.width, Height: size.height,
			})
			view := model.View().Content

			if width := lipgloss.Width(view); width != size.width {
				t.Fatalf("width = %d, want %d", width, size.width)
			}
			if height := lipgloss.Height(view); height != size.height {
				t.Fatalf("height = %d, want %d", height, size.height)
			}
			labels := []string{"Chats"}
			if size.width >= wideLayoutWidth {
				labels = append(labels, "Conversation", "Message")
			}
			for _, label := range labels {
				if !strings.Contains(view, label) {
					t.Errorf("layout does not contain %q", label)
				}
			}
		})
	}
}

func TestThemeRespondsToTerminalBackground(t *testing.T) {
	model := New(context.Background(), nil)
	darkAccent := fmt.Sprint(model.theme.accent)
	updated, _ := model.Update(tea.BackgroundColorMsg{Color: color.White})
	model = updated.(Model)

	if lightAccent := fmt.Sprint(model.theme.accent); lightAccent == darkAccent {
		t.Fatalf("background response did not change theme: %s", lightAccent)
	}
	if got := color.RGBAModel.Convert(model.theme.incomingSurface.GetBackground()); got != (color.RGBA{R: 0xEE, G: 0xF0, B: 0xF4, A: 0xFF}) {
		t.Fatalf("light incoming surface = %v, want #EEF0F4", got)
	}
	if !model.View().AltScreen {
		t.Fatal("TUI view must declare alternate-screen mode")
	}
}

func TestCompositorPreservesUncoveredWorkspace(t *testing.T) {
	workspace := lipgloss.NewLayer("abcde\nfghij\nklmno")
	modal := lipgloss.NewLayer("X").X(2).Y(1).Z(1)
	lines := strings.Split(lipgloss.NewCompositor(workspace, modal).Render(), "\n")

	if len(lines) != 3 || lines[0] != "abcde" || lines[1] != "fgXij" || lines[2] != "klmno" {
		t.Fatalf("unexpected composition: %q", lines)
	}
}

func TestResponsivePaneNavigationAndMinimumSize(t *testing.T) {
	chat := &domain.Chat{ID: "alice", Name: "Alice"}
	model := New(context.Background(), nil)
	model.chatList.chats = []*domain.Chat{chat}
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	model = updated.(Model)
	if view := model.View().Content; !strings.Contains(view, "Chats") || strings.Contains(view, "Message to Alice") {
		t.Fatalf("narrow chats pane is not isolated:\n%s", view)
	}
	updated, _ = model.Update(keyPress("enter"))
	model = updated.(Model)
	if view := model.View().Content; !strings.Contains(view, "Alice · Direct") || !strings.Contains(view, "Message to Alice") || strings.Contains(view, "Chats") {
		t.Fatalf("narrow conversation view is incomplete:\n%s", view)
	}
	updated, _ = model.Update(keyPress("enter"))
	model = updated.(Model)
	if view := model.View().Content; !strings.Contains(view, "Alice · Direct") || !strings.Contains(view, "Message to Alice") || strings.Contains(view, "Chats") {
		t.Fatalf("narrow composer view is incomplete:\n%s", view)
	} else if lipgloss.Width(view) != 60 || lipgloss.Height(view) != 20 {
		t.Fatalf("unexpected narrow workspace size: %dx%d", lipgloss.Width(view), lipgloss.Height(view))
	}

	for _, tc := range []struct {
		width, want int
	}{{80, sidebarMinWidth}, {200, sidebarMaxWidth}} {
		resized, _ := New(context.Background(), nil).Update(tea.WindowSizeMsg{Width: tc.width, Height: 20})
		if got := resized.(Model).sidebarWidth(); got != tc.want {
			t.Fatalf("sidebar width at %d = %d, want %d", tc.width, got, tc.want)
		}
	}

	resized, _ := New(context.Background(), nil).Update(tea.WindowSizeMsg{Width: 30, Height: 8})
	view := resized.(Model).View().Content
	if !strings.Contains(view, "Terminal too small") || lipgloss.Width(view) != 30 || lipgloss.Height(view) != 8 {
		t.Fatalf("unexpected minimum-size view (%dx%d):\n%s", lipgloss.Width(view), lipgloss.Height(view), view)
	}
}

func TestChatSelectionSurvivesRefresh(t *testing.T) {
	alice := &domain.Chat{ID: "alice", ThreadID: "alice"}
	team := &domain.Chat{ID: "team", ThreadID: "team"}
	model := New(context.Background(), &fakeBackend{})
	model.chatList.chats = []*domain.Chat{alice, team}

	updated, _ := model.Update(keyPress("down"))
	model = updated.(Model)
	if model.chatList.Selected() != team {
		t.Fatal("down did not select the next chat")
	}

	updated, _ = model.Update(chatsLoadedMsg{chats: []*domain.Chat{team, alice}})
	model = updated.(Model)
	if model.chatList.Selected() != team {
		t.Fatal("refresh did not preserve the selected chat by ID")
	}
}

func TestStaleMessagesDoNotReplaceSelectedChat(t *testing.T) {
	alice := &domain.Chat{ID: "alice"}
	current := &domain.Message{ID: "current"}
	stale := &domain.Message{ID: "stale"}
	model := New(context.Background(), &fakeBackend{})
	model.chatList.chats = []*domain.Chat{alice}
	model.conversation.messages = []*domain.Message{current}

	updated, _ := model.Update(messagesLoadedMsg{chatID: "team", messages: []*domain.Message{stale}})
	model = updated.(Model)
	if len(model.conversation.messages) != 1 || model.conversation.messages[0] != current {
		t.Fatal("stale response replaced the selected chat messages")
	}

	updated, _ = model.Update(messagesLoadedMsg{chatID: "alice", messages: []*domain.Message{stale}})
	model = updated.(Model)
	if len(model.conversation.messages) != 1 || model.conversation.messages[0] != stale {
		t.Fatal("selected chat response was not applied")
	}
}

func TestSendFailurePreservesDraft(t *testing.T) {
	chat := &domain.Chat{ID: "chat-1", ThreadID: "thread-1"}
	backend := &fakeBackend{sendErr: errors.New("offline")}
	model := New(context.Background(), backend)
	model.chatList.chats = []*domain.Chat{chat}
	model.composer.input.SetValue("keep this draft")
	_ = model.setFocus(focusComposer)

	updated, cmd := model.Update(keyPress("enter"))
	model = updated.(Model)
	if cmd == nil || !model.composer.sending {
		t.Fatal("enter did not start sending")
	}
	if _, duplicate := model.Update(keyPress("enter")); duplicate != nil {
		t.Fatal("second enter started a duplicate send")
	}
	updated, _ = model.Update(sendResult(t, cmd))
	model = updated.(Model)

	if model.composer.input.Value() != "keep this draft" || model.composer.sending || model.composer.err == "" {
		t.Fatalf("draft=%q sending=%v err=%q", model.composer.input.Value(), model.composer.sending, model.composer.err)
	}
	if backend.sendCalls != 1 {
		t.Fatalf("send calls = %d, want 1", backend.sendCalls)
	}
}

func TestRefreshFailureKeepsCachedContentAndReportsStatus(t *testing.T) {
	chat := &domain.Chat{ID: "chat", Name: "Alice"}
	message := &domain.Message{ID: "message", Data: "cached"}
	model := New(context.Background(), &fakeBackend{})
	model.chatList.chats = []*domain.Chat{chat}
	model.conversation.messages = []*domain.Message{message}
	model.conversation.activeChatID = chat.ID
	model.conversation.loading = true
	model.conversation.loadingChatID = chat.ID

	updated, _ := model.Update(messagesLoadedMsg{chatID: chat.ID, err: errors.New("database busy")})
	model = updated.(Model)
	if len(model.conversation.messages) != 1 || model.conversation.messages[0] != message || model.conversation.err == "" {
		t.Fatal("message refresh failure replaced cached content or lost its error")
	}
	model.focused = focusMessages
	updated, retry := model.Update(keyPress("r"))
	model = updated.(Model)
	if retry == nil || !model.conversation.loading || !strings.Contains(renderFooter(model, 100), "r retry") {
		t.Fatal("safe message retry was not offered")
	}

	updated, _ = model.Update(statusLoadedMsg{status: domain.AppStatus{
		Listener: domain.ListenerConnected,
		Contacts: domain.ContactSyncDone,
	}})
	model = updated.(Model)
	updated, _ = model.Update(messagesLoadedMsg{chatID: chat.ID, messages: []*domain.Message{message}})
	model = updated.(Model)
	status := renderFooter(model, 100)
	if !strings.Contains(status, "Connected") || strings.Contains(status, "Contacts") || model.conversation.err != "" {
		t.Fatalf("unexpected recovered status: %s", status)
	}
}

func TestSendText(t *testing.T) {
	chat := &domain.Chat{ID: "chat-1", ThreadID: "thread-1", Name: "Friend"}
	backend := &fakeBackend{}
	model := New(context.Background(), backend)

	updated, _ := model.Update(chatsLoadedMsg{chats: []*domain.Chat{chat}})
	model = updated.(Model)
	updated, _ = model.Update(keyPress("enter"))
	model = updated.(Model)
	updated, _ = model.Update(keyPress("enter"))
	model = updated.(Model)
	updated, _ = model.Update(keyPress("hello"))
	model = updated.(Model)
	updated, cmd := model.Update(keyPress("enter"))
	model = updated.(Model)
	if cmd == nil {
		t.Fatal("enter did not send")
	}
	updated, _ = model.Update(sendResult(t, cmd))
	model = updated.(Model)

	if backend.chat != chat || backend.text != "hello" {
		t.Fatalf("sent chat=%+v text=%q", backend.chat, backend.text)
	}
	if model.composer.input.Value() != "" || model.composer.sending {
		t.Fatalf("composer was not reset: input=%q sending=%v", model.composer.input.Value(), model.composer.sending)
	}
}

func TestFocusAndContextualEscape(t *testing.T) {
	model := New(context.Background(), &fakeBackend{})
	model.chatList.chats = []*domain.Chat{{ID: "chat-1"}}

	updated, _ := model.Update(keyPress("tab"))
	model = updated.(Model)
	if model.focused != focusMessages {
		t.Fatalf("focus = %d, want messages", model.focused)
	}
	updated, _ = model.Update(keyPress("tab"))
	model = updated.(Model)
	model.composer.input.SetValue("draft")
	if model.focused != focusComposer || !model.composer.input.Focused() {
		t.Fatal("composer did not receive focus")
	}

	updated, cmd := model.Update(keyPress("esc"))
	model = updated.(Model)
	if cmd != nil || model.focused != focusMessages || model.composer.input.Focused() || model.composer.input.Value() != "draft" {
		t.Fatal("escape did not leave the composer and preserve its draft")
	}
	updated, cmd = model.Update(keyPress("esc"))
	model = updated.(Model)
	if cmd != nil || model.focused != focusChats {
		t.Fatal("escape did not return to chats")
	}
	_, cmd = model.Update(keyPress("esc"))
	if cmd != nil {
		t.Fatal("escape quit from the chats pane")
	}
	updated, _ = model.Update(keyPress("shift+tab"))
	model = updated.(Model)
	if model.focused != focusComposer || !model.composer.input.Focused() {
		t.Fatal("shift+tab did not move focus backward")
	}
	_, cmd = model.Update(keyPress("ctrl+c"))
	if cmd == nil {
		t.Fatal("ctrl+c did not quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("ctrl+c returned %T, want tea.QuitMsg", cmd())
	}
}

func TestComposerEditsAtCursor(t *testing.T) {
	model := New(context.Background(), &fakeBackend{})
	_ = model.setFocus(focusComposer)

	updated, _ := model.Update(keyPress("helo"))
	model = updated.(Model)
	updated, _ = model.Update(keyPress("left"))
	model = updated.(Model)
	updated, _ = model.Update(keyPress("l"))
	model = updated.(Model)
	if model.composer.input.Value() != "hello" {
		t.Fatalf("input = %q, want hello", model.composer.input.Value())
	}
}

func TestComposerShowsOnlyAnActiveSendSpinner(t *testing.T) {
	theme := newTheme(true)
	composer := newComposer()
	composer.applyTheme(theme, true)
	chat := &domain.Chat{Name: "Alice"}
	idleFrame := composer.spinner.View()
	if idle := composer.View(chat, theme, 40); strings.Contains(idle, idleFrame) {
		t.Fatalf("idle composer contains spinner: %q", idle)
	}

	composer.input.SetValue("keep this draft")
	_, tick, started := composer.BeginSend()
	active := composer.View(chat, theme, 40)
	if !started || tick == nil || !strings.Contains(active, idleFrame) || strings.Contains(active, "Sending") {
		t.Fatalf("unexpected active composer: started=%v view=%q", started, active)
	}
	if cmd := composer.Update(tick()); cmd == nil || composer.spinner.View() == idleFrame {
		t.Fatal("spinner tick did not advance or schedule the next frame")
	}

	composer.FinishSend(errors.New("offline"))
	if stopped := composer.View(chat, theme, 40); strings.Contains(stopped, composer.spinner.View()) || composer.input.Value() != "keep this draft" {
		t.Fatalf("failed send did not stop spinner and preserve draft: %q", stopped)
	}
	if cmd := composer.Update(composer.spinner.Tick()); cmd != nil {
		t.Fatal("stopped composer scheduled another spinner frame")
	}

	model := New(context.Background(), nil)
	model.composer.sending = true
	if status := renderFooter(model, 80); strings.Contains(status, "Sending") {
		t.Fatalf("footer contains sending text: %q", status)
	}
}

func TestFooterIdentityConnectionStateAndNarrowErrors(t *testing.T) {
	model := New(context.Background(), nil, Options{Version: "v-test"})
	model.status = domain.AppStatus{Listener: domain.ListenerConnected, Contacts: domain.ContactSyncDone}
	footer := ansi.Strip(renderFooter(model, 48))
	if lipgloss.Width(footer) != 48 || !strings.Contains(footer, "● Connected") ||
		strings.Contains(footer, "Live") || strings.Contains(footer, "Contacts") ||
		!strings.HasSuffix(strings.TrimSpace(footer), "zca v-test") {
		t.Fatalf("unexpected footer: %q", footer)
	}
	model.chatList.loading = true
	if refreshing := ansi.Strip(renderFooter(model, 48)); refreshing != footer {
		t.Fatalf("chat refresh changed footer:\nidle=%q\nrefreshing=%q", footer, refreshing)
	}
	model.chatList.loading = false
	model.conversation.loading = true
	if refreshing := ansi.Strip(renderFooter(model, 48)); refreshing != footer {
		t.Fatalf("message refresh changed footer:\nidle=%q\nrefreshing=%q", footer, refreshing)
	}
	model.conversation.loading = false

	model.status.ContactError = "connection timed out while loading contacts"
	narrow := ansi.Strip(renderFooter(model, 42))
	if !strings.Contains(narrow, "r retry") || !strings.HasSuffix(strings.TrimSpace(narrow), "zca v-test") {
		t.Fatalf("narrow footer lost retry or identity: %q", narrow)
	}

	updated, _ := model.Update(tea.ColorProfileMsg{Profile: colorprofile.ASCII})
	model = updated.(Model)
	model.status.ContactError = ""
	monochrome := ansi.Strip(renderFooter(model, 48))
	if !strings.Contains(monochrome, "+ Connected") || strings.Contains(monochrome, "●") {
		t.Fatalf("monochrome footer lacks fallback glyph: %q", monochrome)
	}
	model.status.Contacts = domain.ContactSyncFailed
	if failed := ansi.Strip(renderFooter(model, 48)); strings.Contains(failed, "Contacts unavailable") {
		t.Fatalf("contact failure without an error leaked a persistent label: %q", failed)
	}
	if padded := ansi.Strip(model.footer.tag(model.theme, 120, 5, 0)); padded != " zca v-test " {
		t.Fatalf("wide footer tag = %q", padded)
	}
	if compact := ansi.Strip(model.footer.tag(model.theme, 20, 100, 0)); compact != "zca v-test" {
		t.Fatalf("narrow footer tag = %q", compact)
	}
	if hidden := model.footer.tag(model.theme, 12, 100, lipgloss.Width("r retry")); hidden != "" {
		t.Fatalf("footer tag should yield to a narrow retry action: %q", hidden)
	}
}

func TestManualContactRefreshStartsOnceAndReloadsChats(t *testing.T) {
	backend := &fakeBackend{contactSyncStarts: true}
	model := New(context.Background(), backend, Options{Version: "v-test"})
	model.chatList.loading = false
	model.focused = focusMessages
	idleFooter := ansi.Strip(renderFooter(model, 60))

	updated, start := model.Update(keyPress("r"))
	model = updated.(Model)
	if start == nil {
		t.Fatal("r did not request contact refresh")
	}
	if !model.manualSync {
		t.Fatal("manual sync request was not tracked before the backend result")
	}
	if _, duplicate := model.Update(keyPress("r")); duplicate != nil {
		t.Fatal("rapid r press requested a duplicate contact refresh")
	}
	updated, tick := model.Update(start())
	model = updated.(Model)
	if tick != nil || !model.manualSync || backend.contactSyncCalls != 1 {
		t.Fatalf("manual sync started=%v calls=%d tick=%v", model.manualSync, backend.contactSyncCalls, tick != nil)
	}
	if _, duplicate := model.Update(keyPress("r")); duplicate != nil {
		t.Fatal("r started a duplicate contact refresh")
	}
	if footer := ansi.Strip(renderFooter(model, 60)); footer != idleFooter || strings.Contains(footer, "Contacts") || strings.ContainsAny(footer, "⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏") {
		t.Fatalf("manual sync is not silent: %q", footer)
	}

	updated, reload := model.Update(statusLoadedMsg{status: domain.AppStatus{
		Listener: domain.ListenerConnected,
		Contacts: domain.ContactSyncDone,
	}})
	model = updated.(Model)
	if reload == nil || model.manualSync || !model.chatList.loading {
		t.Fatalf("completed manual sync did not reload chats: manual=%v loading=%v", model.manualSync, model.chatList.loading)
	}
	model.chatList.loading = false
	_, refreshCmd := model.Update(refreshMsg{})
	batch, ok := refreshCmd().(tea.BatchMsg)
	if !ok || len(batch) != 3 {
		t.Fatalf("refresh scheduled %T with %d commands, want status, timer, and chats only", batch, len(batch))
	}
	if backend.contactSyncCalls != 1 {
		t.Fatalf("timer started contact sync: calls=%d", backend.contactSyncCalls)
	}

	model.chatList.loading = false
	_ = model.setFocus(focusComposer)
	updated, _ = model.Update(keyPress("r"))
	model = updated.(Model)
	if model.composer.input.Value() != "r" || backend.contactSyncCalls != 1 {
		t.Fatalf("composer r=%q contact calls=%d", model.composer.input.Value(), backend.contactSyncCalls)
	}
}

func TestChatSearchFiltersNameAndPreview(t *testing.T) {
	alice := &domain.Chat{ID: "alice", Name: "Alice", LastMessage: "See you"}
	team := &domain.Chat{ID: "team", Name: "Team", LastMessage: "Release passed"}
	model := New(context.Background(), &fakeBackend{})
	model.chatList.chats = []*domain.Chat{alice, team}

	updated, _ := model.Update(keyPress("/"))
	model = updated.(Model)
	if !model.chatList.searching {
		t.Fatal("slash did not start chat search")
	}
	updated, _ = model.Update(keyPress("release"))
	model = updated.(Model)
	if chats := model.chatList.filteredChats(); len(chats) != 1 || chats[0] != team || model.chatList.Selected() != team {
		t.Fatalf("unexpected filtered chats: %+v", chats)
	}

	updated, _ = model.Update(keyPress("esc"))
	model = updated.(Model)
	if model.chatList.searching || model.chatList.search.Value() != "" || len(model.chatList.filteredChats()) != 2 || model.chatList.Selected() != team {
		t.Fatal("escape did not clear search and preserve selection")
	}
}

func TestChatItemIsOneLineWithTimeAtRightEdge(t *testing.T) {
	now := time.Date(2026, time.September, 2, 12, 0, 0, 0, time.Local)
	item := ChatItem{
		Chat:  &domain.Chat{Name: "A very long conversation name", LastInteraction: now.Add(-5 * time.Minute).UnixMilli()},
		Width: 24,
		Now:   now,
	}.View(newTheme(true))

	if strings.Contains(item, "\n") || lipgloss.Width(item) != 24 || !strings.HasSuffix(ansi.Strip(item), "5m") {
		t.Fatalf("chat item is not one right-aligned row: %q", item)
	}
	selected := (ChatItem{Chat: &domain.Chat{Name: "Alice", LastInteraction: now.Add(-5 * time.Minute).UnixMilli()}, Selected: true, Width: 24, Now: now}).View(newTheme(true))
	if !strings.Contains(ansi.Strip(selected), "› Alice") || lipgloss.Width(selected) != 24 {
		t.Fatalf("selected item lacks a visible marker: %q", selected)
	}
	if strings.Contains(selected, "\x1b[m ") {
		t.Fatalf("selected item contains an unstyled gap: %q", selected)
	}
}

func TestChatListScrollsWithSelection(t *testing.T) {
	model := New(context.Background(), &fakeBackend{})
	model.height = 10
	for i := range 6 {
		id := fmt.Sprintf("chat-%d", i)
		model.chatList.chats = append(model.chatList.chats, &domain.Chat{ID: id, ThreadID: id})
	}

	updated, _ := model.Update(keyPress("G"))
	model = updated.(Model)
	if model.chatList.selected != 5 || model.chatList.offset == 0 {
		t.Fatalf("selected=%d offset=%d", model.chatList.selected, model.chatList.offset)
	}
	view := model.chatList.View(model.theme, 24, 8, time.Now())
	if got := model.chatList.PageSize(8); got != 5 {
		t.Fatalf("one-line page size = %d, want 5", got)
	}
	if plain := ansi.Strip(view); strings.Contains(plain, "chat-0") || !strings.Contains(plain, "› chat-5") {
		t.Fatalf("unexpected scrolled chat list:\n%s", view)
	}
}

func TestChatListEmptyStatesAndMetadata(t *testing.T) {
	model := New(context.Background(), nil)
	if view := model.chatList.View(model.theme, 30, 10, time.Now()); !strings.Contains(view, "No conversations yet") {
		t.Fatalf("missing empty state: %q", view)
	}

	now := time.Now()
	model.chatList.chats = []*domain.Chat{{
		ID: "team", Name: "Team", ThreadType: domain.ThreadTypeGroup,
		LastMessage: "Release passed", LastInteraction: now.Add(-5 * time.Minute).UnixMilli(),
	}}
	view := model.chatList.View(model.theme, 30, 10, now)
	for _, text := range []string{"Team", "5m"} {
		if !strings.Contains(view, text) {
			t.Fatalf("chat list does not contain %q:\n%s", text, view)
		}
	}

	for _, hidden := range []string{"Group", "Release passed"} {
		if strings.Contains(view, hidden) {
			t.Fatalf("chat list contains hidden metadata %q:\n%s", hidden, view)
		}
	}

	model.chatList.search.SetValue("missing")
	if view := model.chatList.View(model.theme, 30, 10, now); !strings.Contains(view, "No matching chats") {
		t.Fatalf("missing search empty state: %q", view)
	}
}

func TestMessageViewportFormatsAndDoesNotStealScroll(t *testing.T) {
	chat := &domain.Chat{ID: "chat", Name: "Alice"}
	now := time.Date(2026, time.August, 4, 12, 0, 0, 0, time.Local)
	messages := []*domain.Message{
		{ID: "1", SenderID: "alice", SenderName: "Alice", Data: "A message long enough to wrap across lines", CreatedAt: now.AddDate(0, 0, -1).UnixMilli()},
		{ID: "2", SenderID: "alice", SenderName: "Alice", Data: "Same sender", CreatedAt: now.AddDate(0, 0, -1).Add(time.Minute).UnixMilli()},
		{ID: "3", IsSelf: true, Data: "Reply", CreatedAt: now.UnixMilli()},
	}
	formatted := formatMessages(messages, newTheme(true), 18, false, now)
	plain := ansi.Strip(formatted)
	if strings.Count(plain, "Alice ·") != 2 || !strings.Contains(plain, "Yesterday") ||
		!strings.Contains(plain, "Today") || !strings.Contains(plain, "You ·") {
		t.Fatalf("unexpected message formatting:\n%s", formatted)
	}
	for _, line := range strings.Split(formatted, "\n") {
		if lipgloss.Width(line) > 18 {
			t.Fatalf("line exceeds viewport width: %q", line)
		}
	}

	model := New(context.Background(), &fakeBackend{})
	model.chatList.chats = []*domain.Chat{chat}
	updated, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	model = updated.(Model)
	for i := 4; i < 30; i++ {
		messages = append(messages, &domain.Message{ID: fmt.Sprint(i), SenderID: "alice", Data: fmt.Sprintf("message %d", i), CreatedAt: now.Add(time.Duration(i) * time.Minute).UnixMilli()})
	}
	updated, _ = model.Update(messagesLoadedMsg{chatID: chat.ID, messages: messages})
	model = updated.(Model)
	if !model.conversation.viewport.AtBottom() {
		t.Fatal("initial message load did not start at the latest message")
	}
	model.conversation.viewport.GotoTop()
	messages = append(messages, &domain.Message{ID: "30", SenderID: "alice", Data: "new", CreatedAt: now.Add(30 * time.Minute).UnixMilli()})
	updated, _ = model.Update(messagesLoadedMsg{chatID: chat.ID, messages: messages})
	model = updated.(Model)
	if model.conversation.viewport.AtBottom() || model.conversation.viewport.YOffset() != 0 || model.conversation.newMessages != 1 {
		t.Fatalf("offset=%d bottom=%v new=%d", model.conversation.viewport.YOffset(), model.conversation.viewport.AtBottom(), model.conversation.newMessages)
	}
	model.focused = focusMessages
	updated, _ = model.Update(keyPress("G"))
	model = updated.(Model)
	if !model.conversation.viewport.AtBottom() || model.conversation.newMessages != 0 {
		t.Fatal("G did not jump to the latest message and clear the indicator")
	}
}

func TestMessageBubblesUseOppositeAlignmentAndStayWithinWidth(t *testing.T) {
	const width = 42
	body := strings.Repeat("x", 80) + " Nguyễn 界 🙂"
	now := time.Date(2026, time.September, 2, 12, 0, 0, 0, time.Local)
	theme := newTheme(true)
	incoming := (MessageBubble{Message: &domain.Message{SenderName: "Alice", Data: body, CreatedAt: now.UnixMilli()}, Width: width}).View(theme)
	outgoing := (MessageBubble{Message: &domain.Message{IsSelf: true, Data: body, CreatedAt: now.UnixMilli()}, Width: width}).View(theme)

	for name, rendered := range map[string]string{"incoming": incoming, "outgoing": outgoing} {
		for _, line := range strings.Split(rendered, "\n") {
			if got := lipgloss.Width(line); got > width {
				t.Fatalf("%s bubble line width = %d, want <= %d: %q", name, got, width, line)
			}
		}
	}
	incomingLines := strings.Split(ansi.Strip(incoming), "\n")
	outgoingLines := strings.Split(ansi.Strip(outgoing), "\n")
	if !strings.HasPrefix(incomingLines[0], "Alice ·") || !strings.Contains(outgoingLines[0], "You ·") {
		t.Fatalf("message metadata missing:\nincoming=%q\noutgoing=%q", incomingLines[0], outgoingLines[0])
	}
	if incomingX, outgoingX := strings.Index(incomingLines[1], "x"), strings.Index(outgoingLines[1], "x"); incomingX < 0 || outgoingX <= incomingX {
		t.Fatalf("bubble alignment did not differ: incoming=%d outgoing=%d", incomingX, outgoingX)
	}
}

func TestNarrowMessageBubblesUseAvailableWidthAndCenterNewMarker(t *testing.T) {
	const width = 42
	theme := newTheme(true)
	message := &domain.Message{SenderName: "Alice", Data: strings.Repeat("x", 100)}
	wide := ansi.Strip((MessageBubble{Message: message, Width: width}).View(theme))
	narrow := ansi.Strip((MessageBubble{Message: message, Width: width, FullWidth: true}).View(theme))
	wideBody := strings.Split(wide, "\n")[1]
	narrowBody := strings.Split(narrow, "\n")[1]
	if strings.Count(narrowBody, "x") <= strings.Count(wideBody, "x") {
		t.Fatalf("narrow bubble did not expand: wide=%q narrow=%q", wideBody, narrowBody)
	}

	conversation := newConversation()
	conversation.newMessages = 2
	view := ansi.Strip(conversation.View(&domain.Chat{Name: "Alice"}, theme, width))
	marker := strings.Split(view, "\n")[1]
	wantX := (width - lipgloss.Width("2 new ↓")) / 2
	if strings.TrimSpace(marker) != "2 new ↓" || firstDisplayColumn(marker, "2 new ↓") != wantX {
		t.Fatalf("new-message marker is not centered: %q", marker)
	}
}

func keyPress(value string) tea.KeyPressMsg {
	switch value {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEsc}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "shift+tab":
		return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	default:
		return tea.KeyPressMsg{Code: []rune(value)[0], Text: value}
	}
}

func firstDisplayColumn(text, needle string) int {
	for _, line := range strings.Split(text, "\n") {
		if index := strings.Index(line, needle); index >= 0 {
			return lipgloss.Width(line[:index])
		}
	}
	return -1
}

func sendResult(t *testing.T, cmd tea.Cmd) tea.Msg {
	t.Helper()
	msg := cmd()
	if _, ok := msg.(messageSentMsg); ok {
		return msg
	}
	for _, command := range msg.(tea.BatchMsg) {
		if result := command(); result != nil {
			if _, ok := result.(messageSentMsg); ok {
				return result
			}
		}
	}
	t.Fatal("send command did not produce a result")
	return nil
}

type fakeBackend struct {
	chat              *domain.Chat
	text              string
	sendErr           error
	sendCalls         int
	status            domain.AppStatus
	contactSyncStarts bool
	contactSyncCalls  int
}

func (*fakeBackend) ListChats(context.Context) ([]*domain.Chat, error) {
	return nil, nil
}

func (*fakeBackend) ListMessages(context.Context, *domain.Chat) ([]*domain.Message, error) {
	return nil, nil
}

func (b *fakeBackend) SendText(_ context.Context, chat *domain.Chat, text string) error {
	b.sendCalls++
	b.chat = chat
	b.text = text
	return b.sendErr
}

func (b *fakeBackend) Status() domain.AppStatus { return b.status }

func (b *fakeBackend) StartContactSync(context.Context) bool {
	b.contactSyncCalls++
	return b.contactSyncStarts
}

func renderFooter(model Model, width int) string {
	return model.footer.View(model.status, model.chatList, model.conversation, model.composer, model.keys, model.focused, model.theme, width)
}
