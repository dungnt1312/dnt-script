package installer

import (
	"fmt"

	"github.com/dungnt/vps-cli/internal/utils"
)

type MySQLInstaller struct {
	BaseInstaller
}

func NewMySQLInstaller() *MySQLInstaller {
	return &MySQLInstaller{BaseInstaller{name: "mysql"}}
}

func (m *MySQLInstaller) Install(version string, opts Options) error {
	utils.Logger.Info().Msg("Installing MySQL")

	script := `
		echo "mysql-server mysql-server/root_password password " | debconf-set-selections
		echo "mysql-server mysql-server/root_password_again password " | debconf-set-selections
	`
	utils.RunShell(script)

	packages := []string{"mysql-server", "mysql-client", "libmysqlclient-dev"}
	if err := m.aptInstall(packages...); err != nil {
		return fmt.Errorf("failed to install MySQL: %w", err)
	}

	if err := m.secureInstallation(); err != nil {
		utils.Logger.Warn().Err(err).Msg("Security setup had issues")
	}

	_, err := utils.Run("systemctl", "enable", "mysql")
	if err != nil {
		return err
	}
	_, err = utils.Run("systemctl", "start", "mysql")
	if err != nil {
		return err
	}

	utils.Logger.Info().Msg("MySQL installed successfully")
	return nil
}

func (m *MySQLInstaller) secureInstallation() error {
	queries := []string{
		"DELETE FROM mysql.user WHERE User=''",
		"DELETE FROM mysql.user WHERE User='root' AND Host NOT IN ('localhost', '127.0.0.1', '::1')",
		"DROP DATABASE IF EXISTS test",
		"FLUSH PRIVILEGES",
	}

	for _, q := range queries {
		_, err := utils.Run("mysql", "-e", q)
		if err != nil {
			utils.Logger.Warn().Err(err).Msg("Security query failed")
		}
	}

	return nil
}

func (m *MySQLInstaller) IsInstalled(version string) bool {
	return utils.CommandExists("mysql")
}

func (m *MySQLInstaller) SetRootPassword(password string) error {
	query := fmt.Sprintf(
		"ALTER USER 'root'@'localhost' IDENTIFIED WITH mysql_native_password BY '%s'",
		password,
	)
	_, err := utils.Run("mysql", "-e", query)
	return err
}

func (m *MySQLInstaller) CreateDatabase(name, user, password string) error {
	queries := []string{
		fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s`", name),
		fmt.Sprintf("CREATE USER IF NOT EXISTS '%s'@'localhost' IDENTIFIED BY '%s'", user, password),
		fmt.Sprintf("GRANT ALL PRIVILEGES ON `%s`.* TO '%s'@'localhost'", name, user),
		"FLUSH PRIVILEGES",
	}

	for _, q := range queries {
		if _, err := utils.Run("mysql", "-e", q); err != nil {
			return fmt.Errorf("failed to execute: %s: %w", q, err)
		}
	}

	return nil
}
