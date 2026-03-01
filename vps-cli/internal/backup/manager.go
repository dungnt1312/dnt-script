package backup

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/dungnt/vps-cli/internal/config"
	"github.com/dungnt/vps-cli/internal/utils"
)

type Manager struct {
	backupDir     string
	retentionDays int
	sitesCfg      *config.SitesConfig
}

func NewManager(cfg *config.Config) (*Manager, error) {
	sitesCfg, err := config.LoadSites()
	if err != nil {
		return nil, err
	}

	backupDir := cfg.Backup.Path
	if backupDir == "" {
		backupDir = "/var/backups/vps-cli"
	}

	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return nil, err
	}

	return &Manager{
		backupDir:     backupDir,
		retentionDays: cfg.Backup.RetentionDays,
		sitesCfg:      sitesCfg,
	}, nil
}

type Backup struct {
	Filename  string
	Path      string
	Size      int64
	CreatedAt time.Time
	Type      string
}

type BackupOptions struct {
	Sites     []string
	Databases []string
	AllSites  bool
	AllDBs    bool
}

func (m *Manager) CreateBackup(opts BackupOptions) (*Backup, error) {
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("backup_%s.tar.gz", timestamp)
	backupPath := filepath.Join(m.backupDir, filename)

	utils.Logger.Info().Str("path", backupPath).Msg("Creating backup")

	tempDir, err := os.MkdirTemp("", "vps-backup-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tempDir)

	sitesToBackup := opts.Sites
	if opts.AllSites {
		sitesToBackup = m.sitesCfg.ListSites()
	}

	for _, domain := range sitesToBackup {
		if err := m.backupSite(tempDir, domain); err != nil {
			utils.Logger.Warn().Err(err).Str("site", domain).Msg("Failed to backup site")
		}
	}

	dbsToBackup := opts.Databases
	if opts.AllDBs {
		for _, site := range m.sitesCfg.Sites {
			if site.Database != "" {
				dbsToBackup = append(dbsToBackup, site.Database)
			}
		}
	}

	for _, db := range dbsToBackup {
		if err := m.backupDatabase(tempDir, db); err != nil {
			utils.Logger.Warn().Err(err).Str("db", db).Msg("Failed to backup database")
		}
	}

	if err := m.backupConfigs(tempDir); err != nil {
		utils.Logger.Warn().Err(err).Msg("Failed to backup configs")
	}

	if err := m.createTarball(tempDir, backupPath); err != nil {
		return nil, err
	}

	info, _ := os.Stat(backupPath)

	backup := &Backup{
		Filename:  filename,
		Path:      backupPath,
		Size:      info.Size(),
		CreatedAt: time.Now(),
		Type:      "full",
	}

	utils.Logger.Info().
		Str("path", backupPath).
		Str("size", formatSize(backup.Size)).
		Msg("Backup created successfully")

	return backup, nil
}

func (m *Manager) backupSite(tempDir, domain string) error {
	site, ok := m.sitesCfg.GetSite(domain)
	if !ok {
		return fmt.Errorf("site not found: %s", domain)
	}

	utils.Logger.Info().Str("site", domain).Msg("Backing up site")

	siteDir := filepath.Join(tempDir, "sites", domain)
	if err := os.MkdirAll(siteDir, 0755); err != nil {
		return err
	}

	srcDir := site.Root
	if _, err := os.Stat(srcDir); err == nil {
		if _, err := utils.Run("cp", "-r", srcDir+"/.", siteDir+"/"); err != nil {
			return fmt.Errorf("copy failed: %w", err)
		}
	}

	nginxConf := filepath.Join("/etc/nginx/sites-available", domain)
	if _, err := os.Stat(nginxConf); err == nil {
		os.MkdirAll(filepath.Join(siteDir, "config"), 0755)
		utils.Run("cp", nginxConf, filepath.Join(siteDir, "config", "nginx.conf"))
	}

	if site.Type == "php" && site.PHPVersion != "" {
		fpmConf := filepath.Join("/etc/php", site.PHPVersion, "fpm/pool.d", domain+".conf")
		if _, err := os.Stat(fpmConf); err == nil {
			utils.Run("cp", fpmConf, filepath.Join(siteDir, "config", "php-fpm.conf"))
		}
	}

	metaPath := filepath.Join(siteDir, "site.yaml")
	data, _ := yaml.Marshal(site)
	os.WriteFile(metaPath, data, 0644)

	return nil
}

func (m *Manager) backupDatabase(tempDir, dbName string) error {
	utils.Logger.Info().Str("database", dbName).Msg("Backing up database")

	dbDir := filepath.Join(tempDir, "databases")
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return err
	}

	dumpPath := filepath.Join(dbDir, dbName+".sql.gz")

	var cmd string
	credMgr, err := config.LoadCredentials()
	if err == nil {
		cmd = fmt.Sprintf("mysqldump %s | gzip > %s", dbName, dumpPath)
	} else {
		if cred, ok := credMgr.GetCredential(dbName); ok {
			cmd = fmt.Sprintf("mysqldump -u %s -p'%s' %s | gzip > %s",
				cred.User, cred.Password, dbName, dumpPath)
		} else {
			cmd = fmt.Sprintf("mysqldump %s | gzip > %s", dbName, dumpPath)
		}
	}

	_, err = utils.RunShell(cmd)
	return err
}

