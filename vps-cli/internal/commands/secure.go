package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/dungnt/vps-cli/internal/security"
	"github.com/dungnt/vps-cli/internal/utils"
)

var secureCmd = &cobra.Command{
	Use:   "secure",
	Short: "Security hardening commands",
}

var secureFirewallCmd = &cobra.Command{
	Use:   "firewall",
	Short: "Setup UFW firewall",
	Run:   runSecureFirewall,
}

var secureSSLCmd = &cobra.Command{
	Use:   "ssh",
	Short: "Harden SSH configuration",
	Run:   runSecureSSH,
}

var secureFail2banCmd = &cobra.Command{
	Use:   "fail2ban",
	Short: "Setup fail2ban",
	Run:   runSecureFail2ban,
}

var secureUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update system packages",
	Run:   runSecureUpdate,
}

var secureAllCmd = &cobra.Command{
	Use:   "all",
	Short: "Apply all security measures",
	Run:   runSecureAll,
}

func init() {
	rootCmd.AddCommand(secureCmd)
	secureCmd.AddCommand(secureFirewallCmd, secureSSLCmd, secureFail2banCmd, secureUpdateCmd, secureAllCmd)
}

func runSecureFirewall(cmd *cobra.Command, args []string) {
	mgr := security.NewFirewallManager()

	if err := mgr.Setup(); err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to setup firewall")
	}

	status, _ := mgr.Status()
	fmt.Println(status)
}

func runSecureSSH(cmd *cobra.Command, args []string) {
	mgr := security.NewSSHManager()

	cfg, _ := mgr.GetConfig()
	utils.Logger.Info().
		Bool("root_login", cfg.PermitRootLogin).
		Bool("password_auth", cfg.PasswordAuthentication).
		Int("port", cfg.Port).
		Msg("Current SSH config")

	if err := mgr.Harden(); err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to harden SSH")
	}

	utils.Logger.Info().Msg("SSH hardened. Restart with: systemctl restart sshd")
	utils.Logger.Warn().Msg("Make sure you have SSH key access before restarting!")
}

func runSecureFail2ban(cmd *cobra.Command, args []string) {
	mgr := security.NewFail2banManager()

	if err := mgr.Setup(); err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to setup fail2ban")
	}

	status, _ := mgr.Status()
	fmt.Println(status)
}

func runSecureUpdate(cmd *cobra.Command, args []string) {
	if err := security.SystemUpdate(); err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to update system")
	}
}

func runSecureAll(cmd *cobra.Command, args []string) {
	utils.Logger.Info().Msg("Applying all security measures...")

	utils.Logger.Info().Msg("[1/4] Setting up firewall...")
	if err := security.NewFirewallManager().Setup(); err != nil {
		utils.Logger.Error().Err(err).Msg("Firewall setup failed")
	}

	utils.Logger.Info().Msg("[2/4] Setting up fail2ban...")
	if err := security.NewFail2banManager().Setup(); err != nil {
		utils.Logger.Error().Err(err).Msg("fail2ban setup failed")
	}

	utils.Logger.Info().Msg("[3/4] Hardening SSH...")
	if err := security.NewSSHManager().Harden(); err != nil {
		utils.Logger.Error().Err(err).Msg("SSH hardening failed")
	}

	utils.Logger.Info().Msg("[4/4] Updating system...")
	if err := security.SystemUpdate(); err != nil {
		utils.Logger.Error().Err(err).Msg("System update failed")
	}

	utils.Logger.Info().Msg("Security hardening complete!")
	utils.Logger.Warn().Msg("Restart SSH to apply changes: systemctl restart sshd")
}
