# Phase 6: Status & Health

## Overview

**Priority:** P1  
**Status:** Pending  
**Effort:** 8h

System status, health checks, service monitoring, and resource usage reporting.

## Key Insights

- Parse /proc for system metrics (no external dependencies)
- systemd for service status
- Simple and fast output

## Requirements

### Functional

```
vps status                    # Overview: CPU, RAM, Disk, Uptime
vps status --services         # Service status (nginx, mysql, php-fpm)
vps status --ports            # Listening ports
vps status --security         # Firewall, fail2ban, pending updates
vps status --full             # All information
```

### Non-Functional

- Fast execution (< 1s)
- No external dependencies
- Clear, readable output

## Architecture

```
internal/
├── commands/
│   └── status.go             # Status command
├── system/
│   ├── info.go               # System information
│   ├── services.go           # Service status
│   └── network.go            # Network info
```

## Related Code Files

| File | Action | Description |
|------|--------|-------------|
| internal/commands/status.go | Create | Status command |
| internal/system/info.go | Create | System metrics |
| internal/system/services.go | Create | Service checks |
| internal/system/network.go | Create | Network info |

## Implementation Steps

### 1. Implement System Info (2h)

**internal/system/info.go:**
```go
package system

import (
    "bufio"
    "os"
    "runtime"
    "strconv"
    "strings"
    "time"
    
    "github.com/yourusername/vps-cli/internal/utils"
)

type SystemInfo struct {
    Hostname  string
    OS        string
    Kernel    string
    Uptime    string
    CPU       CPUInfo
    Memory    MemoryInfo
    Disk      []DiskInfo
    LoadAvg   string
    Timezone  string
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
    
    // Get CPU model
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
    
    // Get CPU frequency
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
    
    // CPU usage (simplified)
    info.Usage = getCPUUsage()
    
    return info
}

func getCPUUsage() float64 {
    // Read CPU stats twice with small delay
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

type cpuStat struct {
    user, nice, system, idle, iowait uint64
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
    
    file, err := os.Open("/proc/mounts")
    if err != nil {
        return disks
    }
    defer file.Close()
    
    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        line := scanner.Text()
        parts := strings.Fields(line)
        
        if len(parts) < 2 {
            continue
        }
        
        mount := parts[1]
        
        // Only check real filesystems
        if !strings.HasPrefix(mount, "/") || strings.HasPrefix(mount, "/snap") {
            continue
        }
        
        var stat syscall.Statfs_t
        if err := syscall.Statfs(mount, &stat); err != nil {
            continue
        }
        
        total := stat.Blocks * uint64(stat.Bsize) / 1024 / 1024
        free := stat.Bfree * uint64(stat.Bsize) / 1024 / 1024
        used := total - free
        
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

// Format bytes to human readable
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
```

### 2. Implement Service Status (1.5h)

**internal/system/services.go:**
```go
package system

import (
    "strings"
    
    "github.com/yourusername/vps-cli/internal/utils"
)

type ServiceStatus struct {
    Name   string
    Status string
    Enabled bool
    Uptime string
}

func GetServiceStatus(serviceName string) (*ServiceStatus, error) {
    status := &ServiceStatus{Name: serviceName}
    
    // Check if active
    result, err := utils.Run("systemctl", "is-active", serviceName)
    if err != nil {
        status.Status = "inactive"
    } else {
        status.Status = strings.TrimSpace(result.Stdout)
    }
    
    // Check if enabled
    result, _ = utils.Run("systemctl", "is-enabled", serviceName)
    status.Enabled = strings.TrimSpace(result.Stdout) == "enabled"
    
    // Get uptime
    if status.Status == "active" {
        result, _ = utils.Run("systemctl", "show", serviceName, "--property=ActiveEnterTimestamp")
        if result != nil && result.Stdout != "" {
            // Parse timestamp and calculate uptime
            status.Uptime = "running"
        }
    }
    
    return status, nil
}

func GetAllServicesStatus() ([]ServiceStatus, error) {
    services := []string{"nginx", "mysql", "redis-server", "php8.2-fpm", "ufw", "fail2ban"}
    
    var statuses []ServiceStatus
    for _, svc := range services {
        status, _ := GetServiceStatus(svc)
        if status != nil {
            statuses = append(statuses, *status)
        }
    }
    
    return statuses, nil
}
```

### 3. Implement Network Info (1.5h)

