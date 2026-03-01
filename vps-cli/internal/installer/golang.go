package installer

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/dungnt/vps-cli/internal/utils"
)

type GoInstaller struct {
	BaseInstaller
}

func NewGoInstaller() *GoInstaller {
	return &GoInstaller{BaseInstaller{name: "go"}}
}

func (g *GoInstaller) Install(version string, opts Options) error {
	utils.Logger.Info().Str("version", version).Msg("Installing Go")

	os.RemoveAll("/usr/local/go")

	arch := runtime.GOARCH
	url := fmt.Sprintf(
		"https://go.dev/dl/go%s.linux-%s.tar.gz",
		version, arch,
	)

	script := fmt.Sprintf(`
		curl -fsSL %s -o /tmp/go.tar.gz &&
		tar -C /usr/local -xzf /tmp/go.tar.gz &&
		rm /tmp/go.tar.gz
	`, url)

	_, err := utils.RunShell(script)
	if err != nil {
		return fmt.Errorf("failed to install Go: %w", err)
	}

	if err := g.addToPath(); err != nil {
		return err
	}

	utils.Logger.Info().Str("version", version).Msg("Go installed successfully")
	return nil
}

func (g *GoInstaller) addToPath() error {
	profile := "/etc/profile.d/go.sh"
	content := `export PATH=$PATH:/usr/local/go/bin
export GOPATH=$HOME/go
export PATH=$PATH:$GOPATH/bin
`
	return os.WriteFile(profile, []byte(content), 0644)
}

func (g *GoInstaller) IsInstalled(version string) bool {
	result, err := utils.Run("/usr/local/go/bin/go", "version")
	if err != nil {
		return false
	}
	return strings.Contains(result.Stdout, version)
}
