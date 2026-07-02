package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ztf/vanadinite/fan"
)

func main() {
	fanSpeed := flag.Int("fan-speed", -1, "headless: set always-on fan speed (30-100) and exit")
	flag.Parse()

	if *fanSpeed >= 0 {
		if err := headlessSetSpeed(*fanSpeed); err != nil {
			fmt.Fprintln(os.Stderr, "vanadinite:", err)
			os.Exit(1)
		}
		return
	}

	p := tea.NewProgram(NewModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "vanadinite:", err)
		os.Exit(1)
	}
}

func headlessSetSpeed(pct int) error {
	if pct < fan.MinSpeed || pct > fan.MaxSpeed {
		return fmt.Errorf("--fan-speed must be %d-%d, got %d", fan.MinSpeed, fan.MaxSpeed, pct)
	}
	cfg := fan.Config{Mode: fan.ModeAlwaysOn, AlwaysSpeed: pct}
	if err := fan.SaveWithSudo(cfg); err != nil {
		return fmt.Errorf("write conf: %w", err)
	}
	if err := fan.RestartDaemon(); err != nil {
		return fmt.Errorf("restart daemon: %w", err)
	}
	fmt.Printf("argonone: always-on %d%%, daemon restarted\n", pct)
	return nil
}
