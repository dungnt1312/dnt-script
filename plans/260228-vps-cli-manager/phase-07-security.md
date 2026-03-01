# Phase 7: Security

## Overview
- **Priority:** P1
- **Status:** Pending
- **Effort:** 3h
- **Depends on:** Phase 1

Implement `vps secure` command for server hardening.

## Key Insights
- UFW is standard for Ubuntu firewall
- SSH hardening requires careful testing
- fail2ban protects against brute force
- Always backup configs before modification

## Requirements

### Functional
- `vps secure firewall` - Setup UFW (22, 80, 443)
- `vps secure ssh` - Harden SSH config
- `vps secure fail2ban` - Install & configure fail2ban
- `vps secure update` - apt update && upgrade

### Non-Functional
- Idempotent operations
- Backup configs before changes
- Test SSH before disconnecting
- Clear warnings for risky changes

## Architecture

```
vps secure <action> [flags]
     │
     ▼
internal/commands/secure.go
     │
     ▼
internal/services/security.go
     │
     ├── ufw commands
     ├── /etc/ssh/sshd_config
     └── /etc/fail2ban/
```

## Related Code Files

### Create
| File | Purpose |
|------|---------|
| `internal/commands/secure.go` | Secure command definition |
| `internal/services/security.go` | Security hardening logic |

## Implementation Steps

### 7.1 Secure Command (30min)
File: `internal/commands/secure.go`
```go
package commands

import (
    "github.com/spf13/cobra"
    "github.com/yourusername/vps-cli/internal/services"
)

var (
    sshPort      int
    sshAllowRoot bool
)

var secureCmd = &cobra.Command{
    Use:   "secure",
    Short: "Server security hardening",
}

var secureFirewallCmd = &cobra.Command{
    Use:   "firewall",
    Short: "Setup UFW firewall",
    Run: func(cmd *cobra.Command, args []string) {
        services.SetupFirewall(dryRun)
    },
}

var secureSshCmd = &cobra.Command{
    Use:   "ssh",
    Short: "Harden SSH configuration",
    Run: func(cmd *cobra.Command, args []string) {
        services.HardenSSH(sshPort, sshAllowRoot, dryRun)
    },
}

var secureFail2banCmd = &cobra.Command{
    Use:   "fail2ban",
    Short: "Setup fail2ban",
    Run: func(cmd *cobra.Command, args []string) {
        services.SetupFail2ban(dryRun)
    },
}

var secureUpdateCmd = &cobra.Command{
    Use:   "update",
    Short: "Update system packages",
    Run: func(cmd *cobra.Command, args []string) {
        services.SystemUpdate(dryRun)
    },
}

func init() {
    rootCmd.AddCommand(secureCmd)
    secureCmd.AddCommand(secureFirewallCmd, secureSshCmd, secureFail2banCmd, secureUpdateCmd)
    
    secureSshCmd.Flags().IntVar(&sshPort, "port", 22, "SSH port")
    secureSshCmd.Flags().BoolVar(&sshAllowRoot, "allow-root", false, "Allow root login (not recommended)")
}
```

