# Phase 2: Runtime Installer

## Overview

**Priority:** P0 (Core Feature)  
**Status:** Pending  
**Effort:** 16h

Implement package installers for PHP, Node.js, Go, MySQL, Redis, Composer, PM2.

## Key Insights

- ondrej/php PPA is Ubuntu standard for PHP versions
- NodeSource provides official Node.js packages
- Go from official tarball (apt version outdated)
- MySQL 8.0 default on Ubuntu 22.04+
- Pre-flight checks prevent conflicts

## Requirements

### Functional

```
vps install php 8.2              # Install PHP 8.2 + common extensions
vps install php 8.2 --ext=mysql,redis,curl,mbstring,xml
vps install node 20              # Install Node.js 20.x
vps install go 1.22              # Install Go 1.22
vps install mysql                # Install MySQL 8.0
vps install redis                # Install Redis
vps install composer             # Install Composer
vps install pm2                  # Install PM2 globally
vps install list                 # Show installed runtimes
```

### Non-Functional

- Idempotent operations (safe to run multiple times)
- Rollback on failure where possible
- Progress indication for long operations

## Architecture

```
internal/
├── commands/
│   └── install.go           # Install command + subcommands
├── installer/
│   ├── base.go              # Common interface + helpers
│   ├── php.go               # PHP installer
│   ├── node.go              # Node.js installer
│   ├── golang.go            # Go installer
│   ├── mysql.go             # MySQL installer
│   ├── redis.go             # Redis installer
│   └── tools.go             # Composer, PM2, etc.
```

## Related Code Files

| File | Action | Description |
|------|--------|-------------|
| internal/commands/install.go | Create | Install command |
| internal/installer/base.go | Create | Base installer interface |
| internal/installer/php.go | Create | PHP installer |
| internal/installer/node.go | Create | Node.js installer |
| internal/installer/golang.go | Create | Go installer |
| internal/installer/mysql.go | Create | MySQL installer |
| internal/installer/redis.go | Create | Redis installer |
| internal/installer/tools.go | Create | Tools installer |

## Implementation Steps

### 1. Create Base Installer Interface (1h)

**internal/installer/base.go:**
```go
package installer

import "github.com/yourusername/vps-cli/internal/utils"

type Installer interface {
    Install(version string, opts Options) error
    IsInstalled(version string) bool
    Name() string
}

type Options struct {
    Extensions []string
    Force      bool
}

type BaseInstaller struct {
    name string
}

func (b *BaseInstaller) Name() string {
    return b.name
}

func (b *BaseInstaller) aptUpdate() error {
    utils.Logger.Info().Msg("Updating package lists...")
    _, err := utils.Run("apt-get", "update", "-qq")
    return err
}

func (b *BaseInstaller) aptInstall(packages ...string) error {
    args := append([]string{"install", "-y", "-qq"}, packages...)
    _, err := utils.Run("apt-get", args...)
    return err
}

func (b *BaseInstaller) addPPA(ppa string) error {
    if !utils.CommandExists("add-apt-repository") {
        if err := b.aptInstall("software-properties-common"); err != nil {
            return err
        }
    }
    _, err := utils.Run("add-apt-repository", "-y", ppa)
    if err == nil {
        return b.aptUpdate()
    }
    return err
}
```

### 2. Implement PHP Installer (3h)

**internal/installer/php.go:**
```go
package installer

import (
    "fmt"
    "strings"
    
    "github.com/yourusername/vps-cli/internal/utils"
)

type PHPInstaller struct {
    BaseInstaller
}

func NewPHPInstaller() *PHPInstaller {
    return &PHPInstaller{BaseInstaller{name: "php"}}
}

var phpDefaultExtensions = []string{
    "cli", "fpm", "common", "mysql", "zip", "gd", "mbstring",
    "curl", "xml", "bcmath", "intl", "soap", "opcache",
}

func (p *PHPInstaller) Install(version string, opts Options) error {
    utils.Logger.Info().Str("version", version).Msg("Installing PHP")
    
    // Add ondrej/php PPA
    if err := p.addPPA("ppa:ondrej/php"); err != nil {
        return fmt.Errorf("failed to add PHP PPA: %w", err)
    }
    
    // Build package list
    packages := []string{fmt.Sprintf("php%s", version)}
    
    extensions := phpDefaultExtensions
    if len(opts.Extensions) > 0 {
        extensions = opts.Extensions
    }
    
    for _, ext := range extensions {
        packages = append(packages, fmt.Sprintf("php%s-%s", version, ext))
    }
    
    if err := p.aptInstall(packages...); err != nil {
        return fmt.Errorf("failed to install PHP packages: %w", err)
    }
    
    // Enable PHP-FPM
    if err := p.enableFPM(version); err != nil {
        return err
    }
    
    utils.Logger.Info().Str("version", version).Msg("PHP installed successfully")
    return nil
}

func (p *PHPInstaller) enableFPM(version string) error {
    service := fmt.Sprintf("php%s-fpm", version)
    
    _, err := utils.Run("systemctl", "enable", service)
    if err != nil {
        return err
    }
    
    _, err = utils.Run("systemctl", "start", service)
    return err
}

func (p *PHPInstaller) IsInstalled(version string) bool {
    result, err := utils.Run("php", "-v")
    if err != nil {
        return false
    }
    return strings.Contains(result.Stdout, version)
}

func (p *PHPInstaller) GetInstalledVersion() string {
    result, _ := utils.Run("php", "-r", "echo PHP_VERSION;")
    return result.Stdout
}

func (p *PHPInstaller) InstallExtension(version, ext string) error {
    pkg := fmt.Sprintf("php%s-%s", version, ext)
    return p.aptInstall(pkg)
}
```

