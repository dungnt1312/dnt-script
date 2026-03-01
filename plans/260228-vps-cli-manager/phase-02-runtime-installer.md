# Phase 2: Runtime Installer

## Overview
- **Priority:** P1
- **Status:** Pending
- **Effort:** 4h
- **Depends on:** Phase 1 (Foundation)

Implement `vps install` command for installing PHP, Node.js, Go, MySQL, Redis, Composer, PM2.

## Key Insights
- Use apt where possible for stability
- NodeSource for Node.js versions
- Official tarball for Go versions
- apt-add-repository for PHP versions (ondrej/php)
- All installs must be idempotent

## Requirements

### Functional
- `vps install php 8.2` - PHP with common extensions
- `vps install php 8.2 --ext=mysql,redis,curl` - Custom extensions
- `vps install node 20` - Node.js via NodeSource
- `vps install go 1.22` - Go via tarball
- `vps install mysql` - MySQL 8.0
- `vps install redis` - Redis server
- `vps install composer` - PHP dependency manager
- `vps install pm2` - Node process manager

### Non-Functional
- Check if already installed (skip if present)
- Show progress during installation
- Verify installation success
- Handle apt lock gracefully

## Architecture

```
vps install <runtime> [version] [flags]
     │
     ▼
internal/commands/install.go
     │
     ▼
internal/services/installer.go
     │
     ▼
internal/runner/executor.go → apt, curl, wget
```

## Related Code Files

### Create
| File | Purpose |
|------|---------|
| `internal/commands/install.go` | Install command definition |
| `internal/services/installer.go` | Install business logic |

## Implementation Steps

### 2.1 Install Command (45min)
File: `internal/commands/install.go`
```go
package commands

import (
    "github.com/spf13/cobra"
    "github.com/yourusername/vps-cli/internal/services"
)

var (
    phpExtensions []string
)

var installCmd = &cobra.Command{
    Use:   "install <runtime> [version]",
    Short: "Install runtime environments",
    Args:  cobra.MinimumNArgs(1),
}

var installPhpCmd = &cobra.Command{
    Use:   "php [version]",
    Short: "Install PHP with FPM",
    Args:  cobra.MaximumNArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        version := "8.2"
        if len(args) > 0 {
            version = args[0]
        }
        services.InstallPHP(version, phpExtensions, dryRun)
    },
}

var installNodeCmd = &cobra.Command{
    Use:   "node [version]",
    Short: "Install Node.js via NodeSource",
    Run: func(cmd *cobra.Command, args []string) {
        version := "20"
        if len(args) > 0 {
            version = args[0]
        }
        services.InstallNode(version, dryRun)
    },
}

// Similar for go, mysql, redis, composer, pm2

func init() {
    rootCmd.AddCommand(installCmd)
    installCmd.AddCommand(installPhpCmd, installNodeCmd, installGoCmd, 
        installMysqlCmd, installRedisCmd, installComposerCmd, installPm2Cmd)
    
    installPhpCmd.Flags().StringSliceVar(&phpExtensions, "ext", 
        []string{"fpm", "mysql", "curl", "mbstring", "xml", "zip"}, 
        "PHP extensions to install")
}
```

