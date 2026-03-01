# Phase 3: Site Management

## Overview

**Priority:** P0 (Core Feature)  
**Status:** Pending  
**Effort:** 16h

Create, list, enable, disable, remove Nginx virtual hosts for PHP, Node.js, Go applications.

## Key Insights

- Ubuntu uses sites-available/sites-enabled pattern
- PHP sites need FPM pool configuration
- Node/Go apps need systemd services + reverse proxy
- Nginx config validation before reload is critical

## Requirements

### Functional

```
vps site create myapp.com --php=8.2              # PHP site
vps site create myapp.com --php=8.2 --mysql      # PHP + database
vps site create api.myapp.com --node --port=3000 # Node.js app
vps site create app.myapp.com --go --port=8080   # Go app
vps site list                                   # List all sites
vps site enable myapp.com                       # Enable site
vps site disable myapp.com                      # Disable site
vps site remove myapp.com                       # Remove site
```

### Non-Functional

- Atomic operations (all or nothing)
- Backup configs before modification
- Validate Nginx config before reload
- Support both HTTP and HTTPS (after SSL)

## Architecture

```
internal/
├── commands/
│   └── site.go              # Site command
├── site/
│   ├── manager.go           # Site manager interface
│   ├── nginx.go             # Nginx config operations
│   ├── phpsite.go           # PHP site creator
│   ├── nodesite.go          # Node.js site creator
│   ├── gosite.go            # Go site creator
│   └── systemd.go           # Systemd service management
├── config/
│   └── sites.go             # Sites registry
pkg/
└── templates/
    ├── nginx-php.conf       # PHP template
    ├── nginx-node.conf      # Node template
    └── nginx-go.conf        # Go template
```

## Related Code Files

| File | Action | Description |
|------|--------|-------------|
| internal/commands/site.go | Create | Site command |
| internal/site/manager.go | Create | Site manager |
| internal/site/nginx.go | Create | Nginx operations |
| internal/site/phpsite.go | Create | PHP site logic |
| internal/site/nodesite.go | Create | Node site logic |
| internal/site/gosite.go | Create | Go site logic |
| internal/site/systemd.go | Create | Systemd helper |
| internal/config/sites.go | Create | Sites registry |
| pkg/templates/nginx-php.conf | Create | PHP nginx template |
| pkg/templates/nginx-node.conf | Create | Node nginx template |
| pkg/templates/nginx-go.conf | Create | Go nginx template |
| pkg/templates/php-fpm.conf | Create | PHP-FPM pool template |
| pkg/templates/systemd-node.service | Create | Node systemd template |
| pkg/templates/systemd-go.service | Create | Go systemd template |

## Implementation Steps

### 1. Create Sites Registry (1.5h)

**internal/config/sites.go:**
```go
package config

import (
    "os"
    "path/filepath"
    "time"
    
    "gopkg.in/yaml.v3"
)

const SitesFile = "sites.yaml"

type Site struct {
    Type           string    `yaml:"type"`
    PHPVersion     string    `yaml:"php_version,omitempty"`
    Port           int       `yaml:"port,omitempty"`
    Root           string    `yaml:"root"`
    SSL            bool      `yaml:"ssl"`
    Database       string    `yaml:"database,omitempty"`
    SystemdService string    `yaml:"systemd_service,omitempty"`
    Created        time.Time `yaml:"created"`
}

type SitesConfig struct {
    Sites map[string]Site `yaml:"sites"`
}

func LoadSites() (*SitesConfig, error) {
    path := filepath.Join(ConfigDir, SitesFile)
    
    data, err := os.ReadFile(path)
    if os.IsNotExist(err) {
        return &SitesConfig{Sites: make(map[string]Site)}, nil
    }
    if err != nil {
        return nil, err
    }
    
    var cfg SitesConfig
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, err
    }
    
    if cfg.Sites == nil {
        cfg.Sites = make(map[string]Site)
    }
    
    return &cfg, nil
}

func (s *SitesConfig) Save() error {
    path := filepath.Join(ConfigDir, SitesFile)
    
    data, err := yaml.Marshal(s)
    if err != nil {
        return err
    }
    
    return os.WriteFile(path, data, 0644)
}

func (s *SitesConfig) AddSite(domain string, site Site) {
    site.Created = time.Now()
    s.Sites[domain] = site
}

func (s *SitesConfig) RemoveSite(domain string) {
    delete(s.Sites, domain)
}

func (s *SitesConfig) GetSite(domain string) (Site, bool) {
    site, ok := s.Sites[domain]
    return site, ok
}

func (s *SitesConfig) ListSites() []string {
    domains := make([]string, 0, len(s.Sites))
    for d := range s.Sites {
        domains = append(domains, d)
    }
    return domains
}
```