**internal/system/network.go:**
```go
package system

import (
    "strings"
    
    "github.com/yourusername/vps-cli/internal/utils"
)

type PortInfo struct {
    Protocol string
    Port     string
    Service  string
    State    string
}

type NetworkInfo struct {
    Ports        []PortInfo
    PublicIP     string
    Firewall     string
    Fail2ban     string
}

func GetNetworkInfo() (*NetworkInfo, error) {
    info := &NetworkInfo{}
    
    info.Ports = getListeningPorts()
    info.PublicIP = getPublicIP()
    info.Firewall = getFirewallStatus()
    info.Fail2ban = getFail2banStatus()
    
    return info, nil
}

func getListeningPorts() []PortInfo {
    result, err := utils.Run("ss", "-tlnp")
    if err != nil {
        return nil
    }
    
    var ports []PortInfo
    lines := strings.Split(result.Stdout, "\n")
    
    for _, line := range lines[1:] { // Skip header
        fields := strings.Fields(line)
        if len(fields) < 5 {
            continue
        }
        
        // Parse local address (e.g., 0.0.0.0:80)
        localAddr := fields[3]
        port := ""
        if idx := strings.LastIndex(localAddr, ":"); idx != -1 {
            port = localAddr[idx+1:]
        }
        
        service := "unknown"
        if len(fields) >= 6 {
            // Extract process name
            procInfo := fields[5]
            if idx := strings.Index(procInfo, `,"`); idx != -1 {
                service = procInfo[6:idx] // Rough extraction
            }
        }
        
        ports = append(ports, PortInfo{
            Protocol: "tcp",
            Port:     port,
            Service:  service,
            State:    "LISTEN",
        })
    }
    
    return ports
}

func getPublicIP() string {
    result, err := utils.Run("curl", "-s", "-4", "ifconfig.me")
    if err != nil {
        result, err = utils.Run("curl", "-s", "icanhazip.com")
        if err != nil {
            return "Unknown"
        }
    }
    return strings.TrimSpace(result.Stdout)
}

func getFirewallStatus() string {
    result, err := utils.Run("ufw", "status")
    if err != nil {
        return "Not installed"
    }
    
    lines := strings.Split(result.Stdout, "\n")
    if len(lines) > 0 {
        return strings.TrimSpace(strings.TrimPrefix(lines[0], "Status:"))
    }
    
    return "Unknown"
}

func getFail2banStatus() string {
    result, err := utils.Run("systemctl", "is-active", "fail2ban")
    if err != nil {
        return "inactive"
    }
    return strings.TrimSpace(result.Stdout)
}

func GetSecurityInfo() *SecurityInfo {
    info := &SecurityInfo{}
    
    info.Firewall = getFirewallStatus()
    info.Fail2ban = getFail2banStatus()
    info.PendingUpdates = getPendingUpdates()
    
    return info
}

type SecurityInfo struct {
    Firewall       string
    Fail2ban       string
    PendingUpdates int
}

func getPendingUpdates() int {
    // Run apt list --upgradable and count
    result, err := utils.Run("bash", "-c", "apt list --upgradable 2>/dev/null | wc -l")
    if err != nil {
        return 0
    }
    
    count := 0
    fmt.Sscanf(result.Stdout, "%d", &count)
    if count > 0 {
        count-- // Subtract header line
    }
    
    return count
}
```

### 4. Create Status Command (2h)

**internal/commands/status.go:**
```go
package commands

import (
    "fmt"
    "os"
    "text/tabwriter"
    
    "github.com/spf13/cobra"
    
    "github.com/yourusername/vps-cli/internal/system"
    "github.com/yourusername/vps-cli/internal/utils"
)

var (
    statusServices bool
    statusPorts    bool
    statusSecurity bool
    statusFull     bool
)

var statusCmd = &cobra.Command{
    Use:   "status",
    Short: "Show system status and health",
    Run:   runStatus,
}

func init() {
    rootCmd.AddCommand(statusCmd)
    
    statusCmd.Flags().BoolVar(&statusServices, "services", false, "Show service status")
    statusCmd.Flags().BoolVar(&statusPorts, "ports", false, "Show listening ports")
    statusCmd.Flags().BoolVar(&statusSecurity, "security", false, "Show security status")
    statusCmd.Flags().BoolVar(&statusFull, "full", false, "Show all information")
}

func runStatus(cmd *cobra.Command, args []string) {
    showAll := statusFull || (!statusServices && !statusPorts && !statusSecurity)
    
    // System Overview
    if showAll || !statusServices && !statusPorts && !statusSecurity {
        printSystemOverview()
    }
    
    // Services
    if showAll || statusServices {
        printServicesStatus()
    }
    
    // Ports
    if showAll || statusPorts {
        printPorts()
    }
    
    // Security
    if showAll || statusSecurity {
        printSecurityStatus()
    }
}

