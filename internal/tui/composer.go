package tui

import (
	"strings"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/amrakk/zca-cli/internal/domain"
)

type Composer struct {
	input   textinput.Model
	spinner spinner.Model
	sending bool
	err     string
}

func newComposer() Composer {
	input := textinput.New()
	input.Placeholder = "Write a message…"
	return Composer{input: input, spinner: spinner.New(spinner.WithSpinner(spinner.MiniDot))}
}

func (c *Composer) applyTheme(theme theme, isDark bool) {
	applyInputTheme(&c.input, theme, isDark)
	c.spinner.Style = theme.title
}

func (c *Composer) BeginSend() (string, tea.Cmd, bool) {
	if c.sending || strings.TrimSpace(c.input.Value()) == "" {
		return "", nil, false
	}
	c.sending = true
	c.err = ""
	c.spinner = spinner.New(spinner.WithSpinner(spinner.MiniDot), spinner.WithStyle(c.spinner.Style))
	return c.input.Value(), c.spinner.Tick, true
}

func (c *Composer) FinishSend(err error) {
	c.sending = false
	c.err = ""
	if err != nil {
		c.err = err.Error()
		return
	}
	c.input.Reset()
}

func (c *Composer) Update(msg tea.Msg) tea.Cmd {
	if _, ok := msg.(spinner.TickMsg); ok {
		if !c.sending {
			return nil
		}
		var cmd tea.Cmd
		c.spinner, cmd = c.spinner.Update(msg)
		return cmd
	}
	var cmd tea.Cmd
	c.input, cmd = c.input.Update(msg)
	return cmd
}

func (c *Composer) SetWidth(width int) {
	c.input.SetWidth(width)
}

func (c Composer) Empty() bool {
	return c.input.Value() == ""
}

func (c *Composer) Focus() tea.Cmd {
	return c.input.Focus()
}

func (c *Composer) Blur() {
	c.input.Blur()
}

func (c Composer) Error() string { return c.err }

func (c Composer) View(chat *domain.Chat, theme theme, width int) string {
	title := "Message"
	if chat != nil {
		title += " to " + chatName(chat)
	}
	if c.sending {
		title = joinColumns(theme.title.Render(title), c.spinner.View(), width)
	} else {
		title = theme.title.Render(truncate(title, width))
	}
	return title + "\n" + truncate(c.input.View(), width)
}
