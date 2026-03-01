package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/dungnt/vps-cli/internal/config"
	"github.com/dungnt/vps-cli/internal/utils"
)

var (
	cfgFile string
	verbose bool
	Cfg     *config.Config
)

var rootCmd = &cobra.Command{
	Use:   "vps",
	Short: "VPS management CLI for Ubuntu",
	Long: `A CLI tool for managing Ubuntu VPS servers.

Manage runtimes (PHP, Node.js, Go), websites, SSL certificates,
databases, and system security.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		utils.InitLogger(verbose)

		var err error
		Cfg, err = config.Load(cfgFile)
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		if cmd.Name() != "version" && cmd.Name() != "help" && cmd.Name() != "completion" {
			if err := utils.CheckRoot(); err != nil {
				return err
			}
		}

		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "",
		"config file (default is /etc/vps-cli/config.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false,
		"verbose output")
}

func GetConfig() *config.Config {
	return Cfg
}