### 3. Implement Node.js Installer (2h)

**internal/installer/node.go:**
```go
package installer

import (
    "fmt"
    "strings"
    
    "github.com/yourusername/vps-cli/internal/utils"
)

type NodeInstaller struct {
    BaseInstaller
}

func NewNodeInstaller() *NodeInstaller {
    return &NodeInstaller{BaseInstaller{name: "node"}}
}

func (n *NodeInstaller) Install(version string, opts Options) error {
    utils.Logger.Info().Str("version", version).Msg("Installing Node.js")
    
    // Remove existing Node.js if force
    if opts.Force {
        n.removeExisting()
    }
    
    // Use NodeSource setup script
    setupURL := fmt.Sprintf(
        "https://deb.nodesource.com/setup_%s.x",
        version,
    )
    
    script := fmt.Sprintf(
        "curl -fsSL %s | bash - && apt-get install -y nodejs",
        setupURL,
    )
    
    _, err := utils.RunShell(script)
    if err != nil {
        return fmt.Errorf("failed to install Node.js: %w", err)
    }
    
    utils.Logger.Info().Str("version", version).Msg("Node.js installed successfully")
    return nil
}

func (n *NodeInstaller) removeExisting() {
    utils.Run("apt-get", "remove", "-y", "nodejs", "npm")
    utils.Run("apt-get", "autoremove", "-y")
}

func (n *NodeInstaller) IsInstalled(version string) bool {
    result, err := utils.Run("node", "-v")
    if err != nil {
        return false
    }
    return strings.Contains(result.Stdout, "v"+version)
}

func (n *NodeInstaller) GetVersion() string {
    result, _ := utils.Run("node", "-v")
    return strings.TrimPrefix(result.Stdout, "v")
}
```

### 4. Implement Go Installer (2h)

**internal/installer/golang.go:**
```go
package installer

import (
    "fmt"
    "os"
    "runtime"
    
    "github.com/yourusername/vps-cli/internal/utils"
)

type GoInstaller struct {
    BaseInstaller
}

func NewGoInstaller() *GoInstaller {
    return &GoInstaller{BaseInstaller{name: "go"}}
}

func (g *GoInstaller) Install(version string, opts Options) error {
    utils.Logger.Info().Str("version", version).Msg("Installing Go")
    
    // Remove existing installation
    os.RemoveAll("/usr/local/go")
    
    // Download URL
    arch := runtime.GOARCH
    url := fmt.Sprintf(
        "https://go.dev/dl/go%s.linux-%s.tar.gz",
        version, arch,
    )
    
    script := fmt.Sprintf(`
        curl -fsSL %s -o /tmp/go.tar.gz &&
        tar -C /usr/local -xzf /tmp/go.tar.gz &&
        rm /tmp/go.tar.gz
    `, url)
    
    _, err := utils.RunShell(script)
    if err != nil {
        return fmt.Errorf("failed to install Go: %w", err)
    }
    
    // Add to PATH if not present
    if err := g.addToPath(); err != nil {
        return err
    }
    
    utils.Logger.Info().Str("version", version).Msg("Go installed successfully")
    return nil
}

func (g *GoInstaller) addToPath() error {
    profile := "/etc/profile.d/go.sh"
    content := `export PATH=$PATH:/usr/local/go/bin
export GOPATH=$HOME/go
export PATH=$PATH:$GOPATH/bin
`
    return os.WriteFile(profile, []byte(content), 0644)
}

func (g *GoInstaller) IsInstalled(version string) bool {
    result, err := utils.Run("/usr/local/go/bin/go", "version")
    if err != nil {
        return false
    }
    return contains(result.Stdout, version)
}

func contains(s, substr string) bool {
    return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
    for i := 0; i <= len(s)-len(substr); i++ {
        if s[i:i+len(substr)] == substr {
            return true
        }
    }
    return false
}
```

