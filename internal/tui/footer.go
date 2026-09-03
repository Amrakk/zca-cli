package tui

import (
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/amrakk/zca-cli/internal/domain"
)

type Footer struct {
	help       help.Model
	version    string
	monochrome bool
}

func newFooter(version string) Footer {
	if strings.TrimSpace(version) == "" {
		version = "dev"
	}
	return Footer{
		help:    help.New(),
		version: version,
	}
}

func (f *Footer) applyTheme(isDark bool) {
	f.help.Styles = help.DefaultStyles(isDark)
}

func (f *Footer) SetWidth(width int) {
	f.help.SetWidth(max(0, width-2))
}

func (f *Footer) SetColorProfile(profile colorprofile.Profile) {
	f.monochrome = profile == colorprofile.NoTTY || profile == colorprofile.ASCII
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
	text, style, action := f.status(status, chatList, conversation, composer, keys, focus, theme)
	tag := f.tag(theme, width, lipgloss.Width(text), lipgloss.Width(action))
	gap := 0
	if tag != "" {
		gap = 1
	}
	leftWidth := max(0, width-lipgloss.Width(tag)-gap)
	left := style.Render(fitFooterStatus(text, action, leftWidth))
	return lipgloss.NewStyle().Width(max(0, width)).Render(joinColumns(left, tag, width))
}

func (f Footer) tag(theme theme, width, textWidth, actionWidth int) string {
	padded := theme.appTag.Render(" zca " + f.version + " ")
	if textWidth+lipgloss.Width(padded)+1 <= width {
		return padded
	}
	compact := theme.appTag.Render("zca " + f.version)
	if lipgloss.Width(compact) > width || actionWidth > 0 && actionWidth+lipgloss.Width(compact)+1 > width {
		return ""
	}
	return compact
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
	case status.ListenerError != "":
		return "Listener: " + status.ListenerError, theme.errorText, ""
	default:
		shortHelp := f.help.ShortHelpView(keys.shortHelp(focus, chatList.Searching()))
		return f.operationalStatus(status, theme) + " · " + shortHelp, theme.mutedText, ""
	}
}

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
