package installer

import (
	"fmt"
	"strings"

	"github.com/dungnt/vps-cli/internal/utils"
)

type PHPInstaller struct {
	BaseInstaller
}

func NewPHPInstaller() *PHPInstaller {
	return &PHPInstaller{BaseInstaller{name: "php"}}
}

var phpDefaultExtensions = []string{
	"cli", "fpm", "common", "mysql", "zip", "gd", "mbstring",
	"curl", "xml", "bcmath", "intl", "soap", "opcache",
}

func (p *PHPInstaller) Install(version string, opts Options) error {
	utils.Logger.Info().Str("version", version).Msg("Installing PHP")

	if err := p.addPPA("ppa:ondrej/php"); err != nil {
		return fmt.Errorf("failed to add PHP PPA: %w", err)
	}

	packages := []string{fmt.Sprintf("php%s", version)}

	extensions := phpDefaultExtensions
	if len(opts.Extensions) > 0 {
		extensions = opts.Extensions
	}

	for _, ext := range extensions {
		packages = append(packages, fmt.Sprintf("php%s-%s", version, ext))
	}

	if err := p.aptInstall(packages...); err != nil {
		return fmt.Errorf("failed to install PHP packages: %w", err)
	}

	if err := p.enableFPM(version); err != nil {
		return err
	}

	utils.Logger.Info().Str("version", version).Msg("PHP installed successfully")
	return nil
}

func (p *PHPInstaller) enableFPM(version string) error {
	service := fmt.Sprintf("php%s-fpm", version)

	_, err := utils.Run("systemctl", "enable", service)
	if err != nil {
		return err
	}

	_, err = utils.Run("systemctl", "start", service)
	return err
}

func (p *PHPInstaller) IsInstalled(version string) bool {
	result, err := utils.Run("php", "-v")
	if err != nil {
		return false
	}
	return strings.Contains(result.Stdout, version)
}

func (p *PHPInstaller) GetInstalledVersion() string {
	result, _ := utils.Run("php", "-r", "echo PHP_VERSION;")
	return result.Stdout
}

func (p *PHPInstaller) InstallExtension(version, ext string) error {
	pkg := fmt.Sprintf("php%s-%s", version, ext)
	return p.aptInstall(pkg)
}
