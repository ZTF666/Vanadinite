package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/ztf/vanadinite/config"
	"github.com/ztf/vanadinite/system"
)

// SystemPanelData drives the persistent left panel.
type SystemPanelData struct {
	ID       system.Identity
	Snap     system.Snapshot
	FanSpeed int
	DaemonOK bool
	Units    config.Units
}

// SystemPanel renders the read-only left panel.
//
// The panel sizes itself to fit the longest content line (usually the Pi
// model string, which can be 30+ characters). The caller should measure the
// returned string with lipgloss.Width to lay out the right panel.
func SystemPanel(d SystemPanelData) string {
	// Compute inner content width: max of the LeftPanelWidth floor and the
	// widest identity row (label is padded to 7 + 1 space = 8 chars).
	inner := LeftPanelWidth - 4
	widen := func(s string) {
		if w := lipgloss.Width(s); w > inner {
			inner = w
		}
	}
	widen("Host    " + d.ID.Hostname)
	widen("Model   " + d.ID.PiModel)
	widen("Uptime  " + system.FormatUptime(d.Snap.Uptime))

	var b strings.Builder
	b.WriteString(Header.Render("SYSTEM") + "\n")
	b.WriteString(Dim.Render(strings.Repeat("─", inner)) + "\n")
	b.WriteString(kv("Host", d.ID.Hostname) + "\n")
	b.WriteString(kv("Model", d.ID.PiModel) + "\n")
	b.WriteString(kv("Uptime", system.FormatUptime(d.Snap.Uptime)) + "\n")
	b.WriteString("\n")

	b.WriteString(Header.Render("CPU TEMP") + "\n")
	tc := TempColor(d.Snap.TempC)
	shown := d.Units.ToDisplay(d.Snap.TempC)
	tempStr := lipgloss.NewStyle().Foreground(tc).Bold(true).Render(
		fmt.Sprintf("%5.1f%s", shown, d.Units.Label()))
	b.WriteString(tempStr + "  " + Bar(d.Snap.TempC, tc) + "\n")
	b.WriteString("\n")

	b.WriteString(Header.Render("FAN SPEED") + "\n")
	fanStr := Value.Render("  N/A ")
	fanBar := Bar(0, ColDarkRed)
	if d.FanSpeed >= 0 {
		fanStr = Value.Render(fmt.Sprintf("%5d%%", d.FanSpeed))
		fanBar = Bar(float64(d.FanSpeed), FanColor(d.FanSpeed))
	}
	b.WriteString(fanStr + "  " + fanBar + "\n")
	b.WriteString("\n")

	b.WriteString(Header.Render("DAEMON") + "\n")
	if d.DaemonOK {
		b.WriteString(Dot(true) + " " + Ok.Render("argononed") + "\n")
	} else {
		b.WriteString(Dot(false) + " " + Critical.Render("argononed") + "\n")
	}

	// Border.Width is the outer width: content + 2 (padding L/R) + 2 (border).
	return Border.Width(inner + 4).Render(b.String())
}

// RightPanel wraps arbitrary body content in the framed right panel.
// If height > 0 the panel is padded/clamped to that inner height so it
// matches the persistent left SystemPanel.
func RightPanel(width, height int, title, body string) string {
	if width < RightPanelMinW {
		width = RightPanelMinW
	}
	head := Header.Render(title) + "\n" + Dim.Render(strings.Repeat("─", width-4)) + "\n"
	style := Border.Width(width)
	if height > 0 {
		style = style.Height(height)
	}
	return style.Render(head + body)
}

// ---- shared helpers -----------------------------------------------------

func rule() string {
	return Dim.Render(strings.Repeat("─", LeftPanelWidth-4))
}

func kv(k, v string) string {
	return Label.Render(padRight(k, 7)) + " " + Value.Render(v)
}

func padRight(s string, n int) string {
	w := lipgloss.Width(s)
	if w >= n {
		return s
	}
	return s + strings.Repeat(" ", n-w)
}

func truncate(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if len(s) <= max {
		return s
	}
	if max <= 1 {
		return s[:max]
	}
	return s[:max-1] + "…"
}

// MenuLine renders one row of a numbered menu.
func MenuLine(idx, cursor int, num, label string) string {
	prefix := "  "
	if idx == cursor {
		prefix = Selected.Render(" › ")
	}
	txt := Value.Render(fmt.Sprintf("%s. %s", num, label))
	if idx == cursor {
		txt = Selected.Render(fmt.Sprintf(" %s. %s ", num, label))
	}
	return prefix + txt
}

// InputBox renders a prompt with the current buffer + a caret when active.
func InputBox(prompt, buf string, active bool) string {
	caret := ""
	if active {
		caret = Selected.Render("▏")
	}
	val := Value.Render(buf)
	return Label.Render(prompt) + " " + val + caret
}