### 5. Implement MySQL Installer (3h)

**internal/installer/mysql.go:**
```go
package installer

import (
    "fmt"
    
    "github.com/yourusername/vps-cli/internal/utils"
)

type MySQLInstaller struct {
    BaseInstaller
}

func NewMySQLInstaller() *MySQLInstaller {
    return &MySQLInstaller{BaseInstaller{name: "mysql"}}
}

func (m *MySQLInstaller) Install(version string, opts Options) error {
    utils.Logger.Info().Msg("Installing MySQL")
    
    // Preconfigure root password (empty, will be set later)
    script := `
        echo "mysql-server mysql-server/root_password password " | debconf-set-selections
        echo "mysql-server mysql-server/root_password_again password " | debconf-set-selections
    `
    utils.RunShell(script)
    
    // Install MySQL
    packages := []string{"mysql-server", "mysql-client", "libmysqlclient-dev"}
    if err := m.aptInstall(packages...); err != nil {
        return fmt.Errorf("failed to install MySQL: %w", err)
    }
    
    // Secure installation
    if err := m.secureInstallation(); err != nil {
        return err
    }
    
    // Enable service
    if _, err := utils.Run("systemctl", "enable", "mysql"); err != nil {
        return err
    }
    if _, err := utils.Run("systemctl", "start", "mysql"); err != nil {
        return err
    }
    
    utils.Logger.Info().Msg("MySQL installed successfully")
    return nil
}

func (m *MySQLInstaller) secureInstallation() error {
    // Remove anonymous users
    // Disallow root remote login
    // Remove test database
    queries := []string{
        "DELETE FROM mysql.user WHERE User=''",
        "DELETE FROM mysql.user WHERE User='root' AND Host NOT IN ('localhost', '127.0.0.1', '::1')",
        "DROP DATABASE IF EXISTS test",
        "FLUSH PRIVILEGES",
    }
    
    for _, q := range queries {
        _, err := utils.Run("mysql", "-e", q)
        if err != nil {
            utils.Logger.Warn().Err(err).Msg("Security query failed")
        }
    }
    
    return nil
}

func (m *MySQLInstaller) IsInstalled(version string) bool {
    return utils.CommandExists("mysql")
}

func (m *MySQLInstaller) SetRootPassword(password string) error {
    query := fmt.Sprintf(
        "ALTER USER 'root'@'localhost' IDENTIFIED WITH mysql_native_password BY '%s'",
        password,
    )
    _, err := utils.Run("mysql", "-e", query)
    return err
}

func (m *MySQLInstaller) CreateDatabase(name, user, password string) error {
    queries := []string{
        fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s`", name),
        fmt.Sprintf("CREATE USER IF NOT EXISTS '%s'@'localhost' IDENTIFIED BY '%s'", user, password),
        fmt.Sprintf("GRANT ALL PRIVILEGES ON `%s`.* TO '%s'@'localhost'", name, user),
        "FLUSH PRIVILEGES",
    }
    
    for _, q := range queries {
        if _, err := utils.Run("mysql", "-e", q); err != nil {
            return fmt.Errorf("failed to execute: %s: %w", q, err)
        }
    }
    
    return nil
}
```

### 6. Implement Redis Installer (1h)

**internal/installer/redis.go:**
```go
package installer

import (
    "github.com/yourusername/vps-cli/internal/utils"
)

type RedisInstaller struct {
    BaseInstaller
}

func NewRedisInstaller() *RedisInstaller {
    return &RedisInstaller{BaseInstaller{name: "redis"}}
}

func (r *RedisInstaller) Install(version string, opts Options) error {
    utils.Logger.Info().Msg("Installing Redis")
    
    if err := r.aptInstall("redis-server"); err != nil {
        return err
    }
    
    // Enable and start
    utils.Run("systemctl", "enable", "redis-server")
    utils.Run("systemctl", "start", "redis-server")
    
    utils.Logger.Info().Msg("Redis installed successfully")
    return nil
}

func (r *RedisInstaller) IsInstalled(version string) bool {
    return utils.CommandExists("redis-cli")
}
```

### 7. Implement Tools Installer (2h)

**internal/installer/tools.go:**
```go
package installer

import (
    "fmt"
    
    "github.com/yourusername/vps-cli/internal/utils"
)

func InstallComposer() error {
    utils.Logger.Info().Msg("Installing Composer")
	
    script := `
        curl -fsSL https://getcomposer.org/installer | php -- --install-dir=/usr/local/bin --filename=composer
    `
    _, err := utils.RunShell(script)
    if err != nil {
        return fmt.Errorf("failed to install Composer: %w", err)
    }
    
    utils.Logger.Info().Msg("Composer installed successfully")
    return nil
}