func printSystemOverview() {
    info, err := system.GetSystemInfo()
    if err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to get system info")
    }
    
    fmt.Println("\n=== System Overview ===")
    fmt.Printf("Hostname:  %s\n", info.Hostname)
    fmt.Printf("OS:        %s\n", info.OS)
    fmt.Printf("Kernel:    %s\n", info.Kernel)
    fmt.Printf("Uptime:    %s\n", info.Uptime)
    fmt.Printf("Timezone:  %s\n", info.Timezone)
    fmt.Printf("Load Avg:  %s\n", info.LoadAvg)
    
    fmt.Println("\n=== CPU ===")
    fmt.Printf("Model:     %s\n", info.CPU.Model)
    fmt.Printf("Cores:     %d\n", info.CPU.Cores)
    fmt.Printf("Usage:     %.1f%%\n", info.CPU.Usage)
    
    fmt.Println("\n=== Memory ===")
    fmt.Printf("Total:     %s\n", system.FormatBytes(info.Memory.Total*1024))
    fmt.Printf("Used:      %s (%.1f%%)\n", system.FormatBytes(info.Memory.Used*1024), info.Memory.UsagePct)
    fmt.Printf("Available: %s\n", system.FormatBytes(info.Memory.Available*1024))
    
    fmt.Println("\n=== Disk ===")
    w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
    fmt.Fprintln(w, "MOUNT\tTOTAL\tUSED\tFREE\tUSAGE")
    for _, disk := range info.Disk {
        fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%.1f%%\n",
            disk.Mount,
            system.FormatBytes(disk.Total*1024*1024),
            system.FormatBytes(disk.Used*1024*1024),
            system.FormatBytes(disk.Free*1024*1024),
            disk.UsagePct,
        )
    }
    w.Flush()
}

func printServicesStatus() {
    fmt.Println("\n=== Services ===")
    
    services, err := system.GetAllServicesStatus()
    if err != nil {
        fmt.Println("Failed to get service status")
        return
    }
    
    w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
    fmt.Fprintln(w, "SERVICE\tSTATUS\tENABLED")
    
    for _, svc := range services {
        status := "● " + svc.Status
        if svc.Status == "active" {
            status = "\033[32m● active\033[0m"
        } else if svc.Status == "inactive" {
            status = "\033[31m● inactive\033[0m"
        }
        
        enabled := "yes"
        if !svc.Enabled {
            enabled = "no"
        }
        
        fmt.Fprintf(w, "%s\t%s\t%s\n", svc.Name, status, enabled)
    }
    
    w.Flush()
}

func printPorts() {
    fmt.Println("\n=== Listening Ports ===")
    
    netInfo, err := system.GetNetworkInfo()
    if err != nil {
        fmt.Println("Failed to get network info")
        return
    }
    
    fmt.Printf("Public IP: %s\n\n", netInfo.PublicIP)
    
    w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
    fmt.Fprintln(w, "PROTO\tPORT\tSERVICE")
    
    for _, port := range netInfo.Ports {
        fmt.Fprintf(w, "%s\t%s\t%s\n", port.Protocol, port.Port, port.Service)
    }
    
    w.Flush()
}

func printSecurityStatus() {
    fmt.Println("\n=== Security ===")
    
    secInfo := system.GetSecurityInfo()
    
    fmt.Printf("Firewall (UFW):  %s\n", formatStatus(secInfo.Firewall))
    fmt.Printf("Fail2ban:        %s\n", formatStatus(secInfo.Fail2ban))
    fmt.Printf("Pending Updates: %d\n", secInfo.PendingUpdates)
}

func formatStatus(status string) string {
    if status == "active" || status == "enabled" {
        return "\033[32m" + status + "\033[0m"
    }
    return "\033[31m" + status + "\033[0m"
}
```

## Todo List

- [ ] Implement system info collector
- [ ] Implement service status checker
- [ ] Implement network/port scanner
- [ ] Create status command
- [ ] Add colored output
- [ ] Test on fresh Ubuntu

## Success Criteria

- [ ] `vps status` shows CPU, RAM, Disk, Uptime
- [ ] `vps status --services` shows nginx, mysql, php-fpm status
- [ ] `vps status --ports` shows listening ports + public IP
- [ ] `vps status --security` shows firewall, fail2ban, pending updates
- [ ] `vps status --full` shows everything
- [ ] Output is readable with colors
- [ ] Execution time < 1s

## Risk Assessment

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| /proc parsing errors | Low | Low | Graceful fallbacks |
| ss command not found | Low | Low | Fallback to netstat |

## Next Steps

- Phase 7: Security