### 2.2 Installer Service (2h)
File: `internal/services/installer.go`
```go
package services

import (
    "fmt"
    "strings"
    "github.com/yourusername/vps-cli/internal/runner"
    "github.com/rs/zerolog/log"
)

var exec *runner.Executor

func InitExecutor(dryRun bool) {
    exec = runner.NewExecutor(dryRun)
}

// InstallPHP installs PHP with specified version and extensions
func InstallPHP(version string, extensions []string, dryRun bool) error {
    log.Info().Str("version", version).Msg("Installing PHP")
    
    // Add ondrej/php PPA
    exec.Run("apt-get", "update")
    exec.Run("apt-get", "install", "-y", "software-properties-common")
    exec.Run("add-apt-repository", "-y", "ppa:ondrej/php")
    exec.Run("apt-get", "update")
    
    // Build package list
    pkgs := []string{fmt.Sprintf("php%s", version)}
    for _, ext := range extensions {
        pkgs = append(pkgs, fmt.Sprintf("php%s-%s", version, ext))
    }
    
    exec.Run("apt-get", append([]string{"install", "-y"}, pkgs...)...)
    
    // Enable PHP-FPM
    exec.Run("systemctl", "enable", fmt.Sprintf("php%s-fpm", version))
    exec.Run("systemctl", "start", fmt.Sprintf("php%s-fpm", version))
    
    log.Info().Msg("PHP installed successfully")
    return nil
}

// InstallNode installs Node.js via NodeSource
func InstallNode(version string, dryRun bool) error {
    log.Info().Str("version", version).Msg("Installing Node.js")
    
    // Check if already installed
    if _, err := exec.Run("which", "node"); err == nil {
        log.Info().Msg("Node.js already installed, skipping")
        return nil
    }
    
    // Download and run NodeSource setup
    setupURL := fmt.Sprintf("https://deb.nodesource.com/setup_%s.x", version)
    exec.Run("curl", "-fsSL", setupURL, "-o", "/tmp/nodesource_setup.sh")
    exec.Run("bash", "/tmp/nodesource_setup.sh")
    exec.Run("apt-get", "install", "-y", "nodejs")
    
    // Verify
    exec.Run("node", "--version")
    exec.Run("npm", "--version")
    
    return nil
}

// InstallGo installs Go from official tarball
func InstallGo(version string, dryRun bool) error {
    log.Info().Str("version", version).Msg("Installing Go")
    
    // Check existing
    if _, err := exec.Run("which", "go"); err == nil {
        log.Info().Msg("Go already installed")
        return nil
    }
    
    tarball := fmt.Sprintf("go%s.linux-amd64.tar.gz", version)
    url := fmt.Sprintf("https://go.dev/dl/%s", tarball)
    
    exec.Run("curl", "-fsSL", url, "-o", "/tmp/"+tarball)
    exec.Run("rm", "-rf", "/usr/local/go")
    exec.Run("tar", "-C", "/usr/local", "-xzf", "/tmp/"+tarball)
    
    // Add to PATH (append to /etc/profile)
    pathExport := "export PATH=$PATH:/usr/local/go/bin"
    // ... check if already in profile, then append
    
    return nil
}

// InstallMySQL installs MySQL 8.0
func InstallMySQL(dryRun bool) error {
    log.Info().Msg("Installing MySQL 8.0")
    
    exec.Run("apt-get", "update")
    exec.Run("DEBIAN_FRONTEND=noninteractive", "apt-get", "install", "-y", "mysql-server")
    exec.Run("systemctl", "enable", "mysql")
    exec.Run("systemctl", "start", "mysql")
    
    // Run secure installation
    log.Info().Msg("Run 'mysql_secure_installation' manually for production")
    
    return nil
}

// InstallRedis installs Redis server
func InstallRedis(dryRun bool) error {
    log.Info().Msg("Installing Redis")
    
    exec.Run("apt-get", "update")
    exec.Run("apt-get", "install", "-y", "redis-server")
    exec.Run("systemctl", "enable", "redis-server")
    exec.Run("systemctl", "start", "redis-server")
    
    return nil
}

// InstallComposer installs PHP Composer
func InstallComposer(dryRun bool) error {
    log.Info().Msg("Installing Composer")
    
    exec.Run("apt-get", "install", "-y", "curl", "php-cli", "php-mbstring", "git", "unzip")
    exec.Run("curl", "-sS", "https://getcomposer.org/installer", "-o", "/tmp/composer-setup.php")
    exec.Run("php", "/tmp/composer-setup.php", "--install-dir=/usr/local/bin", "--filename=composer")
    
    return nil
}

// InstallPM2 installs PM2 process manager
func InstallPM2(dryRun bool) error {
    log.Info().Msg("Installing PM2")
    
    exec.Run("npm", "install", "-g", "pm2")
    exec.Run("pm2", "startup", "systemd")
    
    return nil
}

// CheckInstalled checks if a command exists
func CheckInstalled(cmd string) bool {
    _, err := exec.Run("which", cmd)
    return err == nil
}
```

### 2.3 Root Check Helper (30min)
Add to `pkg/utils/utils.go`:
```go
package utils

import (
    "os"
    "fmt"
)

func RequireRoot() {
    if os.Geteuid() != 0 {
        fmt.Println("Error: This command requires root privileges. Run with sudo.")
        os.Exit(1)
    }
}
```

## Todo List

- [ ] Create install command structure
- [ ] Implement PHP installer
- [ ] Implement Node.js installer
- [ ] Implement Go installer
- [ ] Implement MySQL installer
- [ ] Implement Redis installer
- [ ] Implement Composer installer
- [ ] Implement PM2 installer
- [ ] Add root check
- [ ] Test each installer on fresh Ubuntu

## Success Criteria

- [ ] `vps install php 8.2` installs PHP 8.2 with FPM
- [ ] `vps install node 20` installs Node.js 20.x
- [ ] `vps install go 1.22` installs Go 1.22
- [ ] `vps install mysql` installs MySQL 8.0
- [ ] `vps install redis` installs Redis
- [ ] `vps install composer` installs Composer
- [ ] `vps install pm2` installs PM2 globally
- [ ] All installs idempotent (safe to run twice)
- [ ] `--dry-run` shows commands without executing

## Risk Assessment

| Risk | Mitigation |
|------|------------|
| apt lock timeout | Add retry logic, check for running apt |
| Network failures | Check curl exit codes, retry |
| Version not available | Validate version before download |

## Next Steps

→ Phase 3: Website Management
