package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// StatusBar renders the bottom keybind hint plus an optional transient message.
// Hints are context-sensitive: pass the list appropriate to the current view.
func StatusBar(width int, hints []string, msg string, msgStyle lipgloss.Style) string {
	rendered := make([]string, len(hints))
	for i, h := range hints {
		rendered[i] = Hint.Render(h)
	}
	left := strings.Join(rendered, "  ")
	if msg == "" {
		return left
	}
	pad := width - lipgloss.Width(left) - lipgloss.Width(msg) - 2
	if pad < 2 {
		return left + "\n" + msgStyle.Render(msg)
	}
	return left + strings.Repeat(" ", pad) + msgStyle.Render(msg)
}

// TitleBar renders the top title strip with app name + daemon status.
func TitleBar(width int, daemonOK bool) string {
	title := Header.Render(" VANADINITE ") + Dim.Render(" v1.0.0 ")
	right := Label.Render("argononed ") + Dot(daemonOK)
	pad := width - lipgloss.Width(title) - lipgloss.Width(right)
	if pad < 1 {
		pad = 1
	}
	return title + strings.Repeat(" ", pad) + right
}
