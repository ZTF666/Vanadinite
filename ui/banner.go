package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// VANADINITE wordmark in "ANSI Shadow" figlet style, split into three
// same-height segments so a per-column color gradient can be applied.
var (
	bannerVAN = []string{
		"██╗   ██╗ █████╗ ███╗   ██╗",
		"██║   ██║██╔══██╗████╗  ██║",
		"██║   ██║███████║██╔██╗ ██║",
		"╚██╗ ██╔╝██╔══██║██║╚██╗██║",
		" ╚████╔╝ ██║  ██║██║ ╚████║",
		"  ╚═══╝  ╚═╝  ╚═╝╚═╝  ╚═══╝",
	}
	bannerADI = []string{
		" █████╗ ██████╗ ██╗",
		"██╔══██╗██╔══██╗██║",
		"███████║██║  ██║██║",
		"██╔══██║██║  ██║██║",
		"██║  ██║██████╔╝██║",
		"╚═╝  ╚═╝╚═════╝ ╚═╝",
	}
	bannerNITE = []string{
		"███╗   ██╗██╗████████╗███████╗",
		"████╗  ██║██║╚══██╔══╝██╔════╝",
		"██╔██╗ ██║██║   ██║   █████╗  ",
		"██║╚██╗██║██║   ██║   ██╔══╝  ",
		"██║ ╚████║██║   ██║   ███████╗",
		"╚═╝  ╚═══╝╚═╝   ╚═╝   ╚══════╝",
	}
)

// Banner renders the VANADINITE wordmark with a smooth left-to-right RGB
// gradient: rebeccapurple → neon green → terminal red.
func Banner() string {
	rows := make([]string, len(bannerVAN))
	for i := range bannerVAN {
		combined := bannerVAN[i] + bannerADI[i] + bannerNITE[i]
		rows[i] = gradientLine(combined)
	}
	return strings.Join(rows, "\n")
}

// gradientLine colors each rune of `row` with a color sampled from the
// 3-stop gradient at t = idx / (width-1).
func gradientLine(row string) string {
	runes := []rune(row)
	if len(runes) == 0 {
		return ""
	}
	last := float64(len(runes) - 1)
	var b strings.Builder
	for i, r := range runes {
		t := 0.0
		if last > 0 {
			t = float64(i) / last
		}
		c := gradientColor(t)
		b.WriteString(lipgloss.NewStyle().Foreground(c).Bold(true).Render(string(r)))
	}
	return b.String()
}

// gradientColor returns the color at position t (0..1) along a 3-stop
// vanadinite-red gradient: dark red (0.0) → red (0.5) → neon red (1.0).
func gradientColor(t float64) lipgloss.Color {
	dark := [3]int{0x4a, 0x00, 0x00}
	red := [3]int{0xcc, 0x00, 0x00}
	neon := [3]int{0xff, 0x2b, 0x47}
	var rgb [3]int
	if t < 0.5 {
		s := t * 2
		for k := 0; k < 3; k++ {
			rgb[k] = lerp(dark[k], red[k], s)
		}
	} else {
		s := (t - 0.5) * 2
		for k := 0; k < 3; k++ {
			rgb[k] = lerp(red[k], neon[k], s)
		}
	}
	return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", rgb[0], rgb[1], rgb[2]))
}

func lerp(a, b int, t float64) int {
	v := float64(a) + (float64(b)-float64(a))*t
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return int(v)
}

// BannerCentered wraps Banner in a full-width block centered horizontally.
func BannerCentered(width int) string {
	return lipgloss.NewStyle().
		Width(width).
		Align(lipgloss.Center).
		Render(Banner())
}
