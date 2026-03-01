package security

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/dungnt/vps-cli/internal/utils"
)

type SSHManager struct {
	configPath string
}

func NewSSHManager() *SSHManager {
	return &SSHManager{
		configPath: "/etc/ssh/sshd_config",
	}
}

type SSHConfig struct {
	PermitRootLogin        bool
	PasswordAuthentication bool
	PubkeyAuthentication   bool
	Port                   int
	MaxAuthTries           int
}

func (s *SSHManager) Harden() error {
	utils.Logger.Info().Msg("Hardening SSH configuration")

	if err := s.backupConfig(); err != nil {
		return err
	}

	lines, err := s.readConfig()
	if err != nil {
		return err
	}

	hardening := map[string]string{
		"PermitRootLogin":        "no",
		"PasswordAuthentication": "no",
		"PubkeyAuthentication":   "yes",
		"MaxAuthTries":           "3",
		"ClientAliveInterval":    "300",
		"ClientAliveCountMax":    "2",
		"X11Forwarding":          "no",
	}

	newLines := s.applySettings(lines, hardening)

	if err := s.writeConfig(newLines); err != nil {
		return err
	}

	if _, err := utils.Run("sshd", "-t"); err != nil {
		s.restoreBackup()
		return fmt.Errorf("SSH config validation failed: %w", err)
	}

	utils.Logger.Info().Msg("SSH hardened successfully. Restart SSH to apply changes.")
	utils.Logger.Warn().Msg("Ensure you have SSH key access before restarting!")

	return nil
}

func (s *SSHManager) backupConfig() error {
	_, err := utils.RunShell(fmt.Sprintf("cp %s %s.bak", s.configPath, s.configPath))
	return err
}

func (s *SSHManager) restoreBackup() error {
	_, err := utils.RunShell(fmt.Sprintf("cp %s.bak %s", s.configPath, s.configPath))
	return err
}

func (s *SSHManager) readConfig() ([]string, error) {
	file, err := os.Open(s.configPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	return lines, scanner.Err()
}

func (s *SSHManager) applySettings(lines []string, settings map[string]string) []string {
	found := make(map[string]bool)
	var newLines []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			newLines = append(newLines, line)
			continue
		}

		parts := strings.Fields(line)
		if len(parts) >= 1 {
			key := parts[0]
			if newValue, ok := settings[key]; ok {
				newLines = append(newLines, fmt.Sprintf("%s %s", key, newValue))
				found[key] = true
				continue
			}
		}

		newLines = append(newLines, line)
	}

	for key, value := range settings {
		if !found[key] {
			newLines = append(newLines, fmt.Sprintf("%s %s", key, value))
		}
	}

	return newLines
}

func (s *SSHManager) writeConfig(lines []string) error {
	file, err := os.Create(s.configPath)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, line := range lines {
		fmt.Fprintln(file, line)
	}

	return nil
}

func (s *SSHManager) Restart() error {
	_, err := utils.Run("systemctl", "restart", "sshd")
	return err
}

func (s *SSHManager) GetConfig() (*SSHConfig, error) {
	lines, err := s.readConfig()
	if err != nil {
		return nil, err
	}

	cfg := &SSHConfig{
		Port:         22,
		MaxAuthTries: 6,
	}

	for _, line := range lines {
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}

		key := parts[0]
		value := parts[1]

		switch key {
		case "PermitRootLogin":
			cfg.PermitRootLogin = value == "yes"
		case "PasswordAuthentication":
			cfg.PasswordAuthentication = value == "yes"
		case "PubkeyAuthentication":
			cfg.PubkeyAuthentication = value == "yes"
		case "Port":
			fmt.Sscanf(value, "%d", &cfg.Port)
		case "MaxAuthTries":
			fmt.Sscanf(value, "%d", &cfg.MaxAuthTries)
		}
	}

	return cfg, nil
}