### 2. Create Nginx Templates (1h)

**pkg/templates/nginx-php.conf:**
```nginx
server {
    listen 80;
    listen [::]:80;
    server_name {{.Domain}} www.{{.Domain}};
    root {{.Root}};
    index index.php index.html index.htm;

    access_log /var/log/nginx/{{.Domain}}.access.log;
    error_log /var/log/nginx/{{.Domain}}.error.log;

    client_max_body_size 64M;

    location / {
        try_files $uri $uri/ /index.php?$query_string;
    }

    location ~ \.php$ {
        fastcgi_pass unix:/run/php/php{{.PHPVersion}}-fpm-{{.Domain}}.sock;
        fastcgi_param SCRIPT_FILENAME $document_root$fastcgi_script_name;
        include fastcgi_params;
        fastcgi_hide_header X-Powered-By;
    }

    location ~ /\.ht {
        deny all;
    }

    location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2|ttf|eot)$ {
        expires 1y;
        add_header Cache-Control "public, immutable";
    }
}
```

**pkg/templates/nginx-node.conf:**
```nginx
upstream {{.Upstream}} {
    server 127.0.0.1:{{.Port}};
    keepalive 64;
}

server {
    listen 80;
    listen [::]:80;
    server_name {{.Domain}} www.{{.Domain}};

    access_log /var/log/nginx/{{.Domain}}.access.log;
    error_log /var/log/nginx/{{.Domain}}.error.log;

    client_max_body_size 64M;

    location / {
        proxy_pass http://{{.Upstream}};
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
        proxy_read_timeout 300s;
        proxy_connect_timeout 75s;
    }

    location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2|ttf|eot)$ {
        root {{.Root}};
        expires 1y;
        add_header Cache-Control "public, immutable";
    }
}
```

**pkg/templates/nginx-go.conf:**
```nginx
upstream {{.Upstream}} {
    server 127.0.0.1:{{.Port}};
    keepalive 64;
}

server {
    listen 80;
    listen [::]:80;
    server_name {{.Domain}} www.{{.Domain}};

    access_log /var/log/nginx/{{.Domain}}.access.log;
    error_log /var/log/nginx/{{.Domain}}.error.log;

    client_max_body_size 64M;

    location / {
        proxy_pass http://{{.Upstream}};
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
    }
}
```

### 3. Create PHP-FPM Pool Template (30 min)

**pkg/templates/php-fpm.conf:**
```ini
[{{.Domain}}]
user = www-data
group = www-data
listen = /run/php/php{{.PHPVersion}}-fpm-{{.Domain}}.sock
listen.owner = www-data
listen.group = www-data
listen.mode = 0660
pm = dynamic
pm.max_children = 10
pm.start_servers = 2
pm.min_spare_servers = 1
pm.max_spare_servers = 5
pm.max_requests = 500
php_admin_value[error_log] = /var/log/php{{.PHPVersion}}-fpm-{{.Domain}}.log
php_admin_flag[log_errors] = on
php_admin_value[memory_limit] = 256M
php_admin_value[upload_max_filesize] = 64M
php_admin_value[post_max_size] = 64M
```

### 4. Create Systemd Templates (30 min)

