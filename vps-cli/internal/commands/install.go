package commands

import (
	"github.com/dungnt/vps-cli/internal/installer"
	"github.com/dungnt/vps-cli/internal/utils"

	"github.com/spf13/cobra"
)

var (
	extensions   []string
	forceInstall bool
)

var installCmd = &cobra.Command{
	Use:   "install [runtime] [version]",
	Short: "Install runtimes and tools",
	Long: `Install PHP, Node.js, Go, MySQL, Redis, and other tools.

Examples:
  vps install php 8.2
  vps install php 8.2 --ext=mysql,redis,curl
  vps install node 20
  vps install go 1.22
  vps install mysql
  vps install redis
  vps install composer
  vps install pm2`,
	Args: cobra.MinimumNArgs(1),
	Run:  runInstall,
}

func init() {
	rootCmd.AddCommand(installCmd)
	installCmd.Flags().StringSliceVar(&extensions, "ext", []string{},
		"extensions to install (comma-separated)")
	installCmd.Flags().BoolVar(&forceInstall, "force", false,
		"force reinstall")
}

func runInstall(cmd *cobra.Command, args []string) {
	runtime := args[0]
	version := ""
	if len(args) > 1 {
		version = args[1]
	}

	opts := installer.Options{
		Extensions: extensions,
		Force:      forceInstall,
	}

	var err error

	switch runtime {
	case "php":
		if version == "" {
			version = "8.2"
		}
		err = installer.NewPHPInstaller().Install(version, opts)

	case "node", "nodejs":
		if version == "" {
			version = "20"
		}
		err = installer.NewNodeInstaller().Install(version, opts)

	case "go", "golang":
		if version == "" {
			version = "1.22"
		}
		err = installer.NewGoInstaller().Install(version, opts)

	case "mysql":
		err = installer.NewMySQLInstaller().Install(version, opts)

	case "redis":
		err = installer.NewRedisInstaller().Install(version, opts)

	case "composer":
		err = installer.InstallComposer()

	case "pm2":
		err = installer.InstallPM2()

	default:
		utils.Logger.Error().Str("runtime", runtime).Msg("Unknown runtime")
		cmd.Help()
		return
	}

	if err != nil {
		utils.Logger.Fatal().Err(err).Msg("Installation failed")
	}
}
