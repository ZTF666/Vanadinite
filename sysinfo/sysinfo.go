// Package sysinfo reimplements the argon-status.sh readouts in Go.
package sysinfo

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// CPUUsage returns per-core % over a `sample` interval.
func CPUUsage(sample time.Duration) ([]CoreLoad, error) {
	a, err := readCPUStat()
	if err != nil {
		return nil, err
	}
	time.Sleep(sample)
	b, err := readCPUStat()
	if err != nil {
		return nil, err
	}
	out := make([]CoreLoad, 0, len(a))
	for name, ta := range a {
		if name == "cpu" {
			continue
		}
		tb, ok := b[name]
		if !ok {
			continue
		}
		total := tb.total - ta.total
		idle := tb.idle - ta.idle
		pct := 0
		if total > 0 {
			pct = int(100 * (total - idle) / total)
		}
		out = append(out, CoreLoad{Name: name, Percent: pct})
	}
	return out, nil
}

// CoreLoad is a single CPU core's load percentage.
type CoreLoad struct {
	Name    string
	Percent int
}

type cpuTicks struct{ total, idle uint64 }

func readCPUStat() (map[string]cpuTicks, error) {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]cpuTicks{}
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		line := scan.Text()
		if !strings.HasPrefix(line, "cpu") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		var total, idle uint64
		for i, v := range fields[1:] {
			n, err := strconv.ParseUint(v, 10, 64)
			if err != nil {
				continue
			}
			total += n
			if i == 3 { // idle column
				idle = n
			}
		}
		out[fields[0]] = cpuTicks{total: total, idle: idle}
	}
	return out, nil
}

// MemInfo is the parsed /proc/meminfo output in MiB.
type MemInfo struct {
	TotalKB     uint64
	AvailableKB uint64
	UsedKB      uint64
}

// ReadMem reads /proc/meminfo.
func ReadMem() (MemInfo, error) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return MemInfo{}, err
	}
	defer f.Close()
	m := MemInfo{}
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		line := scan.Text()
		k, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			continue
		}
		n, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			continue
		}
		switch k {
		case "MemTotal":
			m.TotalKB = n
		case "MemAvailable":
			m.AvailableKB = n
		}
	}
	m.UsedKB = m.TotalKB - m.AvailableKB
	return m, nil
}

// Mount is a single filesystem mount with usage in KB.
type Mount struct {
	Device     string
	MountPoint string
	FSType     string
	TotalKB    uint64
	UsedKB     uint64
	AvailKB    uint64
}

// ListMounts returns all "real" mounts (skips tmpfs, proc, sys, cgroup, etc).
func ListMounts() ([]Mount, error) {
	f, err := os.Open("/proc/mounts")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	skip := map[string]bool{
		"tmpfs": true, "devtmpfs": true, "proc": true, "sysfs": true,
		"cgroup": true, "cgroup2": true, "devpts": true, "securityfs": true,
		"debugfs": true, "tracefs": true, "pstore": true, "bpf": true,
		"mqueue": true, "hugetlbfs": true, "configfs": true, "fusectl": true,
		"squashfs": true, "overlay": true, "autofs": true,
	}
	var out []Mount
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		fields := strings.Fields(scan.Text())
		if len(fields) < 3 {
			continue
		}
		dev, mnt, fsType := fields[0], fields[1], fields[2]
		if skip[fsType] {
			continue
		}
		if !strings.HasPrefix(dev, "/") {
			continue
		}
		var st syscall.Statfs_t
		if err := syscall.Statfs(mnt, &st); err != nil {
			continue
		}
		bs := uint64(st.Bsize) / 1024
		total := st.Blocks * bs
		avail := st.Bavail * bs
		used := (st.Blocks - st.Bfree) * bs
		out = append(out, Mount{
			Device: dev, MountPoint: mnt, FSType: fsType,
			TotalKB: total, UsedKB: used, AvailKB: avail,
		})
	}
	return out, nil
}

// LocalIPs returns non-loopback IPv4 addresses per interface.
func LocalIPs() []NetAddr {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []NetAddr
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			v4 := ipn.IP.To4()
			if v4 == nil {
				continue
			}
			out = append(out, NetAddr{Iface: iface.Name, IP: v4.String()})
		}
	}
	return out
}

// NetAddr is one interface/IP pair.
type NetAddr struct{ Iface, IP string }

// HumanSize formats a KB count as "12.3 GB" etc.
func HumanSize(kb uint64) string {
	f := float64(kb)
	units := []string{"KB", "MB", "GB", "TB"}
	for _, u := range units {
		if f < 1024 {
			return fmt.Sprintf("%.1f %s", f, u)
		}
		f /= 1024
	}
	return fmt.Sprintf("%.1f PB", f)
}

// ThermalZones reads all /sys/class/thermal/thermal_zone*/temp readings.
type ThermalZone struct {
	Name string
	TempC float64
}

func ThermalZones() []ThermalZone {
	f, err := os.Open("/sys/class/thermal")
	if err != nil {
		return nil
	}
	defer f.Close()
	names, err := f.Readdirnames(-1)
	if err != nil {
		return nil
	}
	var out []ThermalZone
	for _, n := range names {
		if !strings.HasPrefix(n, "thermal_zone") {
			continue
		}
		milli, err := os.ReadFile("/sys/class/thermal/" + n + "/temp")
		if err != nil {
			continue
		}
		v, err := strconv.Atoi(strings.TrimSpace(string(milli)))
		if err != nil {
			continue
		}
		typ, _ := os.ReadFile("/sys/class/thermal/" + n + "/type")
		out = append(out, ThermalZone{
			Name:  strings.TrimSpace(string(typ)),
			TempC: float64(v) / 1000.0,
		})
	}
	return out
}

// PrimaryTempC returns thermal_zone0 temperature.
func PrimaryTempC() (float64, error) {
	data, err := os.ReadFile("/sys/class/thermal/thermal_zone0/temp")
	if err != nil {
		return 0, err
	}
	v, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, err
	}
	return float64(v) / 1000.0, nil
}

// DaemonActive reports systemctl is-active status for the given unit.
func DaemonActive(unit string) bool {
	out, _ := exec.Command("systemctl", "is-active", unit).Output()
	return strings.TrimSpace(string(out)) == "active"
}
