package security

import (
	"github.com/dungnt/vps-cli/internal/utils"
)

func SystemUpdate() error {
	utils.Logger.Info().Msg("Updating system packages")

	utils.Logger.Info().Msg("Running apt update...")
	if _, err := utils.Run("apt-get", "update"); err != nil {
		return err
	}

	utils.Logger.Info().Msg("Running apt upgrade...")
	if _, err := utils.Run("apt-get", "upgrade", "-y"); err != nil {
		return err
	}

	utils.Logger.Info().Msg("Running apt autoremove...")
	utils.Run("apt-get", "autoremove", "-y")

	utils.Logger.Info().Msg("System updated successfully")
	return nil
}