func (m *Manager) backupConfigs(tempDir string) error {
	utils.Logger.Info().Msg("Backing up configurations")

	configDir := filepath.Join(tempDir, "configs")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return err
	}

	utils.Run("cp", "-r", config.ConfigDir, configDir+"/vps-cli")
	utils.Run("cp", "-r", "/etc/nginx", configDir+"/nginx")

	for _, version := range []string{"8.1", "8.2", "8.3"} {
		phpDir := fmt.Sprintf("/etc/php/%s", version)
		if _, err := os.Stat(phpDir); err == nil {
			utils.Run("cp", "-r", phpDir, configDir+"/php"+version)
		}
	}

	return nil
}

func (m *Manager) createTarball(srcDir, destPath string) error {
	_, err := utils.Run("tar", "-czf", destPath, "-C", srcDir, ".")
	return err
}

func (m *Manager) ListBackups() ([]Backup, error) {
	entries, err := os.ReadDir(m.backupDir)
	if err != nil {
		return nil, err
	}

	var backups []Backup
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "backup_") || !strings.HasSuffix(entry.Name(), ".tar.gz") {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		timestampStr := strings.TrimPrefix(entry.Name(), "backup_")
		timestampStr = strings.TrimSuffix(timestampStr, ".tar.gz")

		createdAt, _ := time.Parse("20060102_150405", timestampStr)

		backups = append(backups, Backup{
			Filename:  entry.Name(),
			Path:      filepath.Join(m.backupDir, entry.Name()),
			Size:      info.Size(),
			CreatedAt: createdAt,
			Type:      "full",
		})
	}

	sort.Slice(backups, func(i, j int) bool {
		return backups[i].CreatedAt.After(backups[j].CreatedAt)
	})

	return backups, nil
}

func (m *Manager) RestoreBackup(backupPath string) error {
	utils.Logger.Info().Str("backup", backupPath).Msg("Restoring backup")

	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return fmt.Errorf("backup file not found: %s", backupPath)
	}

	tempDir, err := os.MkdirTemp("", "vps-restore-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tempDir)

	utils.Logger.Info().Msg("Extracting backup...")
	if _, err := utils.Run("tar", "-xzf", backupPath, "-C", tempDir); err != nil {
		return fmt.Errorf("failed to extract backup: %w", err)
	}

	sitesDir := filepath.Join(tempDir, "sites")
	if entries, err := os.ReadDir(sitesDir); err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				m.restoreSite(filepath.Join(sitesDir, entry.Name()), entry.Name())
			}
		}
	}

	dbsDir := filepath.Join(tempDir, "databases")
	if entries, err := os.ReadDir(dbsDir); err == nil {
		for _, entry := range entries {
			if strings.HasSuffix(entry.Name(), ".sql.gz") {
				dbName := strings.TrimSuffix(entry.Name(), ".sql.gz")
				m.restoreDatabase(filepath.Join(dbsDir, entry.Name()), dbName)
			}
		}
	}

	utils.Run("systemctl", "reload", "nginx")

	utils.Logger.Info().Msg("Backup restored successfully")
	return nil
}

func (m *Manager) restoreSite(siteDir, domain string) error {
	utils.Logger.Info().Str("site", domain).Msg("Restoring site")

	metaPath := filepath.Join(siteDir, "site.yaml")
	data, err := os.ReadFile(metaPath)
	if err != nil {
		return err
	}

	var site config.Site
	if err := yaml.Unmarshal(data, &site); err != nil {
		return err
	}

	os.MkdirAll(site.Root, 0755)
	utils.Run("cp", "-r", siteDir+"/.", site.Root)
	utils.Run("chown", "-R", "www-data:www-data", site.Root)

	return nil
}

func (m *Manager) restoreDatabase(dumpPath, dbName string) error {
	utils.Logger.Info().Str("database", dbName).Msg("Restoring database")

	cmd := fmt.Sprintf("gunzip -c %s | mysql %s", dumpPath, dbName)
	_, err := utils.RunShell(cmd)
	return err
}

func (m *Manager) RemoveBackup(filename string) error {
	path := filepath.Join(m.backupDir, filename)
	return os.Remove(path)
}

func (m *Manager) Cleanup() (int, error) {
	utils.Logger.Info().Msg("Cleaning up old backups")

	backups, err := m.ListBackups()
	if err != nil {
		return 0, err
	}

	cutoff := time.Now().AddDate(0, 0, -m.retentionDays)
	removed := 0

	for _, backup := range backups {
		if backup.CreatedAt.Before(cutoff) {
			utils.Logger.Info().Str("backup", backup.Filename).Msg("Removing old backup")
			if err := os.Remove(backup.Path); err == nil {
				removed++
			}
		}
	}

	utils.Logger.Info().Int("removed", removed).Msg("Cleanup complete")
	return removed, nil
}

func formatSize(bytes int64) string {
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
