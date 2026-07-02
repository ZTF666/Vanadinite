package main

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/ztf/vanadinite/config"
	"github.com/ztf/vanadinite/fan"
	"github.com/ztf/vanadinite/system"
	"github.com/ztf/vanadinite/ui"
)

const pollInterval = 2 * time.Second

// Screen identifies the currently active view.
type Screen int

const (
	ScrMain Screen = iota
	ScrFanMenu
	ScrFanAlways
	ScrFanPreset
	ScrFanCustom
	ScrUnits
	ScrSysInfoMenu
	ScrSysTemps
	ScrSysCPU
	ScrSysStorage
	ScrSysRAM
	ScrSysIP
	ScrSysFan
	ScrConfirm // generic confirmation prompt
)

// pending is a queued action fired when a confirm-screen returns Yes.
type pending int

const (
	pendNone pending = iota
	pendIR
	pendUPS
	pendDAC
	pendUninstall
	pendDashboard
)

type Model struct {
	width, height int

	identity system.Identity
	snap     system.Snapshot
	fanSpeed int
	daemonOK bool
	units    config.Units
	logo     string // pre-rendered half-block art of logo.png

	stack     []Screen
	menuIdx   int // main menu cursor
	fanIdx    int // fan submenu cursor
	sysIdx    int // sysinfo submenu cursor
	cursor    int // generic list cursor for the current screen

	// fan editor scratch state
	fanCfg          fan.Config
	inputBuf        string           // digit accumulator for numeric prompts
	fanStep         int              // step index inside preset/custom flows
	fanPairs        []fan.Threshold  // accumulated pairs in custom mode
	fanCustomStage  customStage      // temp vs speed sub-step
	fanPresetTemps  []int            // temps being walked in preset mode

	// units scratch
	unitsChoice config.TempUnit

	// pending action awaiting confirm
	awaiting pending

	statusMsg     string
	statusStyle   lipgloss.Style
	statusExpires time.Time
}

type customStage int

const (
	stageTemp customStage = iota
	stageSpeed
)

// ---- messages -----------------------------------------------------------
type (
	tickMsg     time.Time
	snapMsg     system.Snapshot
	daemonMsg   bool
	identityMsg system.Identity
	saveDoneMsg struct{ err error }
	execDoneMsg struct{ err error }
)

// ---- lifecycle ----------------------------------------------------------

