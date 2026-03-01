# Phase 8: Backup

## Overview
- **Priority:** P2
- **Status:** Pending
- **Effort:** 2h
- **Depends on:** Phase 1, Phase 3, Phase 4

Implement `vps backup` command for creating and restoring backups.

## Key Insights
- tar for file archives
- mysqldump for databases
- Store in /var/backups/vps-cli/
- Timestamp in filename for versioning

## Requirements

### Functional
- `vps backup create --sites=all --dbs=all` - Full backup
- `vps backup create myapp.com` - Single site backup
- `vps backup list` - List backup files
- `vps backup restore backup-2024-02-28.tar.gz` - Restore

### Non-Functional
- Atomic operations
- Progress indication
- Verify backup integrity
- Space management (old backup rotation)

## Architecture

```
vps backup <action> [flags]
     │
     ▼
internal/commands/backup.go
     │
     ▼
internal/services/backup.go
     │
     ├── tar (files)
     ├── mysqldump (databases)
     └── /var/backups/vps-cli/
```

## Related Code Files

### Create
| File | Purpose |
|------|---------|
| `internal/commands/backup.go` | Backup command definition |
| `internal/services/backup.go` | Backup management logic |

## Implementation Steps

### 8.1 Backup Command (30min)
File: `internal/commands/backup.go`
```go
package commands

import (
    "github.com/spf13/cobra"
    "github.com/yourusername/vps-cli/internal/services"
)

var (
    backupAllSites bool
    backupAllDbs   bool
)

var backupCmd = &cobra.Command{
    Use:   "backup",
    Short: "Backup management",
}

var backupCreateCmd = &cobra.Command{
    Use:   "create [site]",
    Short: "Create backup",
    Long:  "Create backup of sites and databases. Use --sites=all --dbs=all for full backup.",
    Run: func(cmd *cobra.Command, args []string) {
        site := ""
        if len(args) > 0 {
            site = args[0]
        }
        services.CreateBackup(site, backupAllSites, backupAllDbs, dryRun)
    },
}

var backupListCmd = &cobra.Command{
    Use:   "list",
    Short: "List backups",
    Run: func(cmd *cobra.Command, args []string) {
        services.ListBackups()
    },
}

var backupRestoreCmd = &cobra.Command{
    Use:   "restore <file>",
    Short: "Restore from backup",
    Args:  cobra.ExactArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        services.RestoreBackup(args[0], dryRun)
    },
}

func init() {
    rootCmd.AddCommand(backupCmd)
    backupCmd.AddCommand(backupCreateCmd, backupListCmd, backupRestoreCmd)
    
    backupCreateCmd.Flags().BoolVar(&backupAllSites, "sites", false, "Backup all sites")
    backupCreateCmd.Flags().BoolVar(&backupAllDbs, "dbs", false, "Backup all databases")
}
```

