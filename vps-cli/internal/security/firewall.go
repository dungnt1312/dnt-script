package security

import (
	"fmt"
	"strings"

	"github.com/dungnt/vps-cli/internal/utils"
)

type FirewallManager struct{}

func NewFirewallManager() *FirewallManager {
	return &FirewallManager{}
}

func (f *FirewallManager) Setup() error {
	utils.Logger.Info().Msg("Setting up UFW firewall")

	if !utils.CommandExists("ufw") {
		utils.Logger.Info().Msg("Installing UFW...")
		if _, err := utils.Run("apt-get", "install", "-y", "ufw"); err != nil {
			return fmt.Errorf("failed to install UFW: %w", err)
		}
	}

	utils.Run("ufw", "--force", "reset")

	utils.Run("ufw", "default", "deny", "incoming")
	utils.Run("ufw", "default", "allow", "outgoing")

	if err := f.AllowPort("22", "tcp", "SSH"); err != nil {
		return fmt.Errorf("failed to allow SSH: %w", err)
	}

	f.AllowPort("80", "tcp", "HTTP")
	f.AllowPort("443", "tcp", "HTTPS")

	if _, err := utils.Run("ufw", "--force", "enable"); err != nil {
		return fmt.Errorf("failed to enable UFW: %w", err)
	}

	utils.Logger.Info().Msg("UFW firewall configured successfully")
	return nil
}

func (f *FirewallManager) AllowPort(port, protocol, comment string) error {
	args := []string{"allow", fmt.Sprintf("%s/%s", port, protocol)}
	if comment != "" {
		args = append(args, "comment", comment)
	}

	_, err := utils.Run("ufw", args...)
	return err
}

func (f *FirewallManager) DenyPort(port, protocol string) error {
	_, err := utils.Run("ufw", "deny", fmt.Sprintf("%s/%s", port, protocol))
	return err
}

func (f *FirewallManager) Status() (string, error) {
	result, err := utils.Run("ufw", "status", "numbered")
	if err != nil {
		return "", err
	}
	return result.Stdout, nil
}

func (f *FirewallManager) Disable() error {
	_, err := utils.Run("ufw", "disable")
	return err
}

func (f *FirewallManager) Reset() error {
	_, err := utils.Run("ufw", "--force", "reset")
	return err
}

type FirewallRule struct {
	Number   int
	Action   string
	From     string
	To       string
	Protocol string
	Comment  string
}

func (f *FirewallManager) ListRules() ([]FirewallRule, error) {
	result, err := utils.Run("ufw", "status", "numbered")
	if err != nil {
		return nil, err
	}

	var rules []FirewallRule
	lines := strings.Split(result.Stdout, "\n")

	for _, line := range lines {
		if !strings.Contains(line, "]") {
			continue
		}

		var rule FirewallRule
		fmt.Sscanf(line, "[%d] %s %s", &rule.Number, &rule.Action, &rule.To)

		if strings.Contains(rule.To, "(") {
			parts := strings.Split(rule.To, "(")
			rule.To = parts[0]
			if len(parts) > 1 {
				rule.Comment = strings.TrimSuffix(parts[1], ")")
			}
		}

		rules = append(rules, rule)
	}

	return rules, nil
}

func (f *FirewallManager) DeleteRule(number int) error {
	_, err := utils.Run("ufw", "--force", "delete", fmt.Sprintf("%d", number))
	return err
}