**pkg/templates/systemd-node.service:**
```ini
[Unit]
Description=Node.js app for {{.Domain}}
After=network.target

[Service]
Type=simple
User=www-data
Group=www-data
WorkingDirectory={{.Root}}
ExecStart=/usr/bin/node {{.Entry}}
Restart=on-failure
RestartSec=10
StandardOutput=syslog
StandardError=syslog
SyslogIdentifier={{.ServiceName}}
Environment=NODE_ENV=production
Environment=PORT={{.Port}}

[Install]
WantedBy=multi-user.target
```

**pkg/templates/systemd-go.service:**
```ini
[Unit]
Description=Go app for {{.Domain}}
After=network.target

[Service]
Type=simple
User=www-data
Group=www-data
WorkingDirectory={{.Root}}
ExecStart={{.Binary}}
Restart=on-failure
RestartSec=10
StandardOutput=syslog
StandardError=syslog
SyslogIdentifier={{.ServiceName}}

[Install]
WantedBy=multi-user.target
```

### 5. Create Nginx Manager (2h)

**internal/site/nginx.go:**
```go
package site

import (
    "bytes"
    "embed"
    "fmt"
    "os"
    "path/filepath"
    "text/template"
    
    "github.com/yourusername/vps-cli/internal/utils"
)

//go:embed ../../pkg/templates/*.conf
var templatesFS embed.FS

type NginxManager struct {
    sitesAvailable string
    sitesEnabled   string
}

func NewNginxManager(sitesAvailable, sitesEnabled string) *NginxManager {
    return &NginxManager{
        sitesAvailable: sitesAvailable,
        sitesEnabled:   sitesEnabled,
    }
}

type NginxConfig struct {
    Domain     string
    Root       string
    PHPVersion string
    Port       int
    Upstream   string
}

func (n *NginxManager) CreateConfig(templateName, domain string, data NginxConfig) error {
    tmpl, err := template.ParseFS(templatesFS, "pkg/templates/"+templateName)
    if err != nil {
        return fmt.Errorf("failed to parse template: %w", err)
    }
    
    var buf bytes.Buffer
    if err := tmpl.Execute(&buf, data); err != nil {
        return fmt.Errorf("failed to execute template: %w", err)
    }
    
    configPath := filepath.Join(n.sitesAvailable, domain)
    if err := os.WriteFile(configPath, buf.Bytes(), 0644); err != nil {
        return fmt.Errorf("failed to write config: %w", err)
    }
    
    return nil
}

func (n *NginxManager) Enable(domain string) error {
    available := filepath.Join(n.sitesAvailable, domain)
    enabled := filepath.Join(n.sitesEnabled, domain)
    
    if _, err := os.Stat(available); os.IsNotExist(err) {
        return fmt.Errorf("site config not found: %s", domain)
    }
    
    if err := os.Symlink(available, enabled); err != nil {
        if os.IsExist(err) {
            utils.Logger.Warn().Msg("Site already enabled")
            return nil
        }
        return err
    }
    
    return n.ValidateAndReload()
}

func (n *NginxManager) Disable(domain string) error {
    enabled := filepath.Join(n.sitesEnabled, domain)
    
    if err := os.Remove(enabled); err != nil && !os.IsNotExist(err) {
        return err
    }
    
    return n.ValidateAndReload()
}

func (n *NginxManager) Remove(domain string) error {
    n.Disable(domain)
    
    available := filepath.Join(n.sitesAvailable, domain)
    if err := os.Remove(available); err != nil && !os.IsNotExist(err) {
        return err
    }
    
    return nil
}

func (n *NginxManager) ValidateAndReload() error {
    if _, err := utils.Run("nginx", "-t"); err != nil {
        return fmt.Errorf("nginx config validation failed: %w", err)
    }
    
    _, err := utils.Run("systemctl", "reload", "nginx")
    return err
}

func (n *NginxManager) ListSites() ([]string, error) {
    entries, err := os.ReadDir(n.sitesEnabled)
    if err != nil {
        return nil, err
    }
    
    sites := make([]string, 0, len(entries))
    for _, entry := range entries {
        sites = append(sites, entry.Name())
    }
    
    return sites, nil
}
```

### 6. Create Systemd Manager (1.5h)

