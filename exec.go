package main

import (
	"fmt"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"
)

// runScript releases the alt screen and runs the given argon script inline.
// Shell scripts run under bash; .py files run under python3 (both via sudo).
func runScript(path, name string) tea.Cmd {
	if path == "" {
		return nil
	}
	var c *exec.Cmd
	if isPython(path) {
		c = exec.Command("sudo", "python3", path)
	} else {
		c = exec.Command("sudo", "bash", path)
	}
	return tea.ExecProcess(c, func(err error) tea.Msg {
		if err != nil {
			return execDoneMsg{err: fmt.Errorf("%s: %w", name, err)}
		}
		return execDoneMsg{}
	})
}