func NewModel() Model {
	cfg, _ := fan.LoadConfig()
	id := system.ReadIdentity()
	units := config.LoadUnits()
	snap := system.ReadSnapshot()
	return Model{
		identity:    id,
		snap:        snap,
		fanSpeed:    fan.ComputeSpeed(cfg, snap.TempC),
		daemonOK:    system.DaemonActive(),
		units:       units,
		unitsChoice: units.Temperature,
		fanCfg:      cfg,
		stack:       []Screen{ScrMain},
		logo:        ui.RenderLogo(logoPNG, 40),
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(tickCmd(), pollOnce())
}

func tickCmd() tea.Cmd {
	return tea.Tick(pollInterval, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func pollOnce() tea.Cmd {
	return tea.Batch(
		func() tea.Msg { return snapMsg(system.ReadSnapshot()) },
		func() tea.Msg { return daemonMsg(system.DaemonActive()) },
	)
}

// ---- stack helpers ------------------------------------------------------

func (m *Model) push(s Screen) {
	m.stack = append(m.stack, s)
	m.cursor = 0
	m.inputBuf = ""
}

func (m *Model) pop() {
	if len(m.stack) > 1 {
		m.stack = m.stack[:len(m.stack)-1]
	}
	m.cursor = 0
	m.inputBuf = ""
}

func (m Model) current() Screen {
	return m.stack[len(m.stack)-1]
}

// ---- update -------------------------------------------------------------

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tickMsg:
		return m, tea.Batch(tickCmd(), pollOnce())
	case snapMsg:
		m.snap = system.Snapshot(msg)
		m.fanSpeed = fan.ComputeSpeed(m.fanCfg, m.snap.TempC)
	case daemonMsg:
		m.daemonOK = bool(msg)
	case identityMsg:
		m.identity = system.Identity(msg)
	case saveDoneMsg:
		if msg.err != nil {
			m.setStatus("✗ "+msg.err.Error(), 5*time.Second, ui.Critical)
		} else {
			m.setStatus("✓ saved & daemon restarted", 3*time.Second, ui.Ok)
			cfg, _ := fan.LoadConfig()
			m.fanCfg = cfg
			m.units = config.LoadUnits()
			m.fanSpeed = fan.ComputeSpeed(m.fanCfg, m.snap.TempC)
		}
	case execDoneMsg:
		if msg.err != nil {
			m.setStatus("✗ "+msg.err.Error(), 5*time.Second, ui.Critical)
		}
		// Refresh derived state after external script returns.
		cfg, _ := fan.LoadConfig()
		m.fanCfg = cfg
		m.units = config.LoadUnits()
		m.fanSpeed = fan.ComputeSpeed(m.fanCfg, m.snap.TempC)
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m *Model) setStatus(msg string, d time.Duration, style lipgloss.Style) {
	m.statusMsg = msg
	m.statusStyle = style
	m.statusExpires = time.Now().Add(d)
}

// ---- key dispatch -------------------------------------------------------

func (m Model) handleKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Global keys first.
	switch k.String() {
	case "ctrl+c":
		return m, tea.Quit
	}

	switch m.current() {
	case ScrMain:
		return m.keyMain(k)
	case ScrFanMenu:
		return m.keyFanMenu(k)
	case ScrFanAlways:
		return m.keyFanAlways(k)
	case ScrFanPreset:
		return m.keyFanPreset(k)
	case ScrFanCustom:
		return m.keyFanCustom(k)
	case ScrUnits:
		return m.keyUnits(k)
	case ScrSysInfoMenu:
		return m.keySysInfo(k)
	case ScrSysTemps, ScrSysCPU, ScrSysStorage, ScrSysRAM, ScrSysIP, ScrSysFan:
		return m.keySysDetail(k)
	case ScrConfirm:
		return m.keyConfirm(k)
	}
	return m, nil
}

// ---- main menu ----------------------------------------------------------

var mainMenuItems = []string{
	"Configure Fan",
	"Configure IR",
	"Argon Industria UPS",
	"Configure BLSTR DAC (v3/v5 only)",
	"Configure Units",
	"System Information",
	"Uninstall",
}

func (m Model) keyMain(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "q":
		return m, tea.Quit
	case "up", "k":
		if m.menuIdx > 0 {
			m.menuIdx--
		}
	case "down", "j":
		if m.menuIdx < len(mainMenuItems)-1 {
			m.menuIdx++
		}
	case "1", "2", "3", "4", "5", "6", "7":
		m.menuIdx = int(k.String()[0]) - '1'
		return m.activateMain()
	case "enter":
		return m.activateMain()
	}
	return m, nil
}

func (m Model) activateMain() (tea.Model, tea.Cmd) {
	switch m.menuIdx {
	case 0: // Fan
		m.push(ScrFanMenu)
	case 1: // IR
		m.awaiting = pendIR
		m.push(ScrConfirm)
	case 2: // UPS
		m.awaiting = pendUPS
		m.push(ScrConfirm)
	case 3: // BLSTR DAC
		m.awaiting = pendDAC
		m.push(ScrConfirm)
	case 4: // Units
		m.unitsChoice = m.units.Temperature
		m.push(ScrUnits)
	case 5: // System Info
		m.push(ScrSysInfoMenu)
	case 6: // Uninstall
		m.awaiting = pendUninstall
		m.push(ScrConfirm)
	}
	return m, nil
}

// ---- confirm screen (used for shell-outs to the original argon scripts) --

func (m Model) keyConfirm(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "y", "Y":
		script, name := scriptForPending(m.awaiting)
		m.awaiting = pendNone
		m.pop()
		return m, runScript(script, name)
	case "n", "N", "esc", "q":
		m.awaiting = pendNone
		m.pop()
	}
	return m, nil
}

func scriptForPending(p pending) (path, name string) {
	switch p {
	case pendIR:
		return "/etc/argon/argonone-ir", "Argon IR configuration"
	case pendUPS:
		return "/etc/argon/argonone-upsconfig.sh", "Argon Industria UPS"
	case pendDAC:
		return "/etc/argon/argon-blstrdac.sh", "BLSTR DAC configuration"
	case pendUninstall:
		return "/etc/argon/argon-uninstall.sh", "Argon uninstall"
	case pendDashboard:
		return "/etc/argon/argondashboard.py", "Argon dashboard"
	}
	return "", ""
}

