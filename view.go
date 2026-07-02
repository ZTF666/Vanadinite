package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/ztf/vanadinite/config"
	"github.com/ztf/vanadinite/fan"
	"github.com/ztf/vanadinite/sysinfo"
	"github.com/ztf/vanadinite/ui"
)

// View renders the whole screen.
func (m Model) View() string {
	if m.width == 0 {
		return "starting…"
	}
	if time.Now().After(m.statusExpires) {
		m.statusMsg = ""
	}

	logo := ui.LogoCentered(m.width, m.logo)
	banner := ui.BannerCentered(m.width)
	centered := lipgloss.NewStyle().Width(m.width).Align(lipgloss.Center)
	subtitle := centered.Render(
		lipgloss.NewStyle().Foreground(ui.ColMuted).Render(" v1.0.0 · ") +
			ui.Label.Render("argononed ") + ui.Dot(m.daemonOK))
	byline := centered.Render(ui.Label.Render("by : ") +
		lipgloss.NewStyle().Foreground(ui.ColNeonRed).Bold(true).Render("ZTF666"))

	left := ui.SystemPanel(ui.SystemPanelData{
		ID:       m.identity,
		Snap:     m.snap,
		FanSpeed: m.fanSpeed,
		DaemonOK: m.daemonOK,
		Units:    m.units,
	})
	leftWidth := lipgloss.Width(left)

	rightWidth := m.width - leftWidth
	if rightWidth < ui.RightPanelMinW {
		rightWidth = ui.RightPanelMinW
	}

	// Match the right panel's inner height to the left so both frames
	// bottom-align. Border adds 2 rows (top+bottom) — subtract for inner.
	rightInner := lipgloss.Height(left) - 2
	right := m.renderScreen(rightWidth, rightInner)

	body := lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	status := ui.StatusBar(m.width, m.hints(), m.statusMsg, m.statusStyle)

	head := banner + "\n" + subtitle + "\n" + byline
	if logo != "" {
		head = logo + "\n" + head
	}
	return head + "\n" + body + "\n" + status
}

func (m Model) hints() []string {
	base := []string{"↑↓ Navigate", "Enter Select", "Esc Back", "q Quit"}
	switch m.current() {
	case ScrFanAlways, ScrFanPreset:
		return []string{"digits Enter value", "Enter Confirm", "Backspace Erase", "Esc Cancel"}
	case ScrFanCustom:
		return []string{"digits Enter value", "Enter Confirm/finish (blank)", "Ctrl+D Finish", "Esc Cancel"}
	case ScrUnits:
		return []string{"1/C Celsius", "2/F Fahrenheit", "Enter Save", "Esc Cancel"}
	case ScrConfirm:
		return []string{"Y confirm", "N cancel"}
	case ScrSysTemps, ScrSysCPU, ScrSysStorage, ScrSysRAM, ScrSysIP, ScrSysFan:
		return []string{"Enter/Esc Back"}
	}
	return base
}

func (m Model) renderScreen(width, height int) string {
	switch m.current() {
	case ScrMain:
		return ui.RightPanel(width, height, "MAIN MENU", m.viewMenu(mainMenuItems, m.menuIdx))
	case ScrFanMenu:
		body := m.viewFanCurrent() + "\n\n" + m.viewMenu(fanMenuItems, m.fanIdx)
		return ui.RightPanel(width, height, "FAN CONFIGURATION", body)
	case ScrFanAlways:
		return ui.RightPanel(width, height, "FAN · ALWAYS ON",
			ui.Label.Render("Enter fan speed (30–100):")+"\n\n"+
				ui.InputBox("  speed%", m.inputBuf, true)+"\n\n"+
				ui.Dim.Render("Press Enter to save. Esc to cancel."))
	case ScrFanPreset:
		return ui.RightPanel(width, height, "FAN · PRESET CURVE", m.viewPresetProgress())
	case ScrFanCustom:
		return ui.RightPanel(width, height, "FAN · CUSTOM CURVE", m.viewCustomProgress())
	case ScrUnits:
		return ui.RightPanel(width, height, "CONFIGURE UNITS", m.viewUnits())
	case ScrSysInfoMenu:
		return ui.RightPanel(width, height, "SYSTEM INFORMATION", m.viewMenu(sysMenuItems, m.sysIdx))
	case ScrSysTemps:
		return ui.RightPanel(width, height, "TEMPERATURES", m.viewSysTemps())
	case ScrSysCPU:
		return ui.RightPanel(width, height, "CPU UTILIZATION", m.viewSysCPU())
	case ScrSysStorage:
		return ui.RightPanel(width, height, "STORAGE CAPACITY", m.viewSysStorage())
	case ScrSysRAM:
		return ui.RightPanel(width, height, "RAM", m.viewSysRAM())
	case ScrSysIP:
		return ui.RightPanel(width, height, "IP ADDRESS", m.viewSysIP())
	case ScrSysFan:
		return ui.RightPanel(width, height, "FAN SPEED", m.viewSysFan())
	case ScrConfirm:
		return ui.RightPanel(width, height, "CONFIRM", m.viewConfirm())
	}
	return ""
}

