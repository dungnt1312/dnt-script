package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/dungnt/vps-cli/internal/backup"
	"github.com/dungnt/vps-cli/internal/utils"
)

var (
	backupSites string
	backupDBs   string
	backupAll   bool
)

var backupCmd = &cobra.Command{
	Use:   "backup",
	Short: "Manage backups",
}

var backupCreateCmd = &cobra.Command{
	Use:   "create [site]",
	Short: "Create backup",
	Run:   runBackupCreate,
}

var backupListCmd = &cobra.Command{
	Use:   "list",
	Short: "List backups",
	Run:   runBackupList,
}

var backupRestoreCmd = &cobra.Command{
	Use:   "restore <backup-file>",
	Short: "Restore from backup",
	Args:  cobra.ExactArgs(1),
	Run:   runBackupRestore,
}

var backupRemoveCmd = &cobra.Command{
	Use:   "remove <backup-file>",
	Short: "Remove backup",
	Args:  cobra.ExactArgs(1),
	Run:   runBackupRemove,
}

var backupCleanupCmd = &cobra.Command{
	Use:   "cleanup",
	Short: "Remove old backups based on retention policy",
	Run:   runBackupCleanup,
}

func init() {
	rootCmd.AddCommand(backupCmd)
	backupCmd.AddCommand(backupCreateCmd, backupListCmd, backupRestoreCmd, backupRemoveCmd, backupCleanupCmd)

	backupCreateCmd.Flags().StringVar(&backupSites, "sites", "", "Sites to backup (comma-separated or 'all')")
	backupCreateCmd.Flags().StringVar(&backupDBs, "databases", "", "Databases to backup (comma-separated or 'all')")
	backupCreateCmd.Flags().BoolVar(&backupAll, "all", false, "Backup all sites and databases")
}

func runBackupCreate(cmd *cobra.Command, args []string) {
	mgr, err := backup.NewManager(GetConfig())
	if err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to create backup manager")
	}

	opts := backup.BackupOptions{}

	if backupAll {
		opts.AllSites = true
		opts.AllDBs = true
	} else {
		if backupSites == "all" {
			opts.AllSites = true
		} else if backupSites != "" {
			opts.Sites = strings.Split(backupSites, ",")
		}

		if backupDBs == "all" {
			opts.AllDBs = true
		} else if backupDBs != "" {
			opts.Databases = strings.Split(backupDBs, ",")
		}
	}

	if len(args) > 0 {
		opts.Sites = []string{args[0]}
	}

	if !opts.AllSites && len(opts.Sites) == 0 && !opts.AllDBs && len(opts.Databases) == 0 {
		opts.AllSites = true
		opts.AllDBs = true
	}

	bkp, err := mgr.CreateBackup(opts)
	if err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to create backup")
	}

	fmt.Printf("Backup created: %s (%s)\n", bkp.Path, formatBackupSize(bkp.Size))
}

func runBackupList(cmd *cobra.Command, args []string) {
	mgr, err := backup.NewManager(GetConfig())
	if err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to create backup manager")
	}

	backups, err := mgr.ListBackups()
	if err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to list backups")
	}

	if len(backups) == 0 {
		fmt.Println("No backups found")
		return
	}

	sort.Slice(backups, func(i, j int) bool {
		return backups[i].CreatedAt.After(backups[j].CreatedAt)
	})

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "FILENAME\tCREATED\tSIZE")

	for _, b := range backups {
		fmt.Fprintf(w, "%s\t%s\t%s\n",
			b.Filename,
			b.CreatedAt.Format("2006-01-02 15:04"),
			formatBackupSize(b.Size),
		)
	}

	w.Flush()
}

func runBackupRestore(cmd *cobra.Command, args []string) {
	backupFile := args[0]

	mgr, err := backup.NewManager(GetConfig())
	if err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to create backup manager")
	}

	if _, err := os.Stat(backupFile); os.IsNotExist(err) {
		backupFile = filepath.Join("/var/backups/vps-cli", backupFile)
	}

	if err := mgr.RestoreBackup(backupFile); err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to restore backup")
	}

	utils.Logger.Info().Msg("Backup restored successfully")
}

func runBackupRemove(cmd *cobra.Command, args []string) {
	filename := args[0]

	mgr, err := backup.NewManager(GetConfig())
	if err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to create backup manager")
	}

	if err := mgr.RemoveBackup(filename); err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to remove backup")
	}

	utils.Logger.Info().Str("backup", filename).Msg("Backup removed")
}

func runBackupCleanup(cmd *cobra.Command, args []string) {
	mgr, err := backup.NewManager(GetConfig())
	if err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to create backup manager")
	}

	removed, err := mgr.Cleanup()
	if err != nil {
		utils.Logger.Fatal().Err(err).Msg("Failed to cleanup backups")
	}

	fmt.Printf("Removed %d old backup(s)\n", removed)
}

func formatBackupSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
