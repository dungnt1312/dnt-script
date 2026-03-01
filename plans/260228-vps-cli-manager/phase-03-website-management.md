# Phase 3: Website Management

## Overview
- **Priority:** P1
- **Status:** Pending
- **Effort:** 5h
- **Depends on:** Phase 1, Phase 2 (for PHP sites)

Implement `vps site` command for creating, listing, removing, enabling, and disabling websites.

## Key Insights
- Nginx config templates critical for different backends
- Site configs stored in ~/.vps-cli/sites/ for tracking
- Symlink management in /etc/nginx/sites-enabled/
- Must handle both new sites and existing configs

## Requirements

### Functional
- `vps site create myapp.com --php=8.2 --mysql` - PHP site with DB
- `vps site create api.myapp.com --node --port=3000` - Node.js proxy
- `vps site create app.myapp.com --go --port=8080` - Go proxy
- `vps site list` - List all managed sites
- `vps site remove myapp.com` - Remove site (prompt for DB)
- `vps site enable myapp.com` - Enable Nginx site
- `vps site disable myapp.com` - Disable Nginx site

### Non-Functional
- Validate domain before creating
- Create web root directory
- Set correct permissions (www-data)
- Test Nginx config before reload
- Idempotent operations

## Architecture

```
vps site <action> <domain> [flags]
     │
     ▼
internal/commands/site.go
     │
     ▼
internal/services/site.go
     │
     ├── templates/nginx-*.tmpl
     ├── config/sites/*.yaml
     └── /etc/nginx/sites-{available,enabled}/
```

## Related Code Files

### Create
| File | Purpose |
|------|---------|
| `internal/commands/site.go` | Site command definition |
| `internal/services/site.go` | Site management logic |

### Modify
| File | Purpose |
|------|---------|
| `internal/templates/` | Add SSL template variant |

## Implementation Steps

### 3.1 Site Command (45min)
File: `internal/commands/site.go`
```go
package commands

import (
    "github.com/spf13/cobra"
    "github.com/yourusername/vps-cli/internal/services"
)

var (
    sitePhp   string
    siteNode  bool
    siteGo    bool
    sitePort  int
    siteMysql bool
)

var siteCmd = &cobra.Command{
    Use:   "site",
    Short: "Manage websites",
}

var siteCreateCmd = &cobra.Command{
    Use:   "create <domain>",
    Short: "Create a new website",
    Args:  cobra.ExactArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        domain := args[0]
        services.CreateSite(services.SiteConfig{
            Domain:  domain,
            PhpVer:  sitePhp,
            IsNode:  siteNode,
            IsGo:    siteGo,
            Port:    sitePort,
            WithMysql: siteMysql,
        }, dryRun)
    },
}

var siteListCmd = &cobra.Command{
    Use:   "list",
    Short: "List all managed sites",
    Run: func(cmd *cobra.Command, args []string) {
        services.ListSites()
    },
}

var siteRemoveCmd = &cobra.Command{
    Use:   "remove <domain>",
    Short: "Remove a website",
    Args:  cobra.ExactArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        services.RemoveSite(args[0], dryRun)
    },
}

var siteEnableCmd = &cobra.Command{
    Use:   "enable <domain>",
    Short: "Enable website",
    Args:  cobra.ExactArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        services.EnableSite(args[0], dryRun)
    },
}

var siteDisableCmd = &cobra.Command{
    Use:   "disable <domain>",
    Short: "Disable website",
    Args:  cobra.ExactArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        services.DisableSite(args[0], dryRun)
    },
}

func init() {
    rootCmd.AddCommand(siteCmd)
    siteCmd.AddCommand(siteCreateCmd, siteListCmd, siteRemoveCmd, 
        siteEnableCmd, siteDisableCmd)
    
    siteCreateCmd.Flags().StringVar(&sitePhp, "php", "", "PHP version (e.g., 8.2)")
    siteCreateCmd.Flags().BoolVar(&siteNode, "node", false, "Node.js backend")
    siteCreateCmd.Flags().BoolVar(&siteGo, "go", false, "Go backend")
    siteCreateCmd.Flags().IntVar(&sitePort, "port", 0, "Backend port (for node/go)")
    siteCreateCmd.Flags().BoolVar(&siteMysql, "mysql", false, "Create MySQL database")
}
```