// ---- rendering: menus ---------------------------------------------------

func (m Model) viewMenu(items []string, sel int) string {
	var b strings.Builder
	for i, item := range items {
		num := fmt.Sprintf("%d", i+1)
		if item == "Back" {
			num = "0"
		}
		b.WriteString(ui.MenuLine(i, sel, num, item))
		b.WriteString("\n")
	}
	return b.String()
}

// ---- rendering: fan -----------------------------------------------------

func (m Model) viewFanCurrent() string {
	c := m.fanCfg
	var summary string
	switch c.Mode {
	case fan.ModeAlwaysOn:
		summary = fmt.Sprintf("Always on @ %d%%", c.AlwaysSpeed)
	case fan.ModePreset:
		summary = "Preset curve: " + curveSummary(c.Curve)
	case fan.ModeCustom:
		summary = "Custom curve: " + curveSummary(c.Curve)
	default:
		summary = "unset"
	}
	return ui.Label.Render("Current: ") + ui.Value.Render(summary)
}

func curveSummary(c []fan.Threshold) string {
	if len(c) == 0 {
		return "(empty)"
	}
	parts := make([]string, len(c))
	for i, p := range c {
		parts[i] = fmt.Sprintf("%d°C→%d%%", p.Temp, p.Speed)
	}
	return strings.Join(parts, "  ")
}

func (m Model) viewPresetProgress() string {
	var b strings.Builder
	b.WriteString(ui.Label.Render("Enter fan speed (30–100) for each temperature.") + "\n\n")
	for i, t := range m.fanPresetTemps {
		status := "  "
		val := ""
		if i < len(m.fanPairs) {
			status = ui.Ok.Render(" ✓ ")
			val = ui.Value.Render(fmt.Sprintf("%d%%", m.fanPairs[i].Speed))
		} else if i == m.fanStep {
			status = ui.Selected.Render(" › ")
			val = ui.InputBox("", m.inputBuf, true)
		}
		b.WriteString(fmt.Sprintf("%s %s%s\n",
			status,
			ui.Value.Render(fmt.Sprintf("%d°C  ", t)),
			val))
	}
	b.WriteString("\n" + ui.Dim.Render("Enter to confirm each step. Esc to cancel."))
	return b.String()
}

func (m Model) viewCustomProgress() string {
	var b strings.Builder
	b.WriteString(ui.Label.Render("Enter TEMP/SPEED pairs. Blank Enter or Ctrl+D to finish.") + "\n\n")

	for _, p := range m.fanPairs {
		if p.Speed == 0 {
			continue
		}
		b.WriteString(ui.Ok.Render(" ✓ ") + " " +
			ui.Value.Render(fmt.Sprintf("%d°C  →  %d%%", p.Temp, p.Speed)) + "\n")
	}

	// Active row.
	if m.fanCustomStage == stageTemp {
		b.WriteString(ui.Selected.Render(" › ") + " " +
			ui.InputBox("temp °C", m.inputBuf, true) + "\n")
	} else {
		partial := m.fanPairs[len(m.fanPairs)-1]
		b.WriteString(ui.Selected.Render(" › ") + " " +
			ui.Value.Render(fmt.Sprintf("%d°C  →  ", partial.Temp)) +
			ui.InputBox("speed%", m.inputBuf, true) + "\n")
	}
	b.WriteString("\n" + ui.Dim.Render(fmt.Sprintf("%d pair(s) so far", pairCount(m.fanPairs))))
	return b.String()
}

