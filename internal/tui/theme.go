package tui

import (
	"image/color"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
)

type theme struct {
	accent color.Color

	pane            lipgloss.Style
	title           lipgloss.Style
	mutedText       lipgloss.Style
	selected        lipgloss.Style
	errorText       lipgloss.Style
	incomingSurface lipgloss.Style
	outgoingSurface lipgloss.Style
}

func newTheme(isDark bool) theme {
	lightDark := lipgloss.LightDark(isDark)
	accent := lightDark(lipgloss.Color("#5A56E0"), lipgloss.Color("#8B88FF"))
	muted := lightDark(lipgloss.Color("#6B7280"), lipgloss.Color("#9CA3AF"))
	errorColor := lightDark(lipgloss.Color("#B42318"), lipgloss.Color("#FF6B6B"))
	outgoingSurface := lightDark(lipgloss.Color("#E7E6FF"), lipgloss.Color("#302E55"))

	return theme{
		accent: accent,
		pane: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(muted).
			Padding(0, 1),
		title:           lipgloss.NewStyle().Bold(true).Foreground(accent),
		mutedText:       lipgloss.NewStyle().Foreground(muted),
		selected:        lipgloss.NewStyle().Bold(true).Foreground(accent).Background(outgoingSurface),
		errorText:       lipgloss.NewStyle().Foreground(errorColor),
		incomingSurface: lipgloss.NewStyle().Background(lightDark(lipgloss.Color("#EEF0F4"), lipgloss.Color("#252A33"))),
		outgoingSurface: lipgloss.NewStyle().Background(outgoingSurface),
	}
}

func (m *Model) applyTheme(isDark bool) {
	m.theme = newTheme(isDark)
	m.help.Styles = help.DefaultStyles(isDark)
	applyInputTheme(&m.input, m.theme, isDark)
	m.chatList.applyTheme(m.theme, isDark)
	m.conversation.resize(m.conversation.viewport.Width(), m.conversation.viewport.Height()+messageHeaderHeight, m.theme, time.Now())
}

func applyInputTheme(input *textinput.Model, theme theme, isDark bool) {
	styles := textinput.DefaultStyles(isDark)
	styles.Focused.Prompt = theme.title
	styles.Focused.Placeholder = theme.mutedText
	styles.Blurred.Prompt = theme.title
	styles.Blurred.Placeholder = theme.mutedText
	input.SetStyles(styles)
}
