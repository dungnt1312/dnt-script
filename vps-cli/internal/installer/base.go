package installer

import "github.com/dungnt/vps-cli/internal/utils"

type Installer interface {
	Install(version string, opts Options) error
	IsInstalled(version string) bool
	Name() string
}

type Options struct {
	Extensions []string
	Force      bool
}

type BaseInstaller struct {
	name string
}

func (b *BaseInstaller) Name() string {
	return b.name
}

func (b *BaseInstaller) aptUpdate() error {
	utils.Logger.Info().Msg("Updating package lists...")
	_, err := utils.Run("apt-get", "update", "-qq")
	return err
}

func (b *BaseInstaller) aptInstall(packages ...string) error {
	args := append([]string{"install", "-y", "-qq"}, packages...)
	_, err := utils.Run("apt-get", args...)
	return err
}

func (b *BaseInstaller) addPPA(ppa string) error {
	if !utils.CommandExists("add-apt-repository") {
		if err := b.aptInstall("software-properties-common"); err != nil {
			return err
		}
	}
	_, err := utils.Run("add-apt-repository", "-y", ppa)
	if err == nil {
		return b.aptUpdate()
	}
	return err
}