func pairCount(p []fan.Threshold) int {
	n := 0
	for _, x := range p {
		if x.Speed > 0 {
			n++
		}
	}
	return n
}

// ---- rendering: units ---------------------------------------------------

func (m Model) viewUnits() string {
	var b strings.Builder
	b.WriteString(ui.Label.Render("Temperature display:") + "\n\n")
	b.WriteString(radio(m.unitsChoice == config.TempCelsius, "1. Celsius (°C)") + "\n")
	b.WriteString(radio(m.unitsChoice == config.TempFahrenheit, "2. Fahrenheit (°F)") + "\n\n")
	b.WriteString(ui.Dim.Render("Enter to save. Esc to cancel."))
	return b.String()
}

func radio(on bool, label string) string {
	dot := "○"
	if on {
		dot = ui.Ok.Render("●")
	}
	return "  " + dot + " " + ui.Value.Render(label)
}

// ---- rendering: sys info ------------------------------------------------

func (m Model) viewSysTemps() string {
	zones := sysinfo.ThermalZones()
	if len(zones) == 0 {
		return ui.Critical.Render("no thermal zones readable")
	}
	sort.Slice(zones, func(i, j int) bool { return zones[i].Name < zones[j].Name })
	var b strings.Builder
	for _, z := range zones {
		disp := m.units.ToDisplay(z.TempC)
		color := ui.TempColor(z.TempC)
		val := lipgloss.NewStyle().Foreground(color).Bold(true).Render(
			fmt.Sprintf("%5.1f%s", disp, m.units.Label()))
		b.WriteString(ui.Label.Render(pad(z.Name, 14)) + val + "  " +
			ui.Bar(z.TempC, color) + "\n")
	}
	return b.String()
}

func (m Model) viewSysCPU() string {
	loads, err := sysinfo.CPUUsage(500 * time.Millisecond)
	if err != nil {
		return ui.Critical.Render(err.Error())
	}
	sort.Slice(loads, func(i, j int) bool { return loads[i].Name < loads[j].Name })
	var b strings.Builder
	for _, l := range loads {
		b.WriteString(ui.Label.Render(pad(l.Name, 8)) +
			ui.Bar(float64(l.Percent), loadColor(l.Percent)) + "  " +
			ui.Value.Render(fmt.Sprintf("%3d%%", l.Percent)) + "\n")
	}
	return b.String()
}

func (m Model) viewSysStorage() string {
	mounts, err := sysinfo.ListMounts()
	if err != nil {
		return ui.Critical.Render(err.Error())
	}
	if len(mounts) == 0 {
		return ui.Dim.Render("no real filesystems mounted")
	}
	var b strings.Builder
	for _, mnt := range mounts {
		pct := 0.0
		if mnt.TotalKB > 0 {
			pct = 100.0 * float64(mnt.UsedKB) / float64(mnt.TotalKB)
		}
		color := ui.ColDarkRed
		if pct >= 60 {
			color = ui.ColRed
		}
		if pct >= 90 {
			color = ui.ColNeonRed
		}
		b.WriteString(ui.Value.Render(mnt.MountPoint) + "  " +
			ui.Dim.Render("("+mnt.FSType+")") + "\n")
		b.WriteString("  " + ui.Bar(pct, color) + "  " +
			ui.Value.Render(fmt.Sprintf("%s of %s used (%.0f%%)",
				sysinfo.HumanSize(mnt.UsedKB), sysinfo.HumanSize(mnt.TotalKB), pct)) + "\n\n")
	}
	return b.String()
}