### 8.2 Backup Service (1.5h)
File: `internal/services/backup.go`
```go
package services

import (
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "time"
    "github.com/spf13/viper"
    "github.com/yourusername/vps-cli/pkg/utils"
    "github.com/rs/zerolog/log"
)

const backupDir = "/var/backups/vps-cli"

// CreateBackup creates a backup archive
func CreateBackup(site string, allSites, allDbs, dryRun bool) error {
    utils.RequireRoot()
    
    // Ensure backup dir exists
    os.MkdirAll(backupDir, 0755)
    
    timestamp := time.Now().Format("2006-01-02-150405")
    
    var sitesToBackup []string
    var dbsToBackup []string
    
    if site != "" {
        // Single site backup
        sitesToBackup = []string{site}
        // Find associated DB
        siteConfig := loadSiteConfig(site)
        if siteConfig.Database != "" {
            dbsToBackup = []string{siteConfig.Database}
        }
    } else {
        if allSites {
            sitesToBackup = getAllSites()
        }
        if allDbs {
            dbsToBackup = getAllDatabases()
        }
    }
    
    if len(sitesToBackup) == 0 && len(dbsToBackup) == 0 {
        return fmt.Errorf("nothing to backup. Use --sites and/or --dbs flags")
    }
    
    backupName := fmt.Sprintf("backup-%s", timestamp)
    if site != "" {
        backupName = fmt.Sprintf("backup-%s-%s", site, timestamp)
    }
    
    log.Info().
        Strs("sites", sitesToBackup).
        Strs("databases", dbsToBackup).
        Msg("Creating backup")
    
    if dryRun {
        log.Info().Msgf("[DRY-RUN] Would create: %s.tar.gz", backupName)
        return nil
    }
    
    // Create temp directory
    tempDir := filepath.Join(os.TempDir(), backupName)
    os.MkdirAll(tempDir, 0755)
    defer os.RemoveAll(tempDir)
    
    // Backup sites (web root + nginx config)
    for _, s := range sitesToBackup {
        backupSite(s, tempDir)
    }
    
    // Backup databases
    for _, db := range dbsToBackup {
        backupDatabase(db, tempDir)
    }
    
    // Create tarball
    archivePath := filepath.Join(backupDir, backupName+".tar.gz")
    exec.Run("tar", "-czf", archivePath, "-C", filepath.Dir(tempDir), filepath.Base(tempDir))
    
    log.Info().Str("path", archivePath).Msg("Backup created successfully")
    
    // Show file info
    info, _ := os.Stat(archivePath)
    fmt.Printf("Backup size: %s\n", formatBytes(uint64(info.Size())))
    
    return nil
}

func backupSite(site, tempDir string) {
    siteDir := filepath.Join(tempDir, "sites", site)
    os.MkdirAll(siteDir, 0755)
    
    // Copy web root
    webRoot := fmt.Sprintf("/var/www/%s", site)
    if _, err := os.Stat(webRoot); err == nil {
        exec.Run("cp", "-r", webRoot, filepath.Join(siteDir, "www"))
    }
    
    // Copy nginx config
    nginxConf := fmt.Sprintf("/etc/nginx/sites-available/%s.conf", site)
    if _, err := os.Stat(nginxConf); err == nil {
        exec.Run("cp", nginxConf, filepath.Join(siteDir, "nginx.conf"))
    }
    
    // Copy site config
    siteConf := filepath.Join(viper.GetString("sites_dir"), site+".yaml")
    if _, err := os.Stat(siteConf); err == nil {
        exec.Run("cp", siteConf, filepath.Join(siteDir, "site.yaml"))
    }
    
    log.Info().Str("site", site).Msg("Site backed up")
}

func backupDatabase(db, tempDir string) {
    dbDir := filepath.Join(tempDir, "databases")
    os.MkdirAll(dbDir, 0755)
    
    dumpPath := filepath.Join(dbDir, db+".sql")
    
    rootPass := viper.GetString("mysql_root_password")
    output, err := exec.Run("mysqldump", "-u", "root", 
        fmt.Sprintf("-p%s", rootPass), "--single-transaction", db)
    
    if err != nil {
        log.Error().Err(err).Str("db", db).Msg("Failed to backup database")
        return
    }
    
    os.WriteFile(dumpPath, []byte(output), 0644)
    log.Info().Str("database", db).Msg("Database backed up")
}

// ListBackups shows all backups
func ListBackups() {
    files, err := filepath.Glob(filepath.Join(backupDir, "backup-*.tar.gz"))
    if err != nil || len(files) == 0 {
        fmt.Println("No backups found")
        return
    }
    
    fmt.Println("Available Backups:")
    fmt.Println("==================")
    
    for _, f := range files {
        info, _ := os.Stat(f)
        name := filepath.Base(f)
        size := formatBytes(uint64(info.Size()))
        modTime := info.ModTime().Format("2006-01-02 15:04")
        
        fmt.Printf("%s  %s  %s\n", name, size, modTime)
    }
}

// RestoreBackup restores from a backup archive
func RestoreBackup(backupFile string, dryRun bool) error {
    utils.RequireRoot()
    
    // Resolve path
    if !strings.HasPrefix(backupFile, "/") {
        backupFile = filepath.Join(backupDir, backupFile)
    }
    
    if _, err := os.Stat(backupFile); os.IsNotExist(err) {
        return fmt.Errorf("backup file not found: %s", backupFile)
    }
    
    if !utils.Confirm(fmt.Sprintf("Restore from %s? This will overwrite existing files!", filepath.Base(backupFile))) {
        return nil
    }
    
    if dryRun {
        log.Info().Msgf("[DRY-RUN] Would restore from: %s", backupFile)
        return nil
    }
    
    // Extract to temp
    tempDir := filepath.Join(os.TempDir(), "restore-"+time.Now().Format("20060102150405"))
    os.MkdirAll(tempDir, 0755)
    defer os.RemoveAll(tempDir)
    
    exec.Run("tar", "-xzf", backupFile, "-C", tempDir)
    
    // Find extracted directory
    subdirs, _ := filepath.Glob(filepath.Join(tempDir, "backup-*"))
    if len(subdirs) == 0 {
        return fmt.Errorf("invalid backup format")
    }
    
    extractDir := subdirs[0]
    
    // Restore sites
    sitesDir := filepath.Join(extractDir, "sites")
    if _, err := os.Stat(sitesDir); err == nil {
        restoreSites(sitesDir)
    }
    
    // Restore databases
    dbsDir := filepath.Join(extractDir, "databases")
    if _, err := os.Stat(dbsDir); err == nil {
        restoreDatabases(dbsDir)
    }
    
    // Reload nginx
    exec.Run("nginx", "-t") && exec.Run("systemctl", "reload", "nginx")
    
    log.Info().Msg("Restore completed successfully")
    return nil
}

func restoreSites(sitesDir string) {
    sites, _ := os.ReadDir(sitesDir)
    
    for _, site := range sites {
        if !site.IsDir() {
            continue
        }
        
        siteName := site.Name()
        sitePath := filepath.Join(sitesDir, siteName)
        
        log.Info().Str("site", siteName).Msg("Restoring site")
        
        // Restore web root
        wwwPath := filepath.Join(sitePath, "www")
        if _, err := os.Stat(wwwPath); err == nil {
            destPath := fmt.Sprintf("/var/www/%s", siteName)
            os.RemoveAll(destPath)
            exec.Run("cp", "-r", wwwPath, destPath)
        }
        
        // Restore nginx config
        nginxPath := filepath.Join(sitePath, "nginx.conf")
        if _, err := os.Stat(nginxPath); err == nil {
            exec.Run("cp", nginxPath, fmt.Sprintf("/etc/nginx/sites-available/%s.conf", siteName))
        }
        
        // Restore site config
        siteConfPath := filepath.Join(sitePath, "site.yaml")
        if _, err := os.Stat(siteConfPath); err == nil {
            exec.Run("cp", siteConfPath, 
                filepath.Join(viper.GetString("sites_dir"), siteName+".yaml"))
        }
    }
}

func restoreDatabases(dbsDir string) {
    rootPass := viper.GetString("mysql_root_password")
    
    files, _ := filepath.Glob(filepath.Join(dbsDir, "*.sql"))
    
    for _, f := range files {
        dbName := strings.TrimSuffix(filepath.Base(f), ".sql")
        
        log.Info().Str("database", dbName).Msg("Restoring database")
        
        // Create database if not exists
        exec.RunWithInput(fmt.Sprintf("CREATE DATABASE IF NOT EXISTS %s;", dbName),
            "mysql", "-u", "root", fmt.Sprintf("-p%s", rootPass))
        
        // Import
        content, _ := os.ReadFile(f)
        exec.RunWithInput(string(content),
            "mysql", "-u", "root", fmt.Sprintf("-p%s", rootPass), dbName)
    }
}

func getAllSites() []string {
    sitesDir := viper.GetString("sites_dir")
    files, _ := filepath.Glob(filepath.Join(sitesDir, "*.yaml"))
    
    var sites []string
    for _, f := range files {
        sites = append(sites, strings.TrimSuffix(filepath.Base(f), ".yaml"))
    }
    return sites
}

func getAllDatabases() []string {
    rootPass := viper.GetString("mysql_root_password")
    
    output, err := exec.Run("mysql", "-u", "root", fmt.Sprintf("-p%s", rootPass),
        "-N", "-e", "SHOW DATABASES WHERE `Database` NOT IN ('mysql', 'information_schema', 'performance_schema', 'sys')")
    
    if err != nil {
        return nil
    }
    
    var dbs []string
    for _, line := range strings.Split(output, "\n") {
        line = strings.TrimSpace(line)
        if line != "" {
            dbs = append(dbs, line)
        }
    }
    return dbs
}
```

## Todo List

- [ ] Create backup command structure
- [ ] Implement backup create (full)
- [ ] Implement backup create (single site)
- [ ] Implement database dump
- [ ] Implement backup list
- [ ] Implement backup restore
- [ ] Add confirmation prompts
- [ ] Test full workflow

## Success Criteria

- [ ] `vps backup create --sites=all --dbs=all` creates full backup
- [ ] `vps backup create myapp.com` creates single site backup
- [ ] `vps backup list` shows all backups
- [ ] `vps backup restore backup-xxx.tar.gz` restores correctly
- [ ] Backup includes web root, nginx config, site config, databases
- [ ] Restore prompts for confirmation

## Risk Assessment

| Risk | Mitigation |
|------|------------|
| Large backup fails | Use streaming, show progress |
| Restore overwrites data | Confirmation prompt, suggest backup first |
| Disk space exhausted | Check available space, rotate old backups |

## Next Steps

→ Phase 9: Polish & Documentation
