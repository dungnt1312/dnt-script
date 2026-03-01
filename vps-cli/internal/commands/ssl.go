package commands

import (
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/dungnt/vps-cli/internal/ssl"
	"github.com/dungnt/vps-cli/internal/utils"
)

var (
	sslWildcard bool
	sslDryRun   bool
)

var sslCmd = &cobra.Command{
	Use:   "ssl",
	Short: "Manage SSL certificates",
}

var sslCreateCmd = &cobra.Command{
	Use:   "create <domain>",
	Short: "Create SSL certificate",
	Args:  cobra.ExactArgs(1),
	Run:   runSSLCreate,
}

var sslRenewCmd = &cobra.Command{
	Use:   "renew",
	Short: "Renew all certificates",
	Run:   runSSLRenew,
}

var sslListCmd = &cobra.Command{
	Use:   "list",
	Short: "List certificates",
	Run:   runSSLList,
}

var sslRemoveCmd = &cobra.Command{
	Use:   "remove <domain>",
	Short: "Remove certificate",
	Args:  cobra.ExactArgs(1),
	Run:   runSSLRemove,
}

func init() {
	rootCmd.AddCommand(sslCmd)
	sslCmd.AddCommand(sslCreateCmd, sslRenewCmd, sslListCmd, sslRemoveCmd)

	sslCreateCmd.Flags().BoolVar(&sslWildcard, "wildcard", false, "Wildcard certificate")
	sslCreateCmd.Flags().BoolVar(&sslDryRun, "dry-run", false, "Test without creating")
	sslRenewCmd.Flags().BoolVar(&sslDryRun, "dry-run", false, "Test without renewing")
}

func runSSLCreate(cmd *cobra.Command, args []string) {
	domain := args[0]

	mgr := ssl.NewCertbotManager()

	if err := mgr.CreateCertificate(domain, sslWildcard, sslDryRun); err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to create certificate")
	}

	if !sslDryRun {
		utils.Logger.Info().Msg("SSL certificate installed and Nginx configured")
	}
}

func runSSLRenew(cmd *cobra.Command, args []string) {
	mgr := ssl.NewCertbotManager()

	if err := mgr.RenewCertificates(sslDryRun); err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to renew certificates")
	}
}

func runSSLList(cmd *cobra.Command, args []string) {
	mgr := ssl.NewCertbotManager()

	certs, err := mgr.ListCertificates()
	if err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to list certificates")
	}

	if len(certs) == 0 {
		fmt.Println("No certificates found")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "DOMAIN\tEXPIRY\tDAYS LEFT")

	for _, cert := range certs {
		expiry, _ := mgr.GetExpiry(cert.Domain)
		daysLeft := int(time.Until(expiry).Hours() / 24)
		fmt.Fprintf(w, "%s\t%s\t%d\n", cert.Domain, expiry.Format("2006-01-02"), daysLeft)
	}

	w.Flush()
}

func runSSLRemove(cmd *cobra.Command, args []string) {
	domain := args[0]

	mgr := ssl.NewCertbotManager()

	if err := mgr.RemoveCertificate(domain); err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to remove certificate")
	}

	utils.Logger.Info().Str("domain", domain).Msg("Certificate removed")
}
