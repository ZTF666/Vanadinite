// Package system exposes lightweight identity + uptime helpers for the
// persistent left panel.
package system

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Identity is static per-boot data (hostname, Pi model).
type Identity struct {
	Hostname string
	PiModel  string
}

// Snapshot is per-poll live data.
type Snapshot struct {
	TempC  float64
	Uptime time.Duration
	Err    error
}

// ReadIdentity gathers hostname + Pi model.
func ReadIdentity() Identity {
	return Identity{Hostname: readHostname(), PiModel: readPiModel()}
}

// ReadSnapshot gathers CPU temp + uptime.
func ReadSnapshot() Snapshot {
	s := Snapshot{}
	if t, err := readTemp(); err != nil {
		s.Err = err
	} else {
		s.TempC = t
	}
	if u, err := readUptime(); err == nil {
		s.Uptime = u
	}
	return s
}

func readHostname() string {
	h, err := os.Hostname()
	if err != nil {
		return "unknown"
	}
	return h
}

func readPiModel() string {
	f, err := os.Open("/proc/cpuinfo")
	if err != nil {
		return "unknown"
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		line := scan.Text()
		if strings.HasPrefix(line, "Model") {
			if _, v, ok := strings.Cut(line, ":"); ok {
				return strings.TrimSpace(v)
			}
		}
	}
	return "unknown"
}

func readTemp() (float64, error) {
	data, err := os.ReadFile("/sys/class/thermal/thermal_zone0/temp")
	if err != nil {
		return 0, err
	}
	milli, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, fmt.Errorf("parse temp: %w", err)
	}
	return float64(milli) / 1000.0, nil
}

func readUptime() (time.Duration, error) {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0, err
	}
	parts := strings.Fields(string(data))
	if len(parts) == 0 {
		return 0, fmt.Errorf("empty /proc/uptime")
	}
	secs, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return 0, err
	}
	return time.Duration(secs * float64(time.Second)), nil
}

// DaemonActive is a thin wrapper for the argononed service check.
func DaemonActive() bool {
	out, _ := exec.Command("systemctl", "is-active", "argononed.service").Output()
	return strings.TrimSpace(string(out)) == "active"
}

// FormatUptime renders "3d 14h 22m".
func FormatUptime(d time.Duration) string {
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	mins := int(d.Minutes()) % 60
	switch {
	case days > 0:
		return fmt.Sprintf("%dd %dh %dm", days, hours, mins)
	case hours > 0:
		return fmt.Sprintf("%dh %dm", hours, mins)
	default:
		return fmt.Sprintf("%dm", mins)
	}
}
