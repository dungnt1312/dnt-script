package system

import (
	"fmt"
	"strings"

	"github.com/dungnt/vps-cli/internal/utils"
)

type ServiceStatus struct {
	Name    string
	Status  string
	Enabled bool
	Uptime  string
}

func GetServiceStatus(serviceName string) (*ServiceStatus, error) {
	status := &ServiceStatus{Name: serviceName}

	result, err := utils.Run("systemctl", "is-active", serviceName)
	if err != nil {
		status.Status = "inactive"
	} else {
		status.Status = strings.TrimSpace(result.Stdout)
	}

	result, _ = utils.Run("systemctl", "is-enabled", serviceName)
	status.Enabled = strings.TrimSpace(result.Stdout) == "enabled"

	if status.Status == "active" {
		status.Uptime = "running"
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

type PortInfo struct {
	Protocol string
	Port     string
	Service  string
	State    string
}

type NetworkInfo struct {
	Ports    []PortInfo
	PublicIP string
	Firewall string
	Fail2ban string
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

	for _, line := range lines[1:] {
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}

		localAddr := fields[3]
		port := ""
		if idx := strings.LastIndex(localAddr, ":"); idx != -1 {
			port = localAddr[idx+1:]
		}

		service := "unknown"
		if len(fields) >= 6 {
			procInfo := fields[5]
			if idx := strings.Index(procInfo, `,"`); idx != -1 {
				if idx > 6 {
					service = procInfo[6:idx]
				}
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
	result, err := utils.Run("curl", "-s", "-4", "--max-time", "5", "ifconfig.me")
	if err != nil {
		result, err = utils.Run("curl", "-s", "--max-time", "5", "icanhazip.com")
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

type SecurityInfo struct {
	Firewall       string
	Fail2ban       string
	PendingUpdates int
}

func GetSecurityInfo() *SecurityInfo {
	info := &SecurityInfo{}

	info.Firewall = getFirewallStatus()
	info.Fail2ban = getFail2banStatus()
	info.PendingUpdates = getPendingUpdates()

	return info
}

func getPendingUpdates() int {
	result, err := utils.Run("bash", "-c", "apt list --upgradable 2>/dev/null | wc -l")
	if err != nil {
		return 0
	}

	count := 0
	fmt.Sscanf(result.Stdout, "%d", &count)
	if count > 0 {
		count--
	}

	return count
}
