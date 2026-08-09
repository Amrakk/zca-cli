package tui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type LoginModel struct {
	ctx           context.Context
	qrPath        string
	authenticate  func(context.Context) error
	authResult    <-chan error
	qrData        []byte
	qr            string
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
		m.qr = renderQRCode(m.qrData, min(64, max(1, m.width-8)))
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
			m.qr = renderQRCode(msg, min(64, max(1, m.width-8)))
			if m.qr == "" {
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
				m.qrData, m.qr = nil, ""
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

	lines := []string{m.theme.title.Render("Sign in to Zalo"), ""}
	switch {
	case m.err != nil:
		lines = append(lines,
			m.theme.errorText.Render(truncate("Login failed: "+m.err.Error(), m.width-8)),
			"",
			"r retry  ·  esc cancel",
		)
	case m.qr == "":
		lines = append(lines, "Generating a secure QR code…", "", m.theme.mutedText.Render("ctrl+c cancel"))
	default:
		qr := m.qr
		if lipgloss.Height(qr)+9 > m.height {
			qr = m.theme.mutedText.Render("Inline QR needs a taller terminal; open the image path below.")
		}
		lines = append(lines, "Scan with Zalo on your phone", "", qr, "",
			m.theme.mutedText.Render(truncate("QR image: "+m.qrPath, m.width-8)),
			m.theme.mutedText.Render("Waiting for confirmation…  ·  ctrl+c cancel"),
		)
	}

	contentWidth := min(72, m.width-4)
	contentHeight := min(m.height-2, lipgloss.Height(strings.Join(lines, "\n"))+2)
	card := pane(m.theme, contentWidth, contentHeight, strings.Join(lines, "\n"), true)
	return lipgloss.NewStyle().Width(m.width).Height(m.height).
		Align(lipgloss.Center).AlignVertical(lipgloss.Center).Render(card)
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

func renderQRCode(data []byte, width int) string {
	if len(data) == 0 || width <= 0 {
		return ""
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return ""
	}
	bounds := img.Bounds()
	width = min(width, bounds.Dx())
	height := max(2, width*bounds.Dy()/bounds.Dx())
	if height%2 != 0 {
		height++
	}

	var out strings.Builder
	for y := 0; y < height; y += 2 {
		if y > 0 {
			out.WriteByte('\n')
		}
		for x := 0; x < width; x++ {
			top := darkPixel(img, bounds.Min.X+x*bounds.Dx()/width, bounds.Min.Y+y*bounds.Dy()/height)
			bottom := darkPixel(img, bounds.Min.X+x*bounds.Dx()/width, bounds.Min.Y+(y+1)*bounds.Dy()/height)
			switch {
			case top && bottom:
				out.WriteRune('█')
			case top:
				out.WriteRune('▀')
			case bottom:
				out.WriteRune('▄')
			default:
				out.WriteByte(' ')
			}
		}
	}
	return out.String()
}

func darkPixel(img image.Image, x, y int) bool {
	r, g, b, _ := img.At(x, y).RGBA()
	return 299*r+587*g+114*b < 500*0xffff
}
