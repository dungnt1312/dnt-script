# Phase 6: System Status

## Overview
- **Priority:** P2
- **Status:** Pending
- **Effort:** 3h
- **Depends on:** Phase 1

Implement `vps status` command for system monitoring and health checks.

## Key Insights
- Read from /proc filesystem for accurate metrics
- Use systemctl for service status
- ss is faster than netstat for ports
- Parse command output carefully

## Requirements

### Functional
- `vps status` - Overview: CPU, RAM, Disk, Uptime
- `vps status --services` - Nginx, MySQL, PHP-FPM, Redis status
- `vps status --ports` - Listening ports
- `vps status --security` - UFW, fail2ban, pending updates

### Non-Functional
- Fast execution (<1s)
- Human-readable output with colors
- No external dependencies

## Architecture

```
vps status [flags]
     │
     ▼
internal/commands/status.go
     │
     ▼
internal/services/system.go
     │
     ├── /proc/meminfo
     ├── /proc/loadavg
     ├── df, free, uptime
     └── systemctl, ss
```

## Related Code Files

### Create
| File | Purpose |
|------|---------|
| `internal/commands/status.go` | Status command definition |
| `internal/services/system.go` | System info collection |

## Implementation Steps

### 6.1 Status Command (30min)
File: `internal/commands/status.go`
```go
package commands

import (
    "github.com/spf13/cobra"
    "github.com/yourusername/vps-cli/internal/services"
)

var (
    statusServices bool
    statusPorts    bool
    statusSecurity bool
)

var statusCmd = &cobra.Command{
    Use:   "status",
    Short: "Show system status and health",
    Run: func(cmd *cobra.Command, args []string) {
        // If no flags, show overview
        if !statusServices && !statusPorts && !statusSecurity {
            services.ShowSystemOverview()
        }
        
        if statusServices {
            services.ShowServicesStatus()
        }
        
        if statusPorts {
            services.ShowListeningPorts()
        }
        
        if statusSecurity {
            services.ShowSecurityStatus()
        }
    },
}

func init() {
    rootCmd.AddCommand(statusCmd)
    
    statusCmd.Flags().BoolVar(&statusServices, "services", false, "Show service status")
    statusCmd.Flags().BoolVar(&statusPorts, "ports", false, "Show listening ports")
    statusCmd.Flags().BoolVar(&statusSecurity, "security", false, "Show security status")
}
```