### 3.2 Site Service (2.5h)
File: `internal/services/site.go`
```go
package services

import (
    "bytes"
    "fmt"
    "os"
    "path/filepath"
    "text/template"
    "github.com/spf13/viper"
    "github.com/yourusername/vps-cli/pkg/utils"
    "github.com/rs/zerolog/log"
)

type SiteConfig struct {
    Domain    string
    PhpVer    string
    IsNode    bool
    IsGo      bool
    Port      int
    WithMysql bool
}

type SiteInfo struct {
    Domain   string `yaml:"domain"`
    Type     string `yaml:"type"`
    PhpVer   string `yaml:"php_version,omitempty"`
    Port     int    `yaml:"port,omitempty"`
    Database string `yaml:"database,omitempty"`
    Enabled  bool   `yaml:"enabled"`
}

// CreateSite creates a new website
func CreateSite(cfg SiteConfig, dryRun bool) error {
    utils.RequireRoot()
    
    // Validate
    if !utils.IsValidDomain(cfg.Domain) {
        return fmt.Errorf("invalid domain: %s", cfg.Domain)
    }
    
    // Determine type
    siteType := "php"
    if cfg.IsNode {
        siteType = "node"
        if cfg.Port == 0 {
            cfg.Port = 3000
        }
    } else if cfg.IsGo {
        siteType = "go"
        if cfg.Port == 0 {
            cfg.Port = 8080
        }
    }
    
    log.Info().Str("domain", cfg.Domain).Str("type", siteType).Msg("Creating site")
    
    // Create web root
    webRoot := fmt.Sprintf("/var/www/%s", cfg.Domain)
    if !dryRun {
        os.MkdirAll(filepath.Join(webRoot, "public"), 0755)
        os.Chown(webRoot, 33, 33) // www-data
    }
    
    // Generate Nginx config
    if err := generateNginxConfig(cfg, siteType, dryRun); err != nil {
        return err
    }
    
    // Create database if requested
    if cfg.WithMysql && !dryRun {
        dbName := utils.DomainToDbName(cfg.Domain)
        CreateDatabase(dbName, dbName, utils.RandomPassword(16))
    }
    
    // Save site config
    saveSiteConfig(cfg, siteType)
    
    // Enable site
    EnableSite(cfg.Domain, dryRun)
    
    // Create default index
    if !dryRun {
        createDefaultIndex(webRoot, siteType, cfg.PhpVer)
    }
    
    log.Info().Msg("Site created successfully")
    return nil
}

func generateNginxConfig(cfg SiteConfig, siteType string, dryRun bool) error {
    // Load template
    tmplFile := fmt.Sprintf("nginx-%s.conf.tmpl", siteType)
    tmpl, err := template.ParseFiles(filepath.Join("internal/templates", tmplFile))
    if err != nil {
        return err
    }
    
    var buf bytes.Buffer
    tmpl.Execute(&buf, cfg)
    
    configPath := fmt.Sprintf("/etc/nginx/sites-available/%s.conf", cfg.Domain)
    
    if dryRun {
        log.Info().Msgf("[DRY-RUN] Would write to %s:\n%s", configPath, buf.String())
        return nil
    }
    
    os.WriteFile(configPath, buf.Bytes(), 0644)
    return nil
}

// EnableSite enables a site in Nginx
func EnableSite(domain string, dryRun bool) error {
    available := fmt.Sprintf("/etc/nginx/sites-available/%s.conf", domain)
    enabled := fmt.Sprintf("/etc/nginx/sites-enabled/%s.conf", domain)
    
    // Check if available
    if _, err := os.Stat(available); os.IsNotExist(err) {
        return fmt.Errorf("site config not found: %s", available)
    }
    
    if dryRun {
        log.Info().Msgf("[DRY-RUN] Would create symlink %s -> %s", enabled, available)
        return nil
    }
    
    // Create symlink
    os.Symlink(available, enabled)
    
    // Test and reload Nginx
    if _, err := exec.Run("nginx", "-t"); err != nil {
        os.Remove(enabled)
        return fmt.Errorf("nginx config test failed")
    }
    
    exec.Run("systemctl", "reload", "nginx")
    updateSiteStatus(domain, true)
    
    return nil
}

// DisableSite disables a site
func DisableSite(domain string, dryRun bool) error {
    enabled := fmt.Sprintf("/etc/nginx/sites-enabled/%s.conf", domain)
    
    if _, err := os.Stat(enabled); os.IsNotExist(err) {
        log.Info().Msg("Site already disabled")
        return nil
    }
    
    if !dryRun {
        os.Remove(enabled)
        exec.Run("systemctl", "reload", "nginx")
        updateSiteStatus(domain, false)
    }
    
    return nil
}

// ListSites lists all managed sites
func ListSites() {
    sitesDir := viper.GetString("sites_dir")
    files, _ := filepath.Glob(filepath.Join(sitesDir, "*.yaml"))
    
    fmt.Println("Managed Sites:")
    fmt.Println("===============")
    
    for _, f := range files {
        var site SiteInfo
        viper.SetConfigFile(f)
        viper.ReadInConfig()
        viper.Unmarshal(&site)
        
        status := "disabled"
        if site.Enabled {
            status = "enabled"
        }
        
        fmt.Printf("%s [%s] %s\n", site.Domain, site.Type, status)
    }
}

// RemoveSite removes a site
func RemoveSite(domain string, dryRun bool) error {
    // Confirm
    if !utils.Confirm(fmt.Sprintf("Remove site %s?", domain)) {
        return nil
    }
    
    // Load site config to check for DB
    site := loadSiteConfig(domain)
    if site.Database != "" {
        if utils.Confirm("Drop associated database?") {
            DropDatabase(site.Database, dryRun)
        }
    }
    
    // Remove Nginx config
    if !dryRun {
        DisableSite(domain, false)
        os.Remove(fmt.Sprintf("/etc/nginx/sites-available/%s.conf", domain))
        os.RemoveAll(fmt.Sprintf("/var/www/%s", domain))
        os.Remove(filepath.Join(viper.GetString("sites_dir"), domain+".yaml"))
    }
    
    log.Info().Msg("Site removed")
    return nil
}

func createDefaultIndex(webRoot, siteType, phpVer string) {
    var content string
    
    if siteType == "php" {
        content = fmt.Sprintf(`<?php
