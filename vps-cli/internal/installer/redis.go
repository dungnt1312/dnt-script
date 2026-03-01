package installer

import (
	"github.com/dungnt/vps-cli/internal/utils"
)

type RedisInstaller struct {
	BaseInstaller
}

func NewRedisInstaller() *RedisInstaller {
	return &RedisInstaller{BaseInstaller{name: "redis"}}
}

func (r *RedisInstaller) Install(version string, opts Options) error {
	utils.Logger.Info().Msg("Installing Redis")

	if err := r.aptInstall("redis-server"); err != nil {
		return err
	}

	utils.Run("systemctl", "enable", "redis-server")
	utils.Run("systemctl", "start", "redis-server")

	utils.Logger.Info().Msg("Redis installed successfully")
	return nil
}

func (r *RedisInstaller) IsInstalled(version string) bool {
	return utils.CommandExists("redis-cli")
}