### 7.2 Security Service (2h)
File: `internal/services/security.go`
```go
package services

import (
    "fmt"
    "os"
    "strings"
    "github.com/yourusername/vps-cli/pkg/utils"
    "github.com/rs/zerolog/log"
)

// SetupFirewall configures UFW
func SetupFirewall(dryRun bool) error {
    utils.RequireRoot()
    
    log.Info().Msg("Setting up UFW firewall")
    
    if dryRun {
        log.Info().Msg("[DRY-RUN] Would configure UFW:")
        log.Info().Msg("  - Default deny incoming")
        log.Info().Msg("  - Default allow outgoing")
        log.Info().Msg("  - Allow SSH (22)")
        log.Info().Msg("  - Allow HTTP (80)")
        log.Info().Msg("  - Allow HTTPS (443)")
        log.Info().Msg("  - Enable firewall")
        return nil
    }
    
    // Check UFW installed
    if !CheckInstalled("ufw") {
        exec.Run("apt-get", "install", "-y", "ufw")
    }
    
    // Reset to clean state
    exec.Run("ufw", "--force", "reset")
    
    // Default policies
    exec.Run("ufw", "default", "deny", "incoming")
    exec.Run("ufw", "default", "allow", "outgoing")
    
    // Allow essential ports
    exec.Run("ufw", "allow", "22/tcp")
    exec.Run("ufw", "allow", "80/tcp")
    exec.Run("ufw", "allow", "443/tcp")
    
    // Enable
    exec.Run("ufw", "--force", "enable")
    
    // Show status
    output, _ := exec.Run("ufw", "status", "verbose")
    fmt.Println(output)
    
    log.Info().Msg("Firewall configured successfully")
    return nil
}

// HardenSSH secures SSH configuration
func HardenSSH(port int, allowRoot bool, dryRun bool) error {
    utils.RequireRoot()
    
    log.Info().Msg("Hardening SSH configuration")
    
    configPath := "/etc/ssh/sshd_config"
    
    // Backup original
    if !dryRun {
        backupPath := configPath + ".bak"
        exec.Run("cp", configPath, backupPath)
        log.Info().Str("backup", backupPath).Msg("Backup created")
    }
    
    if dryRun {
        log.Info().Msg("[DRY-RUN] Would modify sshd_config:")
        log.Info().Msg("  - Disable root login")
        log.Info().Msg("  - Disable password authentication")
        log.Info().Msg("  - Change port if specified")
        return nil
    }
    
    // Read current config
    content, err := os.ReadFile(configPath)
    if err != nil {
        return fmt.Errorf("cannot read sshd_config: %w", err)
    }
    
    lines := strings.Split(string(content), "\n")
    var newLines []string
    
    changes := make(map[string]string)
    changes["PermitRootLogin"] = "no"
    changes["PasswordAuthentication"] = "no"
    changes["PubkeyAuthentication"] = "yes"
    
    if port != 22 {
        changes["Port"] = fmt.Sprintf("%d", port)
    }
    
    if allowRoot {
        changes["PermitRootLogin"] = "yes"
    }
    
    // Modify existing lines or add new
    modified := make(map[string]bool)
    for _, line := range lines {
        trimmed := strings.TrimSpace(line)
        if strings.HasPrefix(trimmed, "#") || trimmed == "" {
            newLines = append(newLines, line)
            continue
        }
        
        parts := strings.Fields(trimmed)
        if len(parts) >= 2 {
            key := parts[0]
            if newVal, exists := changes[key]; exists {
                newLines = append(newLines, fmt.Sprintf("%s %s", key, newVal))
                modified[key] = true
                continue
            }
        }
        newLines = append(newLines, line)
    }
    
    // Add missing settings
    for key, val := range changes {
        if !modified[key] {
            newLines = append(newLines, fmt.Sprintf("%s %s", key, val))
        }
    }
    
    // Write new config
    newContent := strings.Join(newLines, "\n")
    os.WriteFile(configPath, []byte(newContent), 0644)
    
    // Validate config
    if _, err := exec.Run("sshd", "-t"); err != nil {
        // Restore backup
        exec.Run("cp", backupPath, configPath)
        return fmt.Errorf("invalid SSH config, restored backup")
    }
    
    // Test new connection before applying
    log.Warn().Msg("IMPORTANT: Test SSH connection in a new terminal before disconnecting!")
    log.Warn().Msg("Run: ssh -p %d user@host", port)
    
    // Restart SSH
    if !utils.Confirm("Restart SSH service now? (Ensure you have another terminal open)") {
        log.Info().Msg("SSH not restarted. Run: systemctl restart sshd")
        return nil
    }
    
    exec.Run("systemctl", "restart", "sshd")
    log.Info().Msg("SSH hardened successfully")
    
    return nil
}

// SetupFail2ban installs and configures fail2ban
func SetupFail2ban(dryRun bool) error {
    utils.RequireRoot()
    
    log.Info().Msg("Setting up fail2ban")
    
    if dryRun {
        log.Info().Msg("[DRY-RUN] Would install and configure fail2ban")
        return nil
    }
    
    // Install
    exec.Run("apt-get", "update")
    exec.Run("apt-get", "install", "-y", "fail2ban")
    
    // Create jail.local
    jailConfig := `[DEFAULT]
bantime = 1h
findtime = 10m
maxretry = 5

[sshd]
enabled = true
port = ssh
filter = sshd
logpath = /var/log/auth.log
maxretry = 3

[nginx-http-auth]
enabled = true
filter = nginx-http-auth
port = http,https
logpath = /var/log/nginx/*error.log
`
    
    jailPath := "/etc/fail2ban/jail.local"
    os.WriteFile(jailPath, []byte(jailConfig), 0644)
    
    // Enable and start
    exec.Run("systemctl", "enable", "fail2ban")
    exec.Run("systemctl", "restart", "fail2ban")
    
    // Show status
    output, _ := exec.Run("fail2ban-client", "status")
    fmt.Println(output)
    
    log.Info().Msg("Fail2ban configured successfully")
    return nil
}

// SystemUpdate runs apt update and upgrade
func SystemUpdate(dryRun bool) error {
    log.Info().Msg("Updating system packages")
    
    if dryRun {
        log.Info().Msg("[DRY-RUN] Would run: apt update && apt upgrade -y")
        return nil
    }
    
    utils.RequireRoot()
    
    log.Info().Msg("Running apt update...")
    exec.Run("apt-get", "update")
    
    if utils.Confirm("Proceed with apt upgrade?") {
        log.Info().Msg("Running apt upgrade...")
        exec.Run("DEBIAN_FRONTEND=noninteractive", "apt-get", "upgrade", "-y")
    }
    
    if utils.Confirm("Clean up unused packages?") {
        exec.Run("apt-get", "autoremove", "-y")
        exec.Run("apt-get", "autoclean")
    }
    
    log.Info().Msg("System update complete")
    return nil
}
```

## Todo List

- [ ] Create secure command structure
- [ ] Implement firewall setup
- [ ] Implement SSH hardening
- [ ] Implement fail2ban setup
- [ ] Implement system update
- [ ] Add config backup
- [ ] Add confirmation prompts
- [ ] Test SSH changes carefully
- [ ] Test firewall rules

## Success Criteria

- [ ] `vps secure firewall` sets up UFW
- [ ] `vps secure ssh` hardens SSH
- [ ] `vps secure fail2ban` installs fail2ban
- [ ] `vps secure update` updates packages
- [ ] Config backups created
- [ ] Confirmation for destructive ops
- [ ] SSH config validated before restart

## Risk Assessment

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| Lock out from SSH | Medium | Critical | Test config, warn user, require confirmation |
| Block legitimate traffic | Low | High | Default to common ports only |
| fail2ban bans owner | Low | Medium | Document how to unban |

## Next Steps

→ Phase 8: Backup
