package tui

import (
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/amrakk/zca-cli/internal/domain"
)

type Footer struct {
	help       help.Model
	spinner    spinner.Model
	version    string
	manualSync bool
	monochrome bool
}

func newFooter(version string) Footer {
	if strings.TrimSpace(version) == "" {
		version = "dev"
	}
	return Footer{
		help:    help.New(),
		spinner: spinner.New(spinner.WithSpinner(spinner.MiniDot)),
		version: version,
	}
}

func (f *Footer) applyTheme(theme theme, isDark bool) {
	f.help.Styles = help.DefaultStyles(isDark)
	f.spinner.Style = theme.connecting
}

func (f *Footer) SetWidth(width int) {
	f.help.SetWidth(max(0, width-2))
}

func (f *Footer) SetColorProfile(profile colorprofile.Profile) {
	f.monochrome = profile == colorprofile.NoTTY || profile == colorprofile.ASCII
}

func (f *Footer) StartManualSync() tea.Cmd {
	f.manualSync = true
	f.spinner = spinner.New(spinner.WithSpinner(spinner.MiniDot), spinner.WithStyle(f.spinner.Style))
	return f.spinner.Tick
}

func (f *Footer) FinishManualSync() {
	f.manualSync = false
}

func (f *Footer) Update(msg spinner.TickMsg) tea.Cmd {
	if !f.manualSync {
		return nil
	}
	var cmd tea.Cmd
	f.spinner, cmd = f.spinner.Update(msg)
	return cmd
}

func (f Footer) View(
	status domain.AppStatus,
	chatList ChatList,
	conversation Conversation,
	composer Composer,
	keys keyMap,
	focus focusPane,
	theme theme,
	width int,
) string {
	tag := theme.appTag.Render(" zca " + f.version + " ")
	leftWidth := max(0, width-lipgloss.Width(tag)-1)
	text, style, action := f.status(status, chatList, conversation, composer, keys, focus, theme)
	left := style.Render(fitFooterStatus(text, action, leftWidth))
	return lipgloss.NewStyle().Width(max(0, width)).Render(joinColumns(left, tag, width))
}

func (f Footer) status(
	status domain.AppStatus,
	chatList ChatList,
	conversation Conversation,
	composer Composer,
	keys keyMap,
	focus focusPane,
	theme theme,
) (string, lipgloss.Style, string) {
	switch {
	case composer.Error() != "":
		return "Send failed: " + composer.Error(), theme.errorText, "enter retry"
	case conversation.Error() != "":
		return "Messages: " + conversation.Error(), theme.errorText, "r retry"
	case chatList.Error() != "":
		return "Chats: " + chatList.Error(), theme.errorText, "r retry"
	case status.ContactError != "":
		return "Contacts: " + status.ContactError, theme.errorText, "r retry"
	case status.Contacts == domain.ContactSyncFailed:
		return "Contacts unavailable", theme.errorText, "r retry"
	case status.ListenerError != "":
		return "Listener: " + status.ListenerError, theme.errorText, ""
	default:
		shortHelp := f.help.ShortHelpView(keys.shortHelp(focus, chatList.Searching()))
		return f.operationalStatus(status, theme) + " · " + shortHelp, theme.mutedText, ""
	}
}

func (f Footer) ManualSyncing() bool { return f.manualSync }

func (f Footer) operationalStatus(status domain.AppStatus, theme theme) string {
	glyph, label, style := "○", "Offline", theme.mutedText
	if f.monochrome {
		glyph = "-"
	}
	switch status.Listener {
	case domain.ListenerConnecting:
		glyph, label, style = "◐", "Connecting", theme.connecting
		if f.monochrome {
			glyph = "~"
		}
	case domain.ListenerConnected:
		glyph, label, style = "●", "Connected", theme.connected
		if f.monochrome {
			glyph = "+"
		}
	case domain.ListenerDisconnected:
		glyph, label, style = "●", "Disconnected", theme.disconnected
		if f.monochrome {
			glyph = "!"
		}
	}
	if f.manualSync && status.Contacts == domain.ContactSyncRunning {
		return style.Render(glyph) + " " + f.spinner.View() + " " + label
	}
	return style.Render(glyph + " " + label)
}

func fitFooterStatus(text, action string, width int) string {
	if action == "" {
		return truncate(text, width)
	}
	full := text + " · " + action
	if lipgloss.Width(full) <= width {
		return full
	}
	actionWidth := lipgloss.Width(action)
	if width <= actionWidth+3 {
		return truncate(action, width)
	}
	return truncate(text, max(0, width-actionWidth-3)) + " · " + action
}