### 6.2 System Service (2h)
File: `internal/services/system.go`
```go
package services

import (
    "bufio"
    "fmt"
    "os"
    "runtime"
    "strconv"
    "strings"
    "time"
    "github.com/fatih/color"
    "github.com/rs/zerolog/log"
)

var (
    green  = color.New(color.FgGreen).SprintFunc()
    red    = color.New(color.FgRed).SprintFunc()
    yellow = color.New(color.FgYellow).SprintFunc()
    cyan   = color.New(color.FgCyan).SprintFunc()
)

// SystemInfo holds system metrics
type SystemInfo struct {
    Hostname  string
    Uptime    string
    CPUUsage  float64
    MemUsed   uint64
    MemTotal  uint64
    MemPct    float64
    DiskUsed  uint64
    DiskTotal uint64
    DiskPct   float64
    LoadAvg   [3]float64
}

// ShowSystemOverview displays system overview
func ShowSystemOverview() {
    info := collectSystemInfo()
    
    fmt.Println(cyan("╔══════════════════════════════════════════╗"))
    fmt.Println(cyan("║") + "         SYSTEM STATUS OVERVIEW          " + cyan("║"))
    fmt.Println(cyan("╠══════════════════════════════════════════╣"))
    
    // Hostname
    fmt.Printf(cyan("║") + " Hostname: %-30s " + cyan("║") + "\n", info.Hostname)
    
    // Uptime
    fmt.Printf(cyan("║") + " Uptime: %-32s " + cyan("║") + "\n", info.Uptime)
    
    // CPU
    cpuColor := green
    if info.CPUUsage > 80 {
        cpuColor = red
    } else if info.CPUUsage > 50 {
        cpuColor = yellow
    }
    fmt.Printf(cyan("║") + " CPU: %s%-28s " + cyan("║") + "\n", cpuColor(fmt.Sprintf("%.1f%%", info.CPUUsage)), "")
    
    // Memory
    memColor := green
    if info.MemPct > 90 {
        memColor = red
    } else if info.MemPct > 70 {
        memColor = yellow
    }
    memStr := fmt.Sprintf("%s / %s (%.1f%%)", 
        formatBytes(info.MemUsed), formatBytes(info.MemTotal), info.MemPct)
    fmt.Printf(cyan("║") + " Memory: %s%-26s " + cyan("║") + "\n", memColor(memStr), "")
    
    // Disk
    diskColor := green
    if info.DiskPct > 90 {
        diskColor = red
    } else if info.DiskPct > 70 {
        diskColor = yellow
    }
    diskStr := fmt.Sprintf("%s / %s (%.1f%%)", 
        formatBytes(info.DiskUsed*1024*1024), formatBytes(info.DiskTotal*1024*1024), info.DiskPct)
    fmt.Printf(cyan("║") + " Disk: %s%-28s " + cyan("║") + "\n", diskColor(diskStr), "")
    
    // Load Average
    loadStr := fmt.Sprintf("%.2f, %.2f, %.2f", info.LoadAvg[0], info.LoadAvg[1], info.LoadAvg[2])
    fmt.Printf(cyan("║") + " Load Avg: %-29s " + cyan("║") + "\n", loadStr)
    
    fmt.Println(cyan("╚══════════════════════════════════════════╝"))
}

func collectSystemInfo() SystemInfo {
    info := SystemInfo{}
    
    // Hostname
    info.Hostname, _ = os.Hostname()
    
    // Uptime
    info.Uptime = getUptime()
    
    // CPU & Load
    info.LoadAvg = getLoadAverage()
    info.CPUUsage = calculateCPUUsage()
    
    // Memory
    info.MemUsed, info.MemTotal, info.MemPct = getMemoryInfo()
    
    // Disk
    info.DiskUsed, info.DiskTotal, info.DiskPct = getDiskInfo()
    
    return info
}

func getUptime() string {
    // Read /proc/uptime
    data, err := os.ReadFile("/proc/uptime")
    if err != nil {
        return "unknown"
    }
    
    fields := strings.Fields(string(data))
    uptimeSeconds, _ := strconv.ParseFloat(fields[0], 64)
    
    duration := time.Duration(uptimeSeconds) * time.Second
    days := int(duration.Hours()) / 24
    hours := int(duration.Hours()) % 24
    mins := int(duration.Minutes()) % 60
    
    if days > 0 {
        return fmt.Sprintf("%d days, %d hours, %d mins", days, hours, mins)
    }
    return fmt.Sprintf("%d hours, %d mins", hours, mins)
}

func getLoadAverage() [3]float64 {
    data, err := os.ReadFile("/proc/loadavg")
    if err != nil {
        return [3]float64{}
    }
    
    fields := strings.Fields(string(data))
    var loads [3]float64
    for i := 0; i < 3 && i < len(fields); i++ {
        loads[i], _ = strconv.ParseFloat(fields[i], 64)
    }
    return loads
}

func calculateCPUUsage() float64 {
    // Simplified: use load average relative to CPU count
    loads := getLoadAverage()
    cpuCount := float64(runtime.NumCPU())
    return (loads[0] / cpuCount) * 100
}

func getMemoryInfo() (used, total uint64, pct float64) {
    file, err := os.Open("/proc/meminfo")
    if err != nil {
        return 0, 0, 0
    }
    defer file.Close()
    
    scanner := bufio.NewScanner(file)
    var memTotal, memFree, memAvailable, buffers, cached uint64
    
    for scanner.Scan() {
        line := scanner.Text()
        fields := strings.Fields(line)
        if len(fields) < 2 {
            continue
        }
        
        value, _ := strconv.ParseUint(fields[1], 10, 64)
        
        switch fields[0] {
        case "MemTotal:":
            memTotal = value
        case "MemFree:":
            memFree = value
        case "MemAvailable:":
            memAvailable = value
        case "Buffers:":
            buffers = value
        case "Cached:":
            cached = value
        }
    }
    
    used = memTotal - memAvailable
    total = memTotal
    if total > 0 {
        pct = float64(used) / float64(total) * 100
    }
    
    return
}

func getDiskInfo() (used, total uint64, pct float64) {
    output, err := exec.Run("df", "-m", "--output=used,size,pcent", "/")
    if err != nil {
        return 0, 0, 0
    }
    
    lines := strings.Split(output, "\n")
    if len(lines) < 2 {
        return 0, 0, 0
    }
    
    fields := strings.Fields(lines[1])
    if len(fields) >= 3 {
        used, _ = strconv.ParseUint(fields[0], 10, 64)
        total, _ = strconv.ParseUint(fields[1], 10, 64)
        pctStr := strings.TrimSuffix(fields[2], "%")
        pct, _ = strconv.ParseFloat(pctStr, 64)
    }
    
    return
}

// ShowServicesStatus shows status of key services
func ShowServicesStatus() {
    fmt.Println(cyan("\nService Status:"))
    fmt.Println("================")
    
    services := []string{"nginx", "mysql", "redis-server", "php8.2-fpm"}
    
    for _, svc := range services {
        status := getServiceStatus(svc)
        icon := green("●")
        if !status {
            icon = red("●")
        }
        fmt.Printf("%s %s\n", icon, svc)
    }
}

func getServiceStatus(service string) bool {
    output, err := exec.Run("systemctl", "is-active", service)
    return err == nil && strings.TrimSpace(output) == "active"
}

// ShowListeningPorts shows open ports
func ShowListeningPorts() {
    fmt.Println(cyan("\nListening Ports:"))
    fmt.Println("================")
    
    output, err := exec.Run("ss", "-tlnp")
    if err != nil {
        log.Error().Err(err).Msg("Failed to get port info")
        return
    }
    
    fmt.Println(output)
}

// ShowSecurityStatus shows security-related status
func ShowSecurityStatus() {
    fmt.Println(cyan("\nSecurity Status:"))
    fmt.Println("================")
    
    // UFW
    ufwOutput, _ := exec.Run("ufw", "status")
    if strings.Contains(ufwOutput, "Status: active") {
        fmt.Printf("%s Firewall: %s\n", green("●"), "Active")
    } else {
        fmt.Printf("%s Firewall: %s\n", red("●"), "Inactive")
    }
    
    // Fail2ban
    if getServiceStatus("fail2ban") {
        fmt.Printf("%s Fail2ban: %s\n", green("●"), "Active")
    } else {
        fmt.Printf("%s Fail2ban: %s\n", yellow("●"), "Not running")
    }
    
    // Pending updates
    aptOutput, _ := exec.Run("bash", "-c", "apt list --upgradable 2>/dev/null | wc -l")
    count := strings.TrimSpace(aptOutput)
    fmt.Printf("  Pending updates: %s packages\n", count)
}

func formatBytes(bytes uint64) string {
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

## Todo List

- [ ] Create status command structure
- [ ] Implement system overview
- [ ] Implement memory info parsing
- [ ] Implement disk info
- [ ] Implement services status
- [ ] Implement ports listing
- [ ] Implement security status
- [ ] Add colored output
- [ ] Test on Ubuntu

## Success Criteria

- [ ] `vps status` shows CPU, RAM, Disk, Uptime
- [ ] `vps status --services` shows service statuses
- [ ] `vps status --ports` shows listening ports
- [ ] `vps status --security` shows firewall/updates
- [ ] Output is colored and readable
- [ ] Execution under 1 second

## Risk Assessment

| Risk | Mitigation |
|------|------------|
| /proc format changes | Test on Ubuntu 20.04, 22.04, 24.04 |
| Missing services | Handle gracefully, show as "not installed" |

## Next Steps

→ Phase 7: Security