**internal/site/systemd.go:**
```go
package site

import (
    "bytes"
    "embed"
    "fmt"
    "os"
    "path/filepath"
    "text/template"
    
    "github.com/yourusername/vps-cli/internal/utils"
)

type SystemdManager struct{}

func NewSystemdManager() *SystemdManager {
    return &SystemdManager{}
}

type SystemdConfig struct {
    Domain     string
    Root       string
    Port       int
    Entry      string
    Binary     string
    ServiceName string
}

func (s *SystemdManager) CreateService(templateName, serviceName string, data SystemdConfig) error {
    tmpl, err := template.ParseFS(templatesFS, "pkg/templates/"+templateName)
    if err != nil {
        return fmt.Errorf("failed to parse template: %w", err)
    }
    
    var buf bytes.Buffer
    if err := tmpl.Execute(&buf, data); err != nil {
        return fmt.Errorf("failed to execute template: %w", err)
    }
    
    servicePath := filepath.Join("/etc/systemd/system", serviceName+".service")
    if err := os.WriteFile(servicePath, buf.Bytes(), 0644); err != nil {
        return fmt.Errorf("failed to write service: %w", err)
    }
    
    _, err = utils.Run("systemctl", "daemon-reload")
    return err
}

func (s *SystemdManager) Enable(serviceName string) error {
    _, err := utils.Run("systemctl", "enable", serviceName)
    return err
}

func (s *SystemdManager) Start(serviceName string) error {
    _, err := utils.Run("systemctl", "start", serviceName)
    return err
}

func (s *SystemdManager) Stop(serviceName string) error {
    _, err := utils.Run("systemctl", "stop", serviceName)
    return err
}

func (s *SystemdManager) Disable(serviceName string) error {
    utils.Run("systemctl", "stop", serviceName)
    _, err := utils.Run("systemctl", "disable", serviceName)
    return err
}

func (s *SystemdManager) Remove(serviceName string) error {
    s.Stop(serviceName)
    s.Disable(serviceName)
    
    servicePath := filepath.Join("/etc/systemd/system", serviceName+".service")
    if err := os.Remove(servicePath); err != nil && !os.IsNotExist(err) {
        return err
    }
    
    _, err := utils.Run("systemctl", "daemon-reload")
    return err
}

func (s *SystemdManager) Status(serviceName string) (string, error) {
    result, err := utils.Run("systemctl", "is-active", serviceName)
    return result.Stdout, err
}
```

### 7. Create Site Manager (2h)

