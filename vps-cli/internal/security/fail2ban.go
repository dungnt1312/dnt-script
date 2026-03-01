package security

import (
	"os"
	"strings"

	"github.com/dungnt/vps-cli/internal/utils"
)

type Fail2banManager struct{}

func NewFail2banManager() *Fail2banManager {
	return &Fail2banManager{}
}

func (f *Fail2banManager) Setup() error {
	utils.Logger.Info().Msg("Setting up fail2ban")

	if !utils.CommandExists("fail2ban-client") {
		utils.Logger.Info().Msg("Installing fail2ban...")
		if _, err := utils.Run("apt-get", "install", "-y", "fail2ban"); err != nil {
			return err
		}
	}

	if err := f.createLocalConfig(); err != nil {
		return err
	}

	if err := f.configureJails(); err != nil {
		return err
	}

	utils.Run("systemctl", "enable", "fail2ban")
	utils.Run("systemctl", "restart", "fail2ban")

	utils.Logger.Info().Msg("fail2ban configured successfully")
	return nil
}

func (f *Fail2banManager) createLocalConfig() error {
	config := `[DEFAULT]
bantime = 1h
findtime = 10m
maxretry = 5
ignoreip = 127.0.0.1/8

[sshd]
enabled = true
port = ssh
filter = sshd
logpath = /var/log/auth.log
maxretry = 3
bantime = 1h
`

	return os.WriteFile("/etc/fail2ban/jail.local", []byte(config), 0644)
}

func (f *Fail2banManager) configureJails() error {
	nginxJail := `
[nginx-http-auth]
enabled = true
port = http,https
filter = nginx-http-auth
logpath = /var/log/nginx/*error.log
maxretry = 3
bantime = 1h

[nginx-limit-req]
enabled = true
port = http,https
filter = nginx-limit-req
logpath = /var/log/nginx/*error.log
maxretry = 5
bantime = 1h
`

	return os.WriteFile("/etc/fail2ban/jail.d/nginx.conf", []byte(nginxJail), 0644)
}

func (f *Fail2banManager) Status() (string, error) {
	result, err := utils.Run("fail2ban-client", "status")
	if err != nil {
		return "inactive", nil
	}
	return result.Stdout, nil
}

func (f *Fail2banManager) JailStatus(jail string) (string, error) {
	result, err := utils.Run("fail2ban-client", "status", jail)
	if err != nil {
		return "", err
	}
	return result.Stdout, nil
}

func (f *Fail2banManager) Unban(ip string) error {
	jails := []string{"sshd", "nginx-http-auth", "nginx-limit-req"}
	for _, jail := range jails {
		utils.Run("fail2ban-client", "set", jail, "unbanip", ip)
	}
	return nil
}

func (f *Fail2banManager) ListBanned(jail string) ([]string, error) {
	result, err := utils.Run("fail2ban-client", "status", jail)
	if err != nil {
		return nil, err
	}

	var ips []string
	lines := strings.Split(result.Stdout, "\n")
	for _, line := range lines {
		if strings.Contains(line, "Banned IP list:") {
			ipList := strings.TrimPrefix(line, "Banned IP list:")
			for _, ip := range strings.Fields(ipList) {
				if ip != "" {
					ips = append(ips, ip)
				}
			}
		}
	}

	return ips, nil
}
