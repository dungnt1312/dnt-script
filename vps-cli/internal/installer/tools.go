package installer

import (
	"fmt"

	"github.com/dungnt/vps-cli/internal/utils"
)

func InstallComposer() error {
	utils.Logger.Info().Msg("Installing Composer")

	script := `
		curl -fsSL https://getcomposer.org/installer | php -- --install-dir=/usr/local/bin --filename=composer
	`
	_, err := utils.RunShell(script)
	if err != nil {
		return fmt.Errorf("failed to install Composer: %w", err)
	}

	utils.Logger.Info().Msg("Composer installed successfully")
	return nil
}

func InstallPM2() error {
	utils.Logger.Info().Msg("Installing PM2")

	if !utils.CommandExists("node") {
		return fmt.Errorf("Node.js is required for PM2")
	}

	_, err := utils.Run("npm", "install", "-g", "pm2")
	if err != nil {
		return fmt.Errorf("failed to install PM2: %w", err)
	}

	result, _ := utils.Run("pm2", "startup", "systemd", "-u", "root", "--hp", "/root")
	utils.Logger.Info().Str("output", result.Stdout).Msg("PM2 startup configured")

	utils.Logger.Info().Msg("PM2 installed successfully")
	return nil
}