// ---- fan menu -----------------------------------------------------------

var fanMenuItems = []string{
	"Always on (fixed speed)",
	"Adjust to temperatures (55°C, 60°C, 65°C)",
	"Customize temperature cut-offs",
	"Back",
}

func (m Model) keyFanMenu(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "esc", "q", "b":
		m.pop()
	case "up", "k":
		if m.fanIdx > 0 {
			m.fanIdx--
		}
	case "down", "j":
		if m.fanIdx < len(fanMenuItems)-1 {
			m.fanIdx++
		}
	case "1", "2", "3":
		m.fanIdx = int(k.String()[0]) - '1'
		return m.activateFan()
	case "0":
		m.pop()
	case "enter":
		return m.activateFan()
	}
	return m, nil
}

func (m Model) activateFan() (tea.Model, tea.Cmd) {
	switch m.fanIdx {
	case 0:
		m.inputBuf = ""
		m.push(ScrFanAlways)
	case 1:
		m.fanStep = 0
		m.fanPresetTemps = fan.PresetTemps()
		m.fanPairs = nil
		m.inputBuf = ""
		m.push(ScrFanPreset)
	case 2:
		m.fanStep = 0
		m.fanPairs = nil
		m.fanCustomStage = stageTemp
		m.inputBuf = ""
		m.push(ScrFanCustom)
	case 3:
		m.pop()
	}
	return m, nil
}

// ---- fan: always on -----------------------------------------------------

func (m Model) keyFanAlways(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "esc", "q":
		m.pop()
	case "backspace":
		if len(m.inputBuf) > 0 {
			m.inputBuf = m.inputBuf[:len(m.inputBuf)-1]
		}
	case "enter":
		n, ok := parseInt(m.inputBuf)
		if !ok || !fan.InRange(n) {
			m.setStatus("speed must be 30–100", 3*time.Second, ui.Critical)
			return m, nil
		}
		cfg := fan.Config{Mode: fan.ModeAlwaysOn, AlwaysSpeed: n}
		m.pop()
		return m, applyCfg(cfg)
	default:
		if len(k.String()) == 1 && isDigit(k.String()[0]) && len(m.inputBuf) < 3 {
			m.inputBuf += k.String()
		}
	}
	return m, nil
}

// ---- fan: preset (55/60/65) --------------------------------------------

func (m Model) keyFanPreset(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "esc", "q":
		m.pop()
	case "backspace":
		if len(m.inputBuf) > 0 {
			m.inputBuf = m.inputBuf[:len(m.inputBuf)-1]
		}
	case "enter":
		n, ok := parseInt(m.inputBuf)
		if !ok || !fan.InRange(n) {
			m.setStatus("speed must be 30–100", 3*time.Second, ui.Critical)
			return m, nil
		}
		temp := m.fanPresetTemps[m.fanStep]
		m.fanPairs = append(m.fanPairs, fan.Threshold{Temp: temp, Speed: n})
		m.fanStep++
		m.inputBuf = ""
		if m.fanStep >= len(m.fanPresetTemps) {
			cfg := fan.Config{Mode: fan.ModePreset, Curve: m.fanPairs}
			m.pop()
			return m, applyCfg(cfg)
		}
	default:
		if len(k.String()) == 1 && isDigit(k.String()[0]) && len(m.inputBuf) < 3 {
			m.inputBuf += k.String()
		}
	}
	return m, nil
}

// ---- fan: custom --------------------------------------------------------

func (m Model) keyFanCustom(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "esc":
		m.pop()
	case "backspace":
		if len(m.inputBuf) > 0 {
			m.inputBuf = m.inputBuf[:len(m.inputBuf)-1]
		}
	case "ctrl+d":
		// Finish custom entry.
		return m.finishCustom()
	case "enter":
		if m.inputBuf == "" {
			// Blank submit → finish (matches shell script behaviour).
			return m.finishCustom()
		}
		n, ok := parseInt(m.inputBuf)
		if !ok {
			m.setStatus("enter a number", 3*time.Second, ui.Critical)
			return m, nil
		}
		if m.fanCustomStage == stageTemp {
			if n < 20 || n > 100 {
				m.setStatus("temp must be 20–100", 3*time.Second, ui.Critical)
				return m, nil
			}
			m.fanPairs = append(m.fanPairs, fan.Threshold{Temp: n})
			m.fanCustomStage = stageSpeed
			m.inputBuf = ""
		} else {
			if !fan.InRange(n) {
				m.setStatus("speed must be 30–100", 3*time.Second, ui.Critical)
				return m, nil
			}
			m.fanPairs[len(m.fanPairs)-1].Speed = n
			m.fanStep++
			m.fanCustomStage = stageTemp
			m.inputBuf = ""
		}
	default:
		if len(k.String()) == 1 && isDigit(k.String()[0]) && len(m.inputBuf) < 3 {
			m.inputBuf += k.String()
		}
	}
	return m, nil
}