func (m Model) viewSysRAM() string {
	mem, err := sysinfo.ReadMem()
	if err != nil {
		return ui.Critical.Render(err.Error())
	}
	pct := 0.0
	if mem.TotalKB > 0 {
		pct = 100.0 * float64(mem.UsedKB) / float64(mem.TotalKB)
	}
	color := ui.ColDarkRed
	if pct >= 60 {
		color = ui.ColRed
	}
	if pct >= 85 {
		color = ui.ColNeonRed
	}
	var b strings.Builder
	b.WriteString(ui.Label.Render("Total    ") + ui.Value.Render(sysinfo.HumanSize(mem.TotalKB)) + "\n")
	b.WriteString(ui.Label.Render("Used     ") + ui.Value.Render(sysinfo.HumanSize(mem.UsedKB)) + "\n")
	b.WriteString(ui.Label.Render("Available") + ui.Value.Render(sysinfo.HumanSize(mem.AvailableKB)) + "\n\n")
	b.WriteString(ui.Bar(pct, color) + "  " + ui.Value.Render(fmt.Sprintf("%.0f%% used", pct)))
	return b.String()
}

func (m Model) viewSysIP() string {
	addrs := sysinfo.LocalIPs()
	if len(addrs) == 0 {
		return ui.Critical.Render("no non-loopback IPv4 interfaces up")
	}
	var b strings.Builder
	for _, a := range addrs {
		b.WriteString(ui.Label.Render(pad(a.Iface, 10)) + ui.Value.Render(a.IP) + "\n")
	}
	return b.String()
}

func (m Model) viewSysFan() string {
	var b strings.Builder
	if m.fanSpeed >= 0 {
		b.WriteString(ui.Value.Render(fmt.Sprintf("Fan speed: %d%%", m.fanSpeed)) + "\n")
		b.WriteString(ui.Bar(float64(m.fanSpeed), ui.FanColor(m.fanSpeed)) + "\n\n")
	} else {
		b.WriteString(ui.Critical.Render("fan speed unavailable (i2cget missing?)") + "\n\n")
	}
	b.WriteString(ui.Label.Render("Current config:") + " " + ui.Value.Render(fanSummary(m.fanCfg)))
	return b.String()
}

func fanSummary(c fan.Config) string {
	switch c.Mode {
	case fan.ModeAlwaysOn:
		return fmt.Sprintf("always on @ %d%%", c.AlwaysSpeed)
	case fan.ModePreset:
		return "preset " + curveSummary(c.Curve)
	case fan.ModeCustom:
		return "custom " + curveSummary(c.Curve)
	}
	return "unset"
}

// ---- rendering: confirm -------------------------------------------------

func (m Model) viewConfirm() string {
	msg := ""
	switch m.awaiting {
	case pendIR:
		msg = "Launch the Argon IR configuration flow?\n\nThis will suspend vanadinite and drop into the original\ninteractive IR setup script."
	case pendUPS:
		msg = "Launch the Argon Industria UPS configuration?\n\nThis will suspend vanadinite and drop into the original\ninteractive UPS setup script."
	case pendDAC:
		msg = "Launch the BLSTR DAC configuration (v3/v5 only)?\n\nThis will suspend vanadinite and drop into the original\ninteractive DAC setup script."
	case pendUninstall:
		msg = ui.Critical.Render("⚠  This will UNINSTALL the argon software stack.") +
			"\n\nvanadinite will remain installed, but argononed will be removed."
	case pendDashboard:
		msg = "Launch the argon40 Python dashboard?\n\nThis will suspend vanadinite until the dashboard exits."
	}
	return msg + "\n\n" + ui.Selected.Render(" Y ") + " confirm    " +
		ui.Value.Render(" N ") + " cancel"
}

// ---- misc ---------------------------------------------------------------

func loadColor(pct int) lipgloss.Color {
	switch {
	case pct >= 85:
		return ui.ColNeonRed
	case pct >= 60:
		return ui.ColRed
	default:
		return ui.ColDarkRed
	}
}

func pad(s string, n int) string {
	w := lipgloss.Width(s)
	if w >= n {
		return s
	}
	return s + strings.Repeat(" ", n-w)
}