**internal/site/manager.go:**
```go
package site

import (
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    
    "github.com/yourusername/vps-cli/internal/config"
    "github.com/yourusername/vps-cli/internal/utils"
)

type Manager struct {
    nginx    *NginxManager
    systemd  *SystemdManager
    sitesCfg *config.SitesConfig
}

func NewManager(cfg *config.Config) (*Manager, error) {
    sitesCfg, err := config.LoadSites()
    if err != nil {
        return nil, err
    }
    
    return &Manager{
        nginx:    NewNginxManager(cfg.Nginx.SitesAvailable, cfg.Nginx.SitesEnabled),
        systemd:  NewSystemdManager(),
        sitesCfg: sitesCfg,
    }, nil
}

func (m *Manager) CreatePHPSite(domain, phpVersion string, createDB bool) error {
    utils.Logger.Info().Str("domain", domain).Msg("Creating PHP site")
    
    root := filepath.Join("/var/www", domain)
    
    // Create document root
    if err := m.createDocumentRoot(root); err != nil {
        return err
    }
    
    // Create PHP-FPM pool
    if err := m.createPHPFPMPool(domain, phpVersion); err != nil {
        return err
    }
    
    // Create Nginx config
    nginxData := NginxConfig{
        Domain:     domain,
        Root:       root,
        PHPVersion: phpVersion,
    }
    if err := m.nginx.CreateConfig("nginx-php.conf", domain, nginxData); err != nil {
        return err
    }
    
    // Enable site
    if err := m.nginx.Enable(domain); err != nil {
        return err
    }
    
    // Create database if requested
    var dbName string
    if createDB {
        dbName = strings.ReplaceAll(domain, ".", "_")
        dbUser := dbName
        dbPass := generatePassword(16)
        
        if err := m.createDatabase(dbName, dbUser, dbPass); err != nil {
            utils.Logger.Warn().Err(err).Msg("Failed to create database")
        } else {
            utils.Logger.Info().Str("database", dbName).Str("user", dbUser).Msg("Database created")
        }
    }
    
    // Save to registry
    m.sitesCfg.AddSite(domain, config.Site{
        Type:       "php",
        PHPVersion: phpVersion,
        Root:       root,
        SSL:        false,
        Database:   dbName,
    })
    
    return m.sitesCfg.Save()
}

func (m *Manager) CreateNodeSite(domain string, port int) error {
    utils.Logger.Info().Str("domain", domain).Int("port", port).Msg("Creating Node.js site")
    
    root := filepath.Join("/var/www", domain)
    serviceName := sanitizeServiceName(domain)
    
    if err := m.createDocumentRoot(root); err != nil {
        return err
    }
    
    // Create systemd service
    systemdData := SystemdConfig{
        Domain:      domain,
        Root:        root,
        Port:        port,
        Entry:       "app.js",
        ServiceName: serviceName,
    }
    if err := m.systemd.CreateService("systemd-node.service", serviceName, systemdData); err != nil {
        return err
    }
    
    // Create Nginx config
    nginxData := NginxConfig{
        Domain:   domain,
        Root:     root,
        Port:     port,
        Upstream: serviceName,
    }
    if err := m.nginx.CreateConfig("nginx-node.conf", domain, nginxData); err != nil {
        return err
    }
    
    if err := m.nginx.Enable(domain); err != nil {
        return err
    }
    
    m.sitesCfg.AddSite(domain, config.Site{
        Type:           "node",
        Port:           port,
        Root:           root,
        SSL:            false,
        SystemdService: serviceName,
    })
    
    return m.sitesCfg.Save()
}

func (m *Manager) CreateGoSite(domain string, port int) error {
    utils.Logger.Info().Str("domain", domain).Int("port", port).Msg("Creating Go site")
    
    root := filepath.Join("/var/www", domain)
    serviceName := sanitizeServiceName(domain)
    
    if err := m.createDocumentRoot(root); err != nil {
        return err
    }
    
    systemdData := SystemdConfig{
        Domain:      domain,
        Root:        root,
        Port:        port,
        Binary:      filepath.Join(root, "app"),
        ServiceName: serviceName,
    }
    if err := m.systemd.CreateService("systemd-go.service", serviceName, systemdData); err != nil {
        return err
    }
    
    nginxData := NginxConfig{
        Domain:   domain,
        Root:     root,
        Port:     port,
        Upstream: serviceName,
    }
    if err := m.nginx.CreateConfig("nginx-go.conf", domain, nginxData); err != nil {
        return err
    }
    
    if err := m.nginx.Enable(domain); err != nil {
        return err
    }
    
    m.sitesCfg.AddSite(domain, config.Site{
        Type:           "go",
        Port:           port,
        Root:           root,
        SSL:            false,
        SystemdService: serviceName,
    })
    
    return m.sitesCfg.Save()
}

func (m *Manager) RemoveSite(domain string) error {
    utils.Logger.Info().Str("domain", domain).Msg("Removing site")
    
    site, ok := m.sitesCfg.GetSite(domain)
    if !ok {
        return fmt.Errorf("site not found: %s", domain)
    }
    
    // Remove Nginx config
    m.nginx.Remove(domain)
    
    // Remove PHP-FPM pool if applicable
    if site.Type == "php" {
        m.removePHPFPMPool(domain, site.PHPVersion)
    }
    
    // Remove systemd service if applicable
    if site.SystemdService != "" {
        m.systemd.Remove(site.SystemdService)
    }
    
    // Remove document root (ask user?)
    // os.RemoveAll(site.Root)
    
    m.sitesCfg.RemoveSite(domain)
    return m.sitesCfg.Save()
}

func (m *Manager) ListSites() ([]string, map[string]config.Site) {
    return m.sitesCfg.ListSites(), m.sitesCfg.Sites
}

func (m *Manager) createDocumentRoot(root string) error {
    if err := os.MkdirAll(root, 0755); err != nil {
        return err
    }
    
    // Set ownership
    chown := exec.Command("chown", "-R", "www-data:www-data", root)
    return chown.Run()
}

func (m *Manager) createPHPFPMPool(domain, phpVersion string) error {
    poolData := struct {
        Domain     string
        PHPVersion string
    }{
        Domain:     domain,
        PHPVersion: phpVersion,
    }
    
    tmpl, err := template.ParseFS(templatesFS, "pkg/templates/php-fpm.conf")
    if err != nil {
        return err
    }
    
    var buf bytes.Buffer
    if err := tmpl.Execute(&buf, poolData); err != nil {
        return err
    }
    
    poolPath := filepath.Join("/etc/php", phpVersion, "fpm/pool.d", domain+".conf")
    if err := os.WriteFile(poolPath, buf.Bytes(), 0644); err != nil {
        return err
    }
    
    _, err = utils.Run("systemctl", "reload", fmt.Sprintf("php%s-fpm", phpVersion))
    return err
}

func (m *Manager) removePHPFPMPool(domain, phpVersion string) {
    poolPath := filepath.Join("/etc/php", phpVersion, "fpm/pool.d", domain+".conf")
    os.Remove(poolPath)
    utils.Run("systemctl", "reload", fmt.Sprintf("php%s-fpm", phpVersion))
}

func sanitizeServiceName(domain string) string {
    return strings.ReplaceAll(domain, ".", "-")
}

func generatePassword(length int) string {
    // Use crypto/rand for secure password generation
    // Simplified for brevity
    return "generated_password_here"
}

func (m *Manager) createDatabase(name, user, password string) error {
    // Use MySQL installer's CreateDatabase method
    return nil
}
```

