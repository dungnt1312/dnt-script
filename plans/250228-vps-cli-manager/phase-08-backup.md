# Phase 8: Backup

## Overview

**Priority:** P2  
**Status:** Pending  
**Effort:** 8h

Backup and restore for sites, databases, and configurations.

## Key Insights

- Local backups first, S3 later
- tar for files, mysqldump for databases
- Retention policy prevents disk exhaustion
- Simple restoration process

## Requirements

### Functional

```
vps backup create [--sites=all] [--dbs=all]
vps backup create myapp.com
vps backup create --sites=myapp.com --dbs=myapp_db
vps backup list
vps backup restore <backup-file>
vps backup remove <backup-file>
vps backup cleanup              # Apply retention policy
```

### Non-Functional

- Compressed archives (tar.gz)
- Timestamped filenames
- Configurable retention
- Progress indication

## Architecture

```
internal/
├── commands/
│   └── backup.go             # Backup command
├── backup/
│   └── manager.go            # Backup operations
```

## Related Code Files

| File | Action | Description |
|------|--------|-------------|
| internal/commands/backup.go | Create | Backup command |
| internal/backup/manager.go | Create | Backup manager |

## Implementation Steps

### 1. Implement Backup Manager (4h)

**internal/backup/manager.go:**
```go
package backup

import (
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "time"
    
    "github.com/yourusername/vps-cli/internal/config"
    "github.com/yourusername/vps-cli/internal/utils"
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
    
    // Ensure backup directory exists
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
    Type      string // full, site, db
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
    
    // Create temp directory for backup contents
    tempDir, err := os.MkdirTemp("", "vps-backup-*")
    if err != nil {
        return nil, err
    }
    defer os.RemoveAll(tempDir)
    
    // Backup sites
    sitesToBackup := opts.Sites
    if opts.AllSites {
        sitesToBackup = m.sitesCfg.ListSites()
    }
    
    for _, domain := range sitesToBackup {
        if err := m.backupSite(tempDir, domain); err != nil {
            utils.Logger.Warn().Err(err).Str("site", domain).Msg("Failed to backup site")
        }
    }
    
    // Backup databases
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
    
    // Backup configs
    if err := m.backupConfigs(tempDir); err != nil {
        utils.Logger.Warn().Err(err).Msg("Failed to backup configs")
    }
    
    // Create tarball
    if err := m.createTarball(tempDir, backupPath); err != nil {
        return nil, err
    }
    
    // Get file info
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
    
    // Copy site files
    srcDir := site.Root
    if _, err := os.Stat(srcDir); err == nil {
        result, err := utils.Run("cp", "-r", srcDir+"/.", siteDir+"/")
        if err != nil {
            return fmt.Errorf("copy failed: %w, %s", err, result.Stderr)
        }
    }
    
    // Backup Nginx config
    nginxConf := filepath.Join("/etc/nginx/sites-available", domain)
    if _, err := os.Stat(nginxConf); err == nil {
        os.MkdirAll(filepath.Join(siteDir, "config"), 0755)
        utils.Run("cp", nginxConf, filepath.Join(siteDir, "config", "nginx.conf"))
    }
    
    // Backup PHP-FPM pool if applicable
    if site.Type == "php" && site.PHPVersion != "" {
        fpmConf := filepath.Join("/etc/php", site.PHPVersion, "fpm/pool.d", domain+".conf")
        if _, err := os.Stat(fpmConf); err == nil {
            utils.Run("cp", fpmConf, filepath.Join(siteDir, "config", "php-fpm.conf"))
        }
    }
    
    // Save site metadata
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
    
    // Get credentials
    var cmd string
    credMgr, err := config.LoadCredentials()
    if err == nil {
        if cred, ok := credMgr.GetCredential(dbName); ok {
            cmd = fmt.Sprintf("mysqldump -u %s -p'%s' %s | gzip > %s",
                cred.User, cred.Password, dbName, dumpPath)
        }
    }
    
    if cmd == "" {
        cmd = fmt.Sprintf("mysqldump %s | gzip > %s", dbName, dumpPath)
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
    
    // Backup vps-cli configs
    utils.Run("cp", "-r", config.ConfigDir, configDir+"/vps-cli")
    
    // Backup Nginx configs
    utils.Run("cp", "-r", "/etc/nginx", configDir+"/nginx")
    
    // Backup PHP configs if exist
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
        
        // Parse timestamp from filename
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
    
    // Sort by date descending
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
    
    // Create temp directory
    tempDir, err := os.MkdirTemp("", "vps-restore-*")
    if err != nil {
        return err
    }
    defer os.RemoveAll(tempDir)
    
    // Extract backup
    utils.Logger.Info().Msg("Extracting backup...")
    if _, err := utils.Run("tar", "-xzf", backupPath, "-C", tempDir); err != nil {
        return fmt.Errorf("failed to extract backup: %w", err)
    }
    
    // Restore sites
    sitesDir := filepath.Join(tempDir, "sites")
    if entries, err := os.ReadDir(sitesDir); err == nil {
        for _, entry := range entries {
            if entry.IsDir() {
                m.restoreSite(filepath.Join(sitesDir, entry.Name()), entry.Name())
            }
        }
    }
    
    // Restore databases
    dbsDir := filepath.Join(tempDir, "databases")
    if entries, err := os.ReadDir(dbsDir); err == nil {
        for _, entry := range entries {
            if strings.HasSuffix(entry.Name(), ".sql.gz") {
                dbName := strings.TrimSuffix(entry.Name(), ".sql.gz")
                m.restoreDatabase(filepath.Join(dbsDir, entry.Name()), dbName)
            }
        }
    }
    
    // Reload services
    utils.Run("systemctl", "reload", "nginx")
    
    utils.Logger.Info().Msg("Backup restored successfully")
    return nil
}

func (m *Manager) restoreSite(siteDir, domain string) error {
    utils.Logger.Info().Str("site", domain).Msg("Restoring site")
    
    // Read metadata
    metaPath := filepath.Join(siteDir, "site.yaml")
    data, err := os.ReadFile(metaPath)
    if err != nil {
        return err
    }
    
    var site config.Site
    if err := yaml.Unmarshal(data, &site); err != nil {
        return err
    }
    
    // Restore files
    filesDir := siteDir
    if _, err := os.Stat(filepath.Join(siteDir, "public")); err == nil {
        filesDir = filepath.Join(siteDir, "public")
    }
    
    // Create site root if not exists
    os.MkdirAll(site.Root, 0755)
    
    // Copy files
    utils.Run("cp", "-r", filesDir+"/.", site.Root)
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

func (m *Manager) GetBackupInfo(filename string) (*Backup, error) {
    path := filepath.Join(m.backupDir, filename)
    
    info, err := os.Stat(path)
    if err != nil {
        return nil, err
    }
    
    timestampStr := strings.TrimPrefix(filename, "backup_")
    timestampStr = strings.TrimSuffix(timestampStr, ".tar.gz")
    createdAt, _ := time.Parse("20060102_150405", timestampStr)
    
    return &Backup{
        Filename:  filename,
        Path:      path,
        Size:      info.Size(),
        CreatedAt: createdAt,
        Type:      "full",
    }, nil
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
```

