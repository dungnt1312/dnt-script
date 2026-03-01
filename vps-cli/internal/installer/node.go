package installer

import (
	"fmt"
	"strings"

	"github.com/dungnt/vps-cli/internal/utils"
)

type NodeInstaller struct {
	BaseInstaller
}

func NewNodeInstaller() *NodeInstaller {
	return &NodeInstaller{BaseInstaller{name: "node"}}
}

func (n *NodeInstaller) Install(version string, opts Options) error {
	utils.Logger.Info().Str("version", version).Msg("Installing Node.js")

	if opts.Force {
		n.removeExisting()
	}

	setupURL := fmt.Sprintf(
		"https://deb.nodesource.com/setup_%s.x",
		version,
	)

	script := fmt.Sprintf(
		"curl -fsSL %s | bash - && apt-get install -y nodejs",
		setupURL,
	)

	_, err := utils.RunShell(script)
	if err != nil {
		return fmt.Errorf("failed to install Node.js: %w", err)
	}

	utils.Logger.Info().Str("version", version).Msg("Node.js installed successfully")
	return nil
}

func (n *NodeInstaller) removeExisting() {
	utils.Run("apt-get", "remove", "-y", "nodejs", "npm")
	utils.Run("apt-get", "autoremove", "-y")
}

func (n *NodeInstaller) IsInstalled(version string) bool {
	result, err := utils.Run("node", "-v")
	if err != nil {
		return false
	}
	return strings.Contains(result.Stdout, "v"+version)
}

func (n *NodeInstaller) GetVersion() string {
	result, _ := utils.Run("node", "-v")
	return strings.TrimPrefix(result.Stdout, "v")
}