### 8. Create Site Command (2h)

**internal/commands/site.go:**
```go
package commands

import (
    "fmt"
    "os"
    "text/tabwriter"
    
    "github.com/spf13/cobra"
    
    "github.com/yourusername/vps-cli/internal/config"
    "github.com/yourusername/vps-cli/internal/site"
    "github.com/yourusername/vps-cli/internal/utils"
)

var (
    sitePHP    string
    siteNode   bool
    siteGo     bool
    sitePort   int
    siteMySQL  bool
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
    // Implementation
}

func runSiteDisable(cmd *cobra.Command, args []string) {
    domain := args[0]
    // Implementation
}
```

## Todo List

- [ ] Create sites registry
- [ ] Create Nginx templates
- [ ] Create PHP-FPM pool template
- [ ] Create systemd templates
- [ ] Implement Nginx manager
- [ ] Implement Systemd manager
- [ ] Implement Site manager
- [ ] Implement site commands
- [ ] Test PHP site creation
- [ ] Test Node.js site creation
- [ ] Test Go site creation
- [ ] Test site removal

## Success Criteria

- [ ] `vps site create myapp.com --php=8.2` creates working PHP site
- [ ] `vps site create myapp.com --php=8.2 --mysql` creates site + database
- [ ] `vps site create api.myapp.com --node --port=3000` creates Node.js reverse proxy
- [ ] `vps site create app.myapp.com --go --port=8080` creates Go reverse proxy
- [ ] `vps site list` shows all configured sites
- [ ] `vps site remove myapp.com` removes site config and services
- [ ] `vps site enable/disable` toggles site without removing config
- [ ] Nginx config validated before reload
- [ ] All changes recorded in sites.yaml

## Risk Assessment

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| Nginx config syntax error | Medium | High | Validate before reload, backup configs |
| PHP-FPM pool conflict | Low | Medium | Unique pool names per domain |
| Port already in use | Medium | Medium | Pre-flight port check |
| Permission issues | Low | Medium | Run as root, check permissions |

## Next Steps

- Phase 4: SSL Management (integrates with site creation)