func InstallPM2() error {
    utils.Logger.Info().Msg("Installing PM2")
    
    if !utils.CommandExists("node") {
        return fmt.Errorf("Node.js is required for PM2")
    }
    
    _, err := utils.Run("npm", "install", "-g", "pm2")
    if err != nil {
        return fmt.Errorf("failed to install PM2: %w", err)
    }
    
    // Setup PM2 startup
    result, _ := utils.Run("pm2", "startup", "systemd", "-u", "root", "--hp", "/root")
    utils.Logger.Info().Str("output", result.Stdout).Msg("PM2 startup configured")
    
    utils.Logger.Info().Msg("PM2 installed successfully")
    return nil
}
```

### 8. Create Install Command (2h)

**internal/commands/install.go:**
```go
package commands

import (
    "fmt"
    
    "github.com/spf13/cobra"
    
    "github.com/yourusername/vps-cli/internal/installer"
    "github.com/yourusername/vps-cli/internal/utils"
)

var installCmd = &cobra.Command{
    Use:   "install [runtime] [version]",
    Short: "Install runtimes and tools",
    Long: `Install PHP, Node.js, Go, MySQL, Redis, and other tools.

Examples:
  vps install php 8.2
  vps install php 8.2 --ext=mysql,redis,curl
  vps install node 20
  vps install go 1.22
  vps install mysql
  vps install redis
  vps install composer
  vps install pm2`,
    Args: cobra.MinimumNArgs(1),
    Run:  runInstall,
}

var extensions []string
var forceInstall bool

func init() {
    rootCmd.AddCommand(installCmd)
    installCmd.Flags().StringSliceVar(&extensions, "ext", []string{}, 
        "extensions to install (comma-separated)")
    installCmd.Flags().BoolVar(&forceInstall, "force", false, 
        "force reinstall")
}

func runInstall(cmd *cobra.Command, args []string) {
    runtime := args[0]
    version := ""
    if len(args) > 1 {
        version = args[1]
    }
    
    opts := installer.Options{
        Extensions: extensions,
        Force:      forceInstall,
    }
    
    var err error
    
    switch runtime {
    case "php":
        if version == "" {
            version = "8.2"
        }
        err = installer.NewPHPInstaller().Install(version, opts)
        
    case "node", "nodejs":
        if version == "" {
            version = "20"
        }
        err = installer.NewNodeInstaller().Install(version, opts)
        
    case "go", "golang":
        if version == "" {
            version = "1.22"
        }
        err = installer.NewGoInstaller().Install(version, opts)
        
    case "mysql":
        err = installer.NewMySQLInstaller().Install(version, opts)
        
    case "redis":
        err = installer.NewRedisInstaller().Install(version, opts)
        
    case "composer":
        err = installer.InstallComposer()
        
    case "pm2":
        err = installer.InstallPM2()
        
    default:
        utils.Logger.Error().Str("runtime", runtime).Msg("Unknown runtime")
        cmd.Help()
        return
    }
    
    if err != nil {
        utils.Logger.Fatal().Err(err).Msg("Installation failed")
    }
}
```

## Todo List

- [ ] Create base installer interface
- [ ] Implement PHP installer
- [ ] Implement Node.js installer
- [ ] Implement Go installer
- [ ] Implement MySQL installer
- [ ] Implement Redis installer
- [ ] Implement tools installer (Composer, PM2)
- [ ] Create install command
- [ ] Test each installer on fresh Ubuntu VM
- [ ] Handle edge cases (existing installations, conflicts)

## Success Criteria

- [ ] `vps install php 8.2` installs PHP 8.2 + FPM + common extensions
- [ ] `vps install php 8.2 --ext=mysql,redis` installs only specified extensions
- [ ] `vps install node 20` installs Node.js 20.x from NodeSource
- [ ] `vps install go 1.22` installs Go 1.22 from official tarball
- [ ] `vps install mysql` installs MySQL 8.0, enables service
- [ ] `vps install redis` installs Redis, enables service
- [ ] `vps install composer` installs Composer globally
- [ ] `vps install pm2` installs PM2 globally with startup script
- [ ] All operations are idempotent
- [ ] Error messages are clear and actionable

## Risk Assessment

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| PPA unavailable | Low | High | Fallback to official repos |
| Version not found | Medium | Medium | Validate version before install |
| Network timeout | Medium | Low | Retry logic, clear error |
| Conflicting packages | Medium | Medium | Pre-flight checks, force flag |

## Next Steps

- Phase 3: Site Management (uses PHP-FPM from this phase)