### 2. Create Backup Command (2h)

**internal/commands/backup.go:**
```go
package commands

import (
    "fmt"
    "os"
    "text/tabwriter"
    
    "github.com/spf13/cobra"
    
    "github.com/yourusername/vps-cli/internal/backup"
    "github.com/yourusername/vps-cli/internal/utils"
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
    
    // If site specified as positional arg
    if len(args) > 0 {
        opts.Sites = []string{args[0]}
    }
    
    // Default to all if nothing specified
    if !opts.AllSites && len(opts.Sites) == 0 && !opts.AllDBs && len(opts.Databases) == 0 {
        opts.AllSites = true
        opts.AllDBs = true
    }
    
    bkp, err := mgr.CreateBackup(opts)
    if err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to create backup")
    }
    
    fmt.Printf("Backup created: %s (%s)\n", bkp.Path, formatSize(bkp.Size))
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
    
    w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
    fmt.Fprintln(w, "FILENAME\tCREATED\tSIZE")
    
    for _, b := range backups {
        fmt.Fprintf(w, "%s\t%s\t%s\n",
            b.Filename,
            b.CreatedAt.Format("2006-01-02 15:04"),
            formatSize(b.Size),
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
    
    // Check if just filename or full path
    if _, err := os.Stat(backupFile); os.IsNotExist(err) {
        // Try in backup directory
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
```