func (m Model) finishCustom() (tea.Model, tea.Cmd) {
	// Drop any half-entered pair (temp without speed).
	pairs := m.fanPairs
	if m.fanCustomStage == stageSpeed && len(pairs) > 0 {
		pairs = pairs[:len(pairs)-1]
	}
	if len(pairs) == 0 {
		m.setStatus("cancelled — no pairs entered", 3*time.Second, ui.Hint)
		m.pop()
		return m, nil
	}
	cfg := fan.Config{Mode: fan.ModeCustom, Curve: pairs}
	m.pop()
	return m, applyCfg(cfg)
}

// ---- units --------------------------------------------------------------

func (m Model) keyUnits(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "esc", "q", "b":
		m.pop()
	case "1", "c", "C":
		m.unitsChoice = config.TempCelsius
	case "2", "f", "F":
		m.unitsChoice = config.TempFahrenheit
	case "enter":
		u := config.Units{Temperature: m.unitsChoice}
		m.pop()
		return m, applyUnits(u)
	}
	return m, nil
}

// ---- sysinfo ------------------------------------------------------------

var sysMenuItems = []string{
	"Temperatures",
	"CPU Utilization",
	"Storage Capacity",
	"RAM",
	"IP Address",
	"Fan Speed",
	"Dashboard (argon40 python)",
	"Back",
}

func (m Model) keySysInfo(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "esc", "q", "b":
		m.pop()
	case "up", "k":
		if m.sysIdx > 0 {
			m.sysIdx--
		}
	case "down", "j":
		if m.sysIdx < len(sysMenuItems)-1 {
			m.sysIdx++
		}
	case "1", "2", "3", "4", "5", "6", "7":
		m.sysIdx = int(k.String()[0]) - '1'
		return m.activateSys()
	case "0":
		m.pop()
	case "enter":
		return m.activateSys()
	}
	return m, nil
}

func (m Model) activateSys() (tea.Model, tea.Cmd) {
	switch m.sysIdx {
	case 0:
		m.push(ScrSysTemps)
	case 1:
		m.push(ScrSysCPU)
	case 2:
		m.push(ScrSysStorage)
	case 3:
		m.push(ScrSysRAM)
	case 4:
		m.push(ScrSysIP)
	case 5:
		m.push(ScrSysFan)
	case 6:
		m.awaiting = pendDashboard
		m.push(ScrConfirm)
	case 7:
		m.pop()
	}
	return m, nil
}

func (m Model) keySysDetail(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "esc", "q", "b", "enter":
		m.pop()
	}
	return m, nil
}

// ---- commands -----------------------------------------------------------

// applyCfg is a plain command builder — callers must m.pop() themselves so
// the stack change actually propagates.
func applyCfg(cfg fan.Config) tea.Cmd {
	return func() tea.Msg {
		if err := fan.SaveWithSudo(cfg); err != nil {
			return saveDoneMsg{err: fmt.Errorf("write conf: %w", err)}
		}
		if err := fan.RestartDaemon(); err != nil {
			return saveDoneMsg{err: fmt.Errorf("restart daemon: %w", err)}
		}
		return saveDoneMsg{}
	}
}

func applyUnits(u config.Units) tea.Cmd {
	return func() tea.Msg {
		if err := config.SaveUnitsWithSudo(u); err != nil {
			return saveDoneMsg{err: fmt.Errorf("write units: %w", err)}
		}
		_ = fan.RestartDaemon()
		return saveDoneMsg{}
	}
}

// ---- helpers ------------------------------------------------------------

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

func parseInt(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
	}
	return n, true
}

func isPython(path string) bool {
	return len(path) >= 3 && path[len(path)-3:] == ".py"
}
