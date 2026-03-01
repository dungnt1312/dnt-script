package system

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/dungnt/vps-cli/internal/utils"
)

type SystemInfo struct {
	Hostname string
	OS       string
	Kernel   string
	Uptime   string
	CPU      CPUInfo
	Memory   MemoryInfo
	Disk     []DiskInfo
	LoadAvg  string
	Timezone string
}

type CPUInfo struct {
	Model     string
	Cores     int
	Usage     float64
	Frequency string
}

type MemoryInfo struct {
	Total     uint64
	Used      uint64
	Free      uint64
	Available uint64
	UsagePct  float64
}

type DiskInfo struct {
	Mount    string
	Total    uint64
	Used     uint64
	Free     uint64
	UsagePct float64
}

func GetSystemInfo() (*SystemInfo, error) {
	info := &SystemInfo{}

	info.Hostname, _ = os.Hostname()
	info.OS = getOS()
	info.Kernel = getKernel()
	info.Uptime = getUptime()
	info.Timezone = getTimezone()
	info.CPU = getCPUInfo()
	info.Memory = getMemoryInfo()
	info.Disk = getDiskInfo()
	info.LoadAvg = getLoadAverage()

	return info, nil
}

func getOS() string {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return "Unknown"
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			return strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), "\"")
		}
	}

	return "Ubuntu"
}

func getKernel() string {
	result, err := utils.Run("uname", "-r")
	if err != nil {
		return "Unknown"
	}
	return result.Stdout
}

func getUptime() string {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return "Unknown"
	}

	fields := strings.Fields(string(data))
	if len(fields) < 1 {
		return "Unknown"
	}

	seconds, _ := strconv.ParseFloat(fields[0], 64)

	days := int(seconds) / 86400
	hours := (int(seconds) % 86400) / 3600
	mins := (int(seconds) % 3600) / 60

	if days > 0 {
		return fmt.Sprintf("%d days, %d hours, %d mins", days, hours, mins)
	}
	return fmt.Sprintf("%d hours, %d mins", hours, mins)
}

func getTimezone() string {
	if tz, ok := os.LookupEnv("TZ"); ok {
		return tz
	}

	if link, err := os.Readlink("/etc/localtime"); err == nil {
		parts := strings.Split(link, "/")
		if len(parts) > 0 {
			return parts[len(parts)-1]
		}
	}

	return "UTC"
}

func getCPUInfo() CPUInfo {
	info := CPUInfo{
		Cores: runtime.NumCPU(),
	}

	file, err := os.Open("/proc/cpuinfo")
	if err == nil {
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "model name") {
				parts := strings.Split(line, ":")
				if len(parts) > 1 {
					info.Model = strings.TrimSpace(parts[1])
				}
				break
			}
		}
	}

	if data, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "cpu MHz") {
				parts := strings.Split(line, ":")
				if len(parts) > 1 {
					info.Frequency = strings.TrimSpace(parts[1]) + " MHz"
				}
				break
			}
		}
	}

	info.Usage = getCPUUsage()

	return info
}

type cpuStat struct {
	user, nice, system, idle, iowait uint64
}

func getCPUUsage() float64 {
	stat1 := readCPUStat()
	time.Sleep(100 * time.Millisecond)
	stat2 := readCPUStat()

	if stat1 == nil || stat2 == nil {
		return 0
	}

	total1 := stat1.user + stat1.nice + stat1.system + stat1.idle + stat1.iowait
	total2 := stat2.user + stat2.nice + stat2.system + stat2.idle + stat2.iowait

	deltaTotal := total2 - total1
	deltaIdle := stat2.idle - stat1.idle

	if deltaTotal == 0 {
		return 0
	}

	return float64(deltaTotal-deltaIdle) / float64(deltaTotal) * 100
}

func readCPUStat() *cpuStat {
	file, err := os.Open("/proc/stat")
	if err != nil {
		return nil
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return nil
	}

	line := scanner.Text()
	if !strings.HasPrefix(line, "cpu ") {
		return nil
	}

	fields := strings.Fields(line)[1:]
	if len(fields) < 5 {
		return nil
	}

	stat := &cpuStat{}
	stat.user, _ = strconv.ParseUint(fields[0], 10, 64)
	stat.nice, _ = strconv.ParseUint(fields[1], 10, 64)
	stat.system, _ = strconv.ParseUint(fields[2], 10, 64)
	stat.idle, _ = strconv.ParseUint(fields[3], 10, 64)
	stat.iowait, _ = strconv.ParseUint(fields[4], 10, 64)

	return stat
}

func getMemoryInfo() MemoryInfo {
	info := MemoryInfo{}

	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return info
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	memMap := make(map[string]uint64)

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			key := strings.TrimSuffix(parts[0], ":")
			val, _ := strconv.ParseUint(parts[1], 10, 64)
			memMap[key] = val
		}
	}

	info.Total = memMap["MemTotal"]
	info.Free = memMap["MemFree"]
	info.Available = memMap["MemAvailable"]
	info.Used = info.Total - info.Available

	if info.Total > 0 {
		info.UsagePct = float64(info.Used) / float64(info.Total) * 100
	}

	return info
}

func getDiskInfo() []DiskInfo {
	var disks []DiskInfo

	result, err := utils.Run("df", "-BM", "--output=source,target,size,used,avail")
	if err != nil {
		return disks
	}

	lines := strings.Split(result.Stdout, "\n")
	for i, line := range lines {
		if i == 0 {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}

		mount := fields[1]
		if !strings.HasPrefix(mount, "/") || strings.HasPrefix(mount, "/snap") {
			continue
		}

		total := parseSizeMB(fields[2])
		used := parseSizeMB(fields[3])
		free := parseSizeMB(fields[4])

		var usagePct float64
		if total > 0 {
			usagePct = float64(used) / float64(total) * 100
		}

		disks = append(disks, DiskInfo{
			Mount:    mount,
			Total:    total,
			Used:     used,
			Free:     free,
			UsagePct: usagePct,
		})
	}

	return disks
}

func parseSizeMB(s string) uint64 {
	s = strings.TrimSuffix(s, "M")
	val, _ := strconv.ParseUint(s, 10, 64)
	return val
}

func getLoadAverage() string {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return "Unknown"
	}

	fields := strings.Fields(string(data))
	if len(fields) >= 3 {
		return fmt.Sprintf("%s, %s, %s", fields[0], fields[1], fields[2])
	}

	return "Unknown"
}

func FormatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	return fmt.Sprintf("%.1f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
