package tui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const loginWideWidth = 108

type LoginModel struct {
	ctx           context.Context
	qrPath        string
	authenticate  func(context.Context) error
	authResult    <-chan error
	qrData        []byte
	err           error
	width         int
	height        int
	authenticated bool
	theme         theme
}

type (
	loginResultMsg struct{ err error }
	qrReadyMsg     []byte
	qrPollMsg      struct{}
)

func NewLogin(ctx context.Context, qrPath string, result <-chan error, authenticate func(context.Context) error) LoginModel {
	return LoginModel{ctx: ctx, qrPath: qrPath, authResult: result, authenticate: authenticate, theme: newTheme(true)}
}

func (m LoginModel) Init() tea.Cmd {
	return tea.Batch(tea.RequestBackgroundColor, waitForLogin(m.authResult), pollForQR())
}

func (m LoginModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		m.theme = newTheme(msg.IsDark())
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case qrPollMsg:
		data, err := os.ReadFile(m.qrPath)
		if errors.Is(err, os.ErrNotExist) {
			return m, pollForQR()
		}
		if err != nil {
			m.err = fmt.Errorf("read login QR: %w", err)
			return m, nil
		}
		return m, func() tea.Msg { return qrReadyMsg(data) }
	case qrReadyMsg:
		if !bytes.Equal(m.qrData, msg) {
			m.qrData = msg
			if !validQRImage(msg) {
				m.err = errors.New("login QR is not a valid PNG image")
			}
		}
		return m, pollForQR()
	case loginResultMsg:
		if msg.err == nil {
			m.authenticated = true
			return m, tea.Quit
		}
		m.err = msg.err
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "r":
			if m.err != nil && m.authenticate != nil {
				m.err = nil
				m.qrData = nil
				return m, tea.Batch(authenticate(m.ctx, m.authenticate), pollForQR())
			}
		}
	}
	return m, nil
}

func (m LoginModel) View() tea.View {
	view := tea.NewView(m.viewContent())
	view.AltScreen = true
	return view
}

func (m LoginModel) viewContent() string {
	if m.width <= 0 || m.height <= 0 {
		return "Preparing sign in..."
	}
	if m.width < minTerminalWidth || m.height < minTerminalHeight {
		return minimumSizeView(m.width, m.height)
	}

	if m.width >= loginWideWidth {
		return m.wideView()
	}
	return m.stackedView()
}

func (m LoginModel) wideView() string {
	const gap = 2
	usable := max(1, m.width-4-gap*2)
	leftWidth := max(18, min(24, usable/5))
	rightWidth := max(26, min(32, usable/4))
	centerWidth := max(1, usable-leftWidth-rightWidth)

	identity := ansi.Wrap(m.theme.title.Render("zca")+"\nZalo in your terminal\n\n"+
		m.theme.title.Render("Secure QR sign-in")+"\n"+
		m.theme.mutedText.Render("No password is stored here."), leftWidth, "")
	instructions := m.instructions(rightWidth, true, m.height >= 20)
	qr := renderQRCodeWithin(m.qrData, centerWidth, max(1, m.height-2))
	sectionHeight := max(lipgloss.Height(identity), lipgloss.Height(instructions), lipgloss.Height(qr))

	left := loginSection(identity, leftWidth, sectionHeight, lipgloss.Left)
	center := loginSection(qr, centerWidth, sectionHeight, lipgloss.Center)
	right := loginSection(instructions, rightWidth, sectionHeight, lipgloss.Left)
	content := lipgloss.JoinHorizontal(lipgloss.Top, left, strings.Repeat(" ", gap), center, strings.Repeat(" ", gap), right)
	return loginScreen(content, m.width, m.height)
}

func (m LoginModel) stackedView() string {
	contentWidth := max(1, m.width-4)
	identity := m.theme.title.Render("zca · Sign in with Zalo")
	instructions := m.instructions(contentWidth, false, false)
	qrRows := max(0, m.height-2-lipgloss.Height(identity)-lipgloss.Height(instructions)-2)
	qr := renderQRCodeWithin(m.qrData, contentWidth, qrRows)

	sections := []string{identity}
	if qr != "" {
		sections = append(sections, lipgloss.NewStyle().Width(contentWidth).Align(lipgloss.Center).Render(qr))
	}
	sections = append(sections, instructions)
	return loginScreen(strings.Join(sections, "\n\n"), m.width, m.height)
}

func (m LoginModel) instructions(width int, wide, detailed bool) string {
	lines := make([]string, 0, 10)
	if wide {
		lines = append(lines, m.theme.title.Render("Sign in with Zalo"))
	}
	if detailed {
		lines = append(lines, "", "1. Open Zalo on your phone", "2. Open the QR scanner", "3. Scan and confirm", "", "QR image", m.qrPath)
	} else {
		lines = append(lines, "1. Open Zalo and scan this code", "QR image: "+m.qrPath)
	}
	switch {
	case m.err != nil:
		lines = append(lines, "", m.theme.errorText.Render("Login failed: "+m.err.Error()), "r retry · esc cancel")
	case len(m.qrData) == 0:
		lines = append(lines, "", "Generating a secure QR…", m.theme.mutedText.Render("esc cancel"))
	default:
		lines = append(lines, "", m.theme.mutedText.Render("Waiting for confirmation… · esc cancel"))
	}
	return ansi.Wrap(strings.Join(lines, "\n"), max(1, width), "")
}

func loginSection(content string, width, height int, alignment lipgloss.Position) string {
	return lipgloss.NewStyle().Width(width).Height(height).Align(alignment).AlignVertical(lipgloss.Center).Render(content)
}

func loginScreen(content string, width, height int) string {
	return lipgloss.NewStyle().Width(width).Height(height).
		Align(lipgloss.Center).AlignVertical(lipgloss.Center).Render(content)
}

func (m LoginModel) Authenticated() bool { return m.authenticated }

func waitForLogin(result <-chan error) tea.Cmd {
	return func() tea.Msg { return loginResultMsg{err: <-result} }
}

func authenticate(ctx context.Context, login func(context.Context) error) tea.Cmd {
	return func() tea.Msg { return loginResultMsg{err: login(ctx)} }
}

func pollForQR() tea.Cmd {
	return tea.Tick(250*time.Millisecond, func(time.Time) tea.Msg { return qrPollMsg{} })
}
