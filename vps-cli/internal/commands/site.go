package commands

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/dungnt/vps-cli/internal/site"
	"github.com/dungnt/vps-cli/internal/utils"
)

var (
	sitePHP   string
	siteNode  bool
	siteGo    bool
	sitePort  int
	siteMySQL bool
)

var siteCmd = &cobra.Command{
	Use:   "site",
	Short: "Manage websites",
}

var siteCreateCmd = &cobra.Command{
	Use:   "create <domain>",
	Short: "Create a new website",
	Args:  cobra.ExactArgs(1),
	Run:   runSiteCreate,
}

var siteListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all websites",
	Run:   runSiteList,
}

var siteRemoveCmd = &cobra.Command{
	Use:   "remove <domain>",
	Short: "Remove a website",
	Args:  cobra.ExactArgs(1),
	Run:   runSiteRemove,
}

var siteEnableCmd = &cobra.Command{
	Use:   "enable <domain>",
	Short: "Enable a website",
	Args:  cobra.ExactArgs(1),
	Run:   runSiteEnable,
}

var siteDisableCmd = &cobra.Command{
	Use:   "disable <domain>",
	Short: "Disable a website",
	Args:  cobra.ExactArgs(1),
	Run:   runSiteDisable,
}

func init() {
	rootCmd.AddCommand(siteCmd)
	siteCmd.AddCommand(siteCreateCmd, siteListCmd, siteRemoveCmd, siteEnableCmd, siteDisableCmd)

	siteCreateCmd.Flags().StringVar(&sitePHP, "php", "", "PHP version (e.g., 8.2)")
	siteCreateCmd.Flags().BoolVar(&siteNode, "node", false, "Node.js site")
	siteCreateCmd.Flags().BoolVar(&siteGo, "go", false, "Go site")
	siteCreateCmd.Flags().IntVar(&sitePort, "port", 0, "Port for Node/Go apps")
	siteCreateCmd.Flags().BoolVar(&siteMySQL, "mysql", false, "Create MySQL database")
}

func runSiteCreate(cmd *cobra.Command, args []string) {
	domain := args[0]

	mgr, err := site.NewManager(GetConfig())
	if err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to create site manager")
	}

	switch {
	case sitePHP != "":
		if err := mgr.CreatePHPSite(domain, sitePHP, siteMySQL); err != nil {
			utils.Logger.Fatal().Err(err).Msg("Failed to create PHP site")
		}
		utils.Logger.Info().Str("domain", domain).Msg("PHP site created successfully")

	case siteNode:
		port := sitePort
		if port == 0 {
			port = 3000
		}
		if err := mgr.CreateNodeSite(domain, port); err != nil {
			utils.Logger.Fatal().Err(err).Msg("Failed to create Node.js site")
		}
		utils.Logger.Info().Str("domain", domain).Msg("Node.js site created successfully")

	case siteGo:
		port := sitePort
		if port == 0 {
			port = 8080
		}
		if err := mgr.CreateGoSite(domain, port); err != nil {
			utils.Logger.Fatal().Err(err).Msg("Failed to create Go site")
		}
		utils.Logger.Info().Str("domain", domain).Msg("Go site created successfully")

	default:
		utils.Logger.Error().Msg("Specify site type: --php, --node, or --go")
		cmd.Help()
	}
}

func runSiteList(cmd *cobra.Command, args []string) {
	mgr, err := site.NewManager(GetConfig())
	if err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to create site manager")
	}

	domains, sites := mgr.ListSites()

	if len(domains) == 0 {
		fmt.Println("No sites configured")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "DOMAIN\tTYPE\tSSL\tROOT")

	for _, domain := range domains {
		s := sites[domain]
		fmt.Fprintf(w, "%s\t%s\t%v\t%s\n", domain, s.Type, s.SSL, s.Root)
	}

	w.Flush()
}

func runSiteRemove(cmd *cobra.Command, args []string) {
	domain := args[0]

	mgr, err := site.NewManager(GetConfig())
	if err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to create site manager")
	}

	if err := mgr.RemoveSite(domain); err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to remove site")
	}

	utils.Logger.Info().Str("domain", domain).Msg("Site removed successfully")
}

func runSiteEnable(cmd *cobra.Command, args []string) {
	domain := args[0]

	cfg := GetConfig()
	mgr := site.NewNginxManager(cfg.Nginx.SitesAvailable, cfg.Nginx.SitesEnabled)

	if err := mgr.Enable(domain); err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to enable site")
	}

	utils.Logger.Info().Str("domain", domain).Msg("Site enabled successfully")
}

func runSiteDisable(cmd *cobra.Command, args []string) {
	domain := args[0]

	cfg := GetConfig()
	mgr := site.NewNginxManager(cfg.Nginx.SitesAvailable, cfg.Nginx.SitesEnabled)

	if err := mgr.Disable(domain); err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to disable site")
	}

	utils.Logger.Info().Str("domain", domain).Msg("Site disabled successfully")
}
