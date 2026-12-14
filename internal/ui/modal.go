package ui

import (
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type modal struct {
	title string
	body  string
	vp    viewport.Model
}

func newInfo(title, body string) *modal {
	return &modal{
		title: title,
		body:  body,
		vp:    viewport.New(40, 8),
	}
}

// update handles one message. The bool reports that the modal must close.
func (m *modal) update(msg tea.Msg) bool {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return false
	}
	switch key.String() {
	case "esc", "q", "enter":
		return true
	case "j", "down":
		m.vp.ScrollDown(1)
	case "k", "up":
		m.vp.ScrollUp(1)
	case "g", "home":
		m.vp.GotoTop()
	case "G", "end":
		m.vp.GotoBottom()
	case "ctrl+d", "pgdown":
		m.vp.PageDown()
	case "ctrl+u", "pgup":
		m.vp.PageUp()
	}
	return false
}

func (a *App) openModal(m *modal) tea.Cmd {
	a.modal = m
	if m != nil {
		m.vp.SetContent(m.body)
	}
	return nil
}

func (a *App) modalView(w, h int) string {
	m := a.modal
	if w < 20 || h < 6 {
		return fitBlock(m.title, w, h)
	}
	boxW := min(88, w-8)
	if boxW < 30 {
		boxW = w - 2
	}
	innerW := boxW - 4
	vpH := min(18, max(2, h-11))
	if m.vp.Width != innerW || m.vp.Height != vpH {
		m.vp.Width = innerW
		m.vp.Height = vpH
		m.vp.SetContent(m.body)
	}
	content := lipgloss.JoinVertical(lipgloss.Left,
		fit(a.th.ModalTitle.Render(m.title), innerW), "",
		m.vp.View(),
		"",
		fit(a.th.Muted.Render("esc close · j/k scroll"), innerW),
	)
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, a.th.Modal.Width(innerW).Render(content))
}
