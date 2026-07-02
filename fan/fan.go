package fan

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

const (
	ConfPath    = "/etc/argononed.conf"
	HDDConfPath = "/etc/argononed-hdd.conf"
	ServiceName = "argononed.service"
	MinSpeed    = 30
	MaxSpeed    = 100
)

// Mode is the fan-config layout written to argononed.conf.
type Mode int

const (
	ModeAlwaysOn Mode = iota
	ModePreset        // fixed temp thresholds (55/60/65 °C or HDD 30/35/40 °C)
	ModeCustom        // arbitrary temp/speed pairs
)

// Config is a parsed /etc/argononed.conf.
//
// argononed uses `TEMP=SPEED` lines. The sentinel `1=SPEED` means "always on
// at SPEED%"; any other TEMP=SPEED is a curve threshold. Vanadinite writes
// the same format so `argononed.py` and `argonone-config` remain compatible.
type Config struct {
	Mode        Mode
	AlwaysSpeed int
	Curve       []Threshold
}

// Threshold is a single temp/speed pair on the fan curve.
type Threshold struct {
	Temp  int // °C
	Speed int // 30–100
}

// LoadConfig reads and parses ConfPath. A missing file returns a default.
func LoadConfig() (Config, error) {
	return loadFile(ConfPath)
}

func loadFile(path string) (Config, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Config{Mode: ModeAlwaysOn, AlwaysSpeed: 50}, nil
		}
		return Config{}, err
	}
	defer f.Close()
	return parseConfig(f)
}

func parseConfig(r io.Reader) (Config, error) {
	cfg := Config{}
	scan := bufio.NewScanner(r)
	for scan.Scan() {
		line := strings.TrimSpace(scan.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		temp, err := strconv.Atoi(strings.TrimSpace(k))
		if err != nil {
			continue
		}
		speed, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			continue
		}
		if temp == 1 {
			cfg.Mode = ModeAlwaysOn
			cfg.AlwaysSpeed = clampSpeed(speed)
			continue
		}
		cfg.Curve = append(cfg.Curve, Threshold{Temp: temp, Speed: clampSpeed(speed)})
	}
	if err := scan.Err(); err != nil {
		return cfg, err
	}
	if len(cfg.Curve) > 0 {
		sort.Slice(cfg.Curve, func(i, j int) bool { return cfg.Curve[i].Temp < cfg.Curve[j].Temp })
		if cfg.Mode != ModeAlwaysOn {
			cfg.Mode = ModeCustom
			if isPreset(cfg.Curve) {
				cfg.Mode = ModePreset
			}
		}
	}
	if cfg.Mode == ModeAlwaysOn && cfg.AlwaysSpeed == 0 {
		cfg.AlwaysSpeed = 50
	}
	return cfg, nil
}

// isPreset returns true when the curve matches the shipped preset template
// (55/60/65 °C for CPU mode). Used to color the mode label accurately.
func isPreset(c []Threshold) bool {
	if len(c) != 3 {
		return false
	}
	return c[0].Temp == 55 && c[1].Temp == 60 && c[2].Temp == 65
}

func clampSpeed(n int) int {
	if n < 0 {
		return 0
	}
	if n > MaxSpeed {
		return MaxSpeed
	}
	return n
}

// InRange reports whether n is a valid fan speed (30–100).
func InRange(n int) bool { return n >= MinSpeed && n <= MaxSpeed }

// Render produces the text body of /etc/argononed.conf.
func (c Config) Render() string {
	var b strings.Builder
	b.WriteString("#\n# Argon Fan Speed Configuration (managed by vanadinite)\n#\n# Min Temp=Fan Speed\n")
	switch c.Mode {
	case ModeAlwaysOn:
		fmt.Fprintf(&b, "1=%d\n", clampSpeed(c.AlwaysSpeed))
	case ModePreset, ModeCustom:
		curve := append([]Threshold(nil), c.Curve...)
		sort.Slice(curve, func(i, j int) bool { return curve[i].Temp < curve[j].Temp })
		for _, p := range curve {
			fmt.Fprintf(&b, "%d=%d\n", p.Temp, clampSpeed(p.Speed))
		}
	}
	return b.String()
}

// SaveWithSudo pipes the rendered config into `sudo tee ConfPath`.
func SaveWithSudo(c Config) error {
	cmd := exec.Command("sudo", "tee", ConfPath)
	cmd.Stdin = strings.NewReader(c.Render())
	cmd.Stdout = io.Discard
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// RestartDaemon restarts argononed.service.
func RestartDaemon() error {
	return exec.Command("sudo", "systemctl", "restart", ServiceName).Run()
}

// ComputeSpeed returns the fan duty cycle the daemon *should* currently be
// driving, given the loaded config and the current CPU temperature.
//
// The Argon ONE fan controller's speed register (0x1a on bus 1) is
// write-only — `i2cget` on it always returns 0x00. So instead of reading
// back, we replay the daemon's own logic: always-on returns AlwaysSpeed,
// curves pick the highest threshold whose temp is ≤ current temp.
func ComputeSpeed(c Config, tempC float64) int {
	switch c.Mode {
	case ModeAlwaysOn:
		return c.AlwaysSpeed
	case ModePreset, ModeCustom:
		speed := 0
		for _, p := range c.Curve {
			if float64(p.Temp) <= tempC {
				speed = p.Speed
			}
		}
		return speed
	}
	return 0
}

// PresetTemps returns the shipped 3-point temp template for CPU mode.
func PresetTemps() []int { return []int{55, 60, 65} }