### 3. Add Scheduled Backup (1h)

Create systemd timer for automatic backups:

```go
func SetupAutoBackup(hour int) error {
    utils.Logger.Info().Int("hour", hour).Msg("Setting up automatic backup")
    
    // Create backup script
    script := fmt.Sprintf(`#!/bin/bash
/usr/local/bin/vps backup create --all
/usr/local/bin/vps backup cleanup
`, hour)
    
    scriptPath := "/usr/local/bin/vps-auto-backup"
    if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
        return err
    }
    
    // Create systemd service
    service := `[Unit]
Description=VPS CLI Auto Backup
After=network.target

[Service]
Type=oneshot
ExecStart=/usr/local/bin/vps-auto-backup

[Install]
WantedBy=multi-user.target
`
    if err := os.WriteFile("/etc/systemd/system/vps-backup.service", []byte(service), 0644); err != nil {
        return err
    }
    
    // Create systemd timer
    timer := fmt.Sprintf(`[Unit]
Description=VPS CLI Auto Backup Timer

[Timer]
OnCalendar=*-*-* %02d:00:00
Persistent=true

[Install]
WantedBy=timers.target
`, hour)
    
    if err := os.WriteFile("/etc/systemd/system/vps-backup.timer", []byte(timer), 0644); err != nil {
        return err
    }
    
    // Enable timer
    utils.Run("systemctl", "daemon-reload")
    utils.Run("systemctl", "enable", "vps-backup.timer")
    utils.Run("systemctl", "start", "vps-backup.timer")
    
    utils.Logger.Info().Msg("Automatic backup scheduled")
    return nil
}
```

## Todo List

- [ ] Implement backup manager
- [ ] Implement site backup/restore
- [ ] Implement database backup/restore
- [ ] Create backup commands
- [ ] Implement retention policy
- [ ] Add automatic backup scheduling
- [ ] Test backup and restore

## Success Criteria

- [ ] `vps backup create` creates full backup of all sites and databases
- [ ] `vps backup create --sites=all --dbs=all` explicit all backup
- [ ] `vps backup create myapp.com` backs up specific site
- [ ] `vps backup list` shows all backups with dates and sizes
- [ ] `vps backup restore backup_xxx.tar.gz` restores from backup
- [ ] `vps backup remove backup_xxx.tar.gz` removes backup
- [ ] `vps backup cleanup` removes old backups based on retention
- [ ] Backups are compressed tarballs
- [ ] Configs included in backup

## Risk Assessment

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| Disk full | Medium | Medium | Retention policy, size checks |
| Backup corruption | Low | High | Verify after creation |
| Restore overwrites data | Medium | High | Warn user, require confirmation |
| Large backup timeout | Low | Low | Compression, streaming |

## Completion

This completes the VPS CLI Manager implementation plan. All 8 phases cover the core functionality for a functional VPS management CLI.

**Summary:**
- Phase 1-2: Foundation (setup, installers)
- Phase 3-4: Web serving (sites, SSL)
- Phase 5-6: Data & monitoring (database, status)
- Phase 7-8: Protection (security, backup)