phpinfo();
?>`)
    } else {
        content = "<h1>Welcome!</h1><p>Site configured successfully.</p>"
    }
    
    indexPath := filepath.Join(webRoot, "public", "index.php")
    if siteType != "php" {
        indexPath = filepath.Join(webRoot, "public", "index.html")
    }
    
    os.WriteFile(indexPath, []byte(content), 0644)
    os.Chown(indexPath, 33, 33)
}
```

### 3.3 Additional Templates (30min)
File: `internal/templates/nginx-go.conf.tmpl`
```nginx
upstream {{.Domain}} {
    server 127.0.0.1:{{.Port}};
    keepalive 64;
}

server {
    listen 80;
    listen [::]:80;
    server_name {{.Domain}} www.{{.Domain}};
    
    location / {
        proxy_pass http://{{.Domain}};
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

### 3.4 Utility Additions (15min)
Add to `pkg/utils/utils.go`:
```go
func DomainToDbName(domain string) string {
    // myapp.com -> myapp_com
    return strings.ReplaceAll(strings.Split(domain, ".")[0], "-", "_")
}

func RandomPassword(length int) string {
    const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%"
    b := make([]byte, length)
    for i := range b {
        b[i] = charset[rand.Intn(len(charset))]
    }
    return string(b)
}
```

## Todo List

- [ ] Create site command structure
- [ ] Implement site create (PHP)
- [ ] Implement site create (Node)
- [ ] Implement site create (Go)
- [ ] Implement site list
- [ ] Implement site enable/disable
- [ ] Implement site remove with DB check
- [ ] Create default index files
- [ ] Add domain validation
- [ ] Test full workflow

## Success Criteria

- [ ] `vps site create myapp.com --php=8.2` creates PHP site
- [ ] `vps site create api.myapp.com --node --port=3000` creates Node proxy
- [ ] `vps site create app.myapp.com --go --port=8080` creates Go proxy
- [ ] `vps site list` shows all managed sites
- [ ] `vps site enable/disable myapp.com` works
- [ ] `vps site remove myapp.com` prompts and removes
- [ ] Site accessible via HTTP after creation
- [ ] Nginx config test before reload

## Risk Assessment

| Risk | Mitigation |
|------|------------|
| Nginx syntax error | Test config before reload |
| Domain conflict | Check existing configs |
| Permission issues | Verify www-data ownership |

## Next Steps

→ Phase 4: Database Operations
