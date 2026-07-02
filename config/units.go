// Package config reads and writes /etc/argonunits.conf.
//
// The argonone tooling shares a single unit-preferences file:
//
//	#
//	# Argon Unit Configuration
//	#
//	temperature=C
package config

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

const UnitsPath = "/etc/argonunits.conf"

// TempUnit is either "C" or "F".
type TempUnit string

const (
	TempCelsius    TempUnit = "C"
	TempFahrenheit TempUnit = "F"
)

// Units is the current display preferences.
type Units struct {
	Temperature TempUnit
}

// LoadUnits reads UnitsPath. Missing file → Celsius default.
func LoadUnits() Units {
	f, err := os.Open(UnitsPath)
	if err != nil {
		return Units{Temperature: TempCelsius}
	}
	defer f.Close()
	u := Units{Temperature: TempCelsius}
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		line := strings.TrimSpace(scan.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(k), "temperature") {
			t := TempUnit(strings.ToUpper(strings.TrimSpace(v)))
			if t == TempFahrenheit {
				u.Temperature = TempFahrenheit
			}
		}
	}
	return u
}

// SaveUnitsWithSudo writes UnitsPath via `sudo tee`.
func SaveUnitsWithSudo(u Units) error {
	body := fmt.Sprintf("#\n# Argon Unit Configuration (managed by vanadinite)\n#\ntemperature=%s\n", u.Temperature)
	cmd := exec.Command("sudo", "tee", UnitsPath)
	cmd.Stdin = strings.NewReader(body)
	cmd.Stdout = io.Discard
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// ToDisplay converts a celsius reading to the current unit.
func (u Units) ToDisplay(celsius float64) float64 {
	if u.Temperature == TempFahrenheit {
		return celsius*9.0/5.0 + 32.0
	}
	return celsius
}

// Label returns "°C" or "°F".
func (u Units) Label() string {
	if u.Temperature == TempFahrenheit {
		return "°F"
	}
	return "°C"
}
