package ui

import "github.com/charmbracelet/lipgloss"

// Vanadinite palette — the mineral's oxidized-red spectrum, no purple/pink.
var (
	ColBackground = lipgloss.Color("#0a0a0f") // jet black — void
	ColWhite      = lipgloss.Color("#e8e8f0") // active values, selected text
	ColDim        = lipgloss.Color("#2a0a0a") // burnt umber — empty bar fills
	ColMuted      = lipgloss.Color("#a86060") // dusty rose — labels, hints

	// Red gradient shared with the banner + byline.
	ColDarkRed = lipgloss.Color("#4a0000") // deep oxidized red — inactive borders
	ColRed     = lipgloss.Color("#cc0000") // vanadinite crystal red — borders, headers
	ColNeonRed = lipgloss.Color("#ff2b47") // hot neon red — focus, critical
)

var (
	Border = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColRed).
		Padding(0, 1)

	Header = lipgloss.NewStyle().Foreground(ColRed).Bold(true)
	Label  = lipgloss.NewStyle().Foreground(ColMuted)
	Value  = lipgloss.NewStyle().Foreground(ColWhite)
	Dim    = lipgloss.NewStyle().Foreground(ColDim)
	Hint   = lipgloss.NewStyle().Foreground(ColMuted)

	Selected = lipgloss.NewStyle().Foreground(ColWhite).Background(ColDarkRed)
	Critical = lipgloss.NewStyle().Foreground(ColNeonRed).Bold(true)
	Ok       = lipgloss.NewStyle().Foreground(ColNeonRed).Bold(true)

	SaveButton = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColDarkRed).
			Foreground(ColMuted).
			Padding(0, 2)

	SaveButtonFocused = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(ColNeonRed).
				Foreground(ColWhite).
				Bold(true).
				Padding(0, 2)
)

const (
	LeftPanelWidth = 30
	RightPanelMinW = 46
	BarWidth       = 14
	TempWarn       = 55.0
	TempHot        = 65.0
)

// TempColor returns the color for a temperature reading, walking the
// dark-red → red → neon-red gradient as temperature rises.
func TempColor(t float64) lipgloss.Color {
	switch {
	case t >= TempHot:
		return ColNeonRed
	case t >= TempWarn:
		return ColRed
	default:
		return ColDarkRed
	}
}

// FanColor returns the fan-bar fill color: dark red normally, neon red
// once the fan is really working (≥70%).
func FanColor(pct int) lipgloss.Color {
	if pct >= 70 {
		return ColNeonRed
	}
	if pct >= 40 {
		return ColRed
	}
	return ColDarkRed
}

// Bar renders a horizontal bar of BarWidth cells, `pct` (0-100) filled.
func Bar(pct float64, color lipgloss.Color) string {
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	filled := int(float64(BarWidth) * pct / 100.0)
	if filled > BarWidth {
		filled = BarWidth
	}
	fill := lipgloss.NewStyle().Foreground(color).Render(repeat("█", filled))
	empty := Dim.Render(repeat("░", BarWidth-filled))
	return fill + empty
}

func repeat(s string, n int) string {
	if n <= 0 {
		return ""
	}
	out := make([]byte, 0, len(s)*n)
	for i := 0; i < n; i++ {
		out = append(out, s...)
	}
	return string(out)
}

// Dot returns a colored ● glyph for daemon status.
func Dot(ok bool) string {
	if ok {
		return Ok.Render("●")
	}
	return Critical.Render("●")
}
