# Phase 7: Security

## Overview

**Priority:** P2  
**Status:** Pending  
**Effort:** 8h

Security hardening: firewall setup, SSH hardening, fail2ban configuration, system updates.

## Key Insights

- UFW is Ubuntu's standard firewall
- SSH hardening critical for remote servers
- fail2ban prevents brute force attacks
- Keep it simple, don't over-engineer

## Requirements

### Functional

```
vps secure firewall           # Setup UFW (22, 80, 443)
vps secure ssh                # Harden SSH config
vps secure fail2ban           # Install & configure fail2ban
vps secure update             # apt update && apt upgrade -y
vps secure all                # Run all security measures
```

### Non-Functional

- Idempotent operations
- Backup configs before changes
- Don't lock out user

## Architecture

```
internal/
├── commands/
│   └── secure.go             # Secure command
├── security/
│   ├── firewall.go           # UFW operations
│   ├── ssh.go                # SSH hardening
│   └── fail2ban.go           # fail2ban setup
```

## Related Code Files

| File | Action | Description |
|------|--------|-------------|
| internal/commands/secure.go | Create | Secure command |
| internal/security/firewall.go | Create | UFW management |
| internal/security/ssh.go | Create | SSH hardening |
| internal/security/fail2ban.go | Create | fail2ban setup |

## Implementation Steps

### 1. Implement Firewall Manager (2h)

**internal/security/firewall.go:**
```go
package security

import (
    "fmt"
    "strings"
    
    "github.com/yourusername/vps-cli/internal/utils"
)

type FirewallManager struct{}

func NewFirewallManager() *FirewallManager {
    return &FirewallManager{}
}

func (f *FirewallManager) Setup() error {
    utils.Logger.Info().Msg("Setting up UFW firewall")
    
    // Ensure UFW is installed
    if !utils.CommandExists("ufw") {
        utils.Logger.Info().Msg("Installing UFW...")
        if _, err := utils.Run("apt-get", "install", "-y", "ufw"); err != nil {
            return fmt.Errorf("failed to install UFW: %w", err)
        }
    }
    
    // Reset UFW
    utils.Run("ufw", "--force", "reset")
    
    // Default policies
    utils.Run("ufw", "default", "deny", "incoming")
    utils.Run("ufw", "default", "allow", "outgoing")
    
    // Allow SSH first (critical!)
    if err := f.AllowPort("22", "tcp", "SSH"); err != nil {
        return fmt.Errorf("failed to allow SSH: %w", err)
    }
    
    // Allow HTTP/HTTPS
    f.AllowPort("80", "tcp", "HTTP")
    f.AllowPort("443", "tcp", "HTTPS")
    
    // Enable UFW
    if _, err := utils.Run("ufw", "--force", "enable"); err != nil {
        return fmt.Errorf("failed to enable UFW: %w", err)
    }
    
    utils.Logger.Info().Msg("UFW firewall configured successfully")
    return nil
}

func (f *FirewallManager) AllowPort(port, protocol, comment string) error {
    args := []string{"allow", fmt.Sprintf("%s/%s", port, protocol)}
    if comment != "" {
        args = append(args, "comment", comment)
    }
    
    _, err := utils.Run("ufw", args...)
    return err
}

func (f *FirewallManager) DenyPort(port, protocol string) error {
    _, err := utils.Run("ufw", "deny", fmt.Sprintf("%s/%s", port, protocol))
    return err
}

func (f *FirewallManager) AllowPortFrom(port, protocol, fromIP string) error {
    _, err := utils.Run("ufw", "allow", "from", fromIP, "to", "any", "port", port, "proto", protocol)
    return err
}

func (f *FirewallManager) Status() (string, error) {
    result, err := utils.Run("ufw", "status", "numbered")
    if err != nil {
        return "", err
    }
    return result.Stdout, nil
}

func (f *FirewallManager) Disable() error {
    _, err := utils.Run("ufw", "disable")
    return err
}

func (f *FirewallManager) Reset() error {
    _, err := utils.Run("ufw", "--force", "reset")
    return err
}

type FirewallRule struct {
    Number    int
    Action    string
    From      string
    To        string
    Protocol  string
    Comment   string
}

func (f *FirewallManager) ListRules() ([]FirewallRule, error) {
    result, err := utils.Run("ufw", "status", "numbered")
    if err != nil {
        return nil, err
    }
    
    var rules []FirewallRule
    lines := strings.Split(result.Stdout, "\n")
    
    for _, line := range lines {
        if !strings.Contains(line, "]") {
            continue
        }
        
        // Parse: [ 1] allow 22/tcp (SSH)
        var rule FirewallRule
        fmt.Sscanf(line, "[%d] %s %s", &rule.Number, &rule.Action, &rule.To)
        
        if strings.Contains(rule.To, "(") {
            parts := strings.Split(rule.To, "(")
            rule.To = parts[0]
            if len(parts) > 1 {
                rule.Comment = strings.TrimSuffix(parts[1], ")")
            }
        }
        
        rules = append(rules, rule)
    }
    
    return rules, nil
}

func (f *FirewallManager) DeleteRule(number int) error {
    _, err := utils.Run("ufw", "--force", "delete", fmt.Sprintf("%d", number))
    return err
}
```

### 2. Implement SSH Hardening (2h)

**internal/security/ssh.go:**
```go
package security

import (
    "bufio"
    "fmt"
    "os"
    "strings"
    
    "github.com/yourusername/vps-cli/internal/utils"
)

type SSHManager struct {
    configPath string
}

func NewSSHManager() *SSHManager {
    return &SSHManager{
        configPath: "/etc/ssh/sshd_config",
    }
}

type SSHConfig struct {
    PermitRootLogin        bool
    PasswordAuthentication bool
    PubkeyAuthentication   bool
    Port                   int
    MaxAuthTries           int
    ClientAliveInterval    int
}

func (s *SSHManager) Harden() error {
    utils.Logger.Info().Msg("Hardening SSH configuration")
    
    // Backup original config
    if err := s.backupConfig(); err != nil {
        return err
    }
    
    // Read current config
    lines, err := s.readConfig()
    if err != nil {
        return err
    }
    
    // Apply hardening
    hardening := map[string]string{
        "PermitRootLogin":         "no",
        "PasswordAuthentication":  "no",
        "PubkeyAuthentication":    "yes",
        "MaxAuthTries":            "3",
        "ClientAliveInterval":     "300",
        "ClientAliveCountMax":     "2",
        "X11Forwarding":           "no",
        "AllowAgentForwarding":    "no",
        "AllowTcpForwarding":      "no",
    }
    
    newLines := s.applySettings(lines, hardening)
    
    // Write new config
    if err := s.writeConfig(newLines); err != nil {
        return err
    }
    
    // Validate config
    if _, err := utils.Run("sshd", "-t"); err != nil {
        // Restore backup on error
        s.restoreBackup()
        return fmt.Errorf("SSH config validation failed: %w", err)
    }
    
    utils.Logger.Info().Msg("SSH hardened successfully. Restart SSH to apply changes.")
    utils.Logger.Warn().Msg("Ensure you have SSH key access before restarting!")
    
    return nil
}

func (s *SSHManager) backupConfig() error {
    return utils.RunShell(fmt.Sprintf("cp %s %s.bak", s.configPath, s.configPath))
}

func (s *SSHManager) restoreBackup() error {
    return utils.RunShell(fmt.Sprintf("cp %s.bak %s", s.configPath, s.configPath))
}

func (s *SSHManager) readConfig() ([]string, error) {
    file, err := os.Open(s.configPath)
    if err != nil {
        return nil, err
    }
    defer file.Close()
    
    var lines []string
    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        lines = append(lines, scanner.Text())
    }
    
    return lines, scanner.Err()
}

func (s *SSHManager) applySettings(lines []string, settings map[string]string) []string {
    found := make(map[string]bool)
    var newLines []string
    
    for _, line := range lines {
        trimmed := strings.TrimSpace(line)
        
        // Skip empty lines and comments
        if trimmed == "" || strings.HasPrefix(trimmed, "#") {
            newLines = append(newLines, line)
            continue
        }
        
        // Check if this line sets one of our settings
        parts := strings.Fields(line)
        if len(parts) >= 1 {
            key := parts[0]
            if newValue, ok := settings[key]; ok {
                newLines = append(newLines, fmt.Sprintf("%s %s", key, newValue))
                found[key] = true
                continue
            }
        }
        
        newLines = append(newLines, line)
    }
    
    // Add missing settings
    for key, value := range settings {
        if !found[key] {
            newLines = append(newLines, fmt.Sprintf("%s %s", key, value))
        }
    }
    
    return newLines
}

func (s *SSHManager) writeConfig(lines []string) error {
    file, err := os.Create(s.configPath)
    if err != nil {
        return err
    }
    defer file.Close()
    
    for _, line := range lines {
        fmt.Fprintln(file, line)
    }
    
    return nil
}

func (s *SSHManager) Restart() error {
    _, err := utils.Run("systemctl", "restart", "sshd")
    return err
}

func (s *SSHManager) ChangePort(port int) error {
    utils.Logger.Info().Int("port", port).Msg("Changing SSH port")
    
    lines, err := s.readConfig()
    if err != nil {
        return err
    }
    
    settings := map[string]string{
        "Port": fmt.Sprintf("%d", port),
    }
    
    newLines := s.applySettings(lines, settings)
    return s.writeConfig(newLines)
}

func (s *SSHManager) GetConfig() (*SSHConfig, error) {
    lines, err := s.readConfig()
    if err != nil {
        return nil, err
    }
    
    cfg := &SSHConfig{
        Port:                 22,
        MaxAuthTries:         6,
        ClientAliveInterval:  0,
    }
    
    for _, line := range lines {
        parts := strings.Fields(line)
        if len(parts) < 2 {
            continue
        }
        
        key := parts[0]
        value := parts[1]
        
        switch key {
        case "PermitRootLogin":
            cfg.PermitRootLogin = value == "yes"
        case "PasswordAuthentication":
            cfg.PasswordAuthentication = value == "yes"
        case "PubkeyAuthentication":
            cfg.PubkeyAuthentication = value == "yes"
        case "Port":
            fmt.Sscanf(value, "%d", &cfg.Port)
        case "MaxAuthTries":
            fmt.Sscanf(value, "%d", &cfg.MaxAuthTries)
        case "ClientAliveInterval":
            fmt.Sscanf(value, "%d", &cfg.ClientAliveInterval)
        }
    }
    
    return cfg, nil
}
```

### 3. Implement Fail2ban Setup (1.5h)

**internal/security/fail2ban.go:**
```go
package security

import (
    "fmt"
    "os"
    
    "github.com/yourusername/vps-cli/internal/utils"
)

type Fail2banManager struct{}

func NewFail2banManager() *Fail2banManager {
    return &Fail2banManager{}
}

func (f *Fail2banManager) Setup() error {
    utils.Logger.Info().Msg("Setting up fail2ban")
    
    // Install fail2ban
    if !utils.CommandExists("fail2ban-client") {
        utils.Logger.Info().Msg("Installing fail2ban...")
        if _, err := utils.Run("apt-get", "install", "-y", "fail2ban"); err != nil {
            return fmt.Errorf("failed to install fail2ban: %w", err)
        }
    }
    
    // Create local config
    if err := f.createLocalConfig(); err != nil {
        return err
    }
    
    // Create jail configurations
    if err := f.configureJails(); err != nil {
        return err
    }
    
    // Enable and start
    if _, err := utils.Run("systemctl", "enable", "fail2ban"); err != nil {
        return err
    }
    if _, err := utils.Run("systemctl", "restart", "fail2ban"); err != nil {
        return err
    }
    
    utils.Logger.Info().Msg("fail2ban configured successfully")
    return nil
}

func (f *Fail2banManager) createLocalConfig() error {
    config := `[DEFAULT]
bantime = 1h
findtime = 10m
maxretry = 5
ignoreip = 127.0.0.1/8

[sshd]
enabled = true
port = ssh
filter = sshd
logpath = /var/log/auth.log
maxretry = 3
bantime = 1h
`
    
    return os.WriteFile("/etc/fail2ban/jail.local", []byte(config), 0644)
}

func (f *Fail2banManager) configureJails() error {
    // Add nginx jail
    nginxJail := `
[nginx-http-auth]
enabled = true
port = http,https
filter = nginx-http-auth
logpath = /var/log/nginx/*error.log
maxretry = 3
bantime = 1h

[nginx-limit-req]
enabled = true
port = http,https
filter = nginx-limit-req
logpath = /var/log/nginx/*error.log
maxretry = 5
bantime = 1h

[nginx-botsearch]
enabled = true
port = http,https
filter = nginx-botsearch
logpath = /var/log/nginx/*access.log
maxretry = 2
bantime = 24h
`
    
    return os.WriteFile("/etc/fail2ban/jail.d/nginx.conf", []byte(nginxJail), 0644)
}

func (f *Fail2banManager) Status() (string, error) {
    result, err := utils.Run("fail2ban-client", "status")
    if err != nil {
        return "inactive", nil
    }
    return result.Stdout, nil
}

func (f *Fail2banManager) JailStatus(jail string) (string, error) {
    result, err := utils.Run("fail2ban-client", "status", jail)
    if err != nil {
        return "", err
    }
    return result.Stdout, nil
}

func (f *Fail2banManager) Unban(ip string) error {
    // Try each jail
    jails := []string{"sshd", "nginx-http-auth", "nginx-limit-req"}
    for _, jail := range jails {
        utils.Run("fail2ban-client", "set", jail, "unbanip", ip)
    }
    return nil
}

func (f *Fail2banManager) ListBanned(jail string) ([]string, error) {
    result, err := utils.Run("fail2ban-client", "status", jail)
    if err != nil {
        return nil, err
    }
    
    // Parse output to extract banned IPs
    // Banned IP list:    192.168.1.1
    var ips []string
    lines := strings.Split(result.Stdout, "\n")
    for _, line := range lines {
        if strings.Contains(line, "Banned IP list:") {
            ipList := strings.TrimPrefix(line, "Banned IP list:")
            for _, ip := range strings.Fields(ipList) {
                if ip != "" {
                    ips = append(ips, ip)
                }
            }
        }
    }
    
    return ips, nil
}
```

### 4. Implement System Update (1h)

```go
// Add to security package

func SystemUpdate() error {
    utils.Logger.Info().Msg("Updating system packages")
    
    utils.Logger.Info().Msg("Running apt update...")
    if _, err := utils.Run("apt-get", "update"); err != nil {
        return fmt.Errorf("apt update failed: %w", err)
    }
    
    utils.Logger.Info().Msg("Running apt upgrade...")
    if _, err := utils.Run("apt-get", "upgrade", "-y"); err != nil {
        return fmt.Errorf("apt upgrade failed: %w", err)
    }
    
    utils.Logger.Info().Msg("Running apt autoremove...")
    utils.Run("apt-get", "autoremove", "-y")
    
    utils.Logger.Info().Msg("System updated successfully")
    return nil
}

func SecurityUpdate() error {
    utils.Logger.Info().Msg("Applying security updates")
    
    if _, err := utils.Run("apt-get", "update"); err != nil {
        return err
    }
    
    _, err := utils.Run("unattended-upgrade")
    return err
}
```

### 5. Create Secure Command (1.5h)

**internal/commands/secure.go:**
```go
package commands

import (
    "github.com/spf13/cobra"
    
    "github.com/yourusername/vps-cli/internal/security"
    "github.com/yourusername/vps-cli/internal/utils"
)

var secureCmd = &cobra.Command{
    Use:   "secure",
    Short: "Security hardening commands",
}

var secureFirewallCmd = &cobra.Command{
    Use:   "firewall",
    Short: "Setup UFW firewall",
    Run:   runSecureFirewall,
}

var secureSSLCmd = &cobra.Command{
    Use:   "ssh",
    Short: "Harden SSH configuration",
    Run:   runSecureSSH,
}

var secureFail2banCmd = &cobra.Command{
    Use:   "fail2ban",
    Short: "Setup fail2ban",
    Run:   runSecureFail2ban,
}

var secureUpdateCmd = &cobra.Command{
    Use:   "update",
    Short: "Update system packages",
    Run:   runSecureUpdate,
}

var secureAllCmd = &cobra.Command{
    Use:   "all",
    Short: "Apply all security measures",
    Run:   runSecureAll,
}

func init() {
    rootCmd.AddCommand(secureCmd)
    secureCmd.AddCommand(secureFirewallCmd, secureSSLCmd, secureFail2banCmd, secureUpdateCmd, secureAllCmd)
}

func runSecureFirewall(cmd *cobra.Command, args []string) {
    mgr := security.NewFirewallManager()
    
    if err := mgr.Setup(); err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to setup firewall")
    }
    
    status, _ := mgr.Status()
    fmt.Println(status)
}

func runSecureSSH(cmd *cobra.Command, args []string) {
    mgr := security.NewSSHManager()
    
    // Show current config first
    cfg, _ := mgr.GetConfig()
    utils.Logger.Info().
        Bool("root_login", cfg.PermitRootLogin).
        Bool("password_auth", cfg.PasswordAuthentication).
        Int("port", cfg.Port).
        Msg("Current SSH config")
    
    if err := mgr.Harden(); err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to harden SSH")
    }
    
    utils.Logger.Info().Msg("SSH hardened. Restart with: systemctl restart sshd")
    utils.Logger.Warn().Msg("Make sure you have SSH key access before restarting!")
}

func runSecureFail2ban(cmd *cobra.Command, args []string) {
    mgr := security.NewFail2banManager()
    
    if err := mgr.Setup(); err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to setup fail2ban")
    }
    
    status, _ := mgr.Status()
    fmt.Println(status)
}

func runSecureUpdate(cmd *cobra.Command, args []string) {
    if err := security.SystemUpdate(); err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to update system")
    }
}

func runSecureAll(cmd *cobra.Command, args []string) {
    utils.Logger.Info().Msg("Applying all security measures...")
    
    // Firewall
    utils.Logger.Info().Msg("[1/4] Setting up firewall...")
    if err := security.NewFirewallManager().Setup(); err != nil {
        utils.Logger.Error().Err(err).Msg("Firewall setup failed")
    }
    
    // Fail2ban
    utils.Logger.Info().Msg("[2/4] Setting up fail2ban...")
    if err := security.NewFail2banManager().Setup(); err != nil {
        utils.Logger.Error().Err(err).Msg("fail2ban setup failed")
    }
    
    // SSH
    utils.Logger.Info().Msg("[3/4] Hardening SSH...")
    if err := security.NewSSHManager().Harden(); err != nil {
        utils.Logger.Error().Err(err).Msg("SSH hardening failed")
    }
    
    // Updates
    utils.Logger.Info().Msg("[4/4] Updating system...")
    if err := security.SystemUpdate(); err != nil {
        utils.Logger.Error().Err(err).Msg("System update failed")
    }
    
    utils.Logger.Info().Msg("Security hardening complete!")
    utils.Logger.Warn().Msg("Restart SSH to apply changes: systemctl restart sshd")
}
```

## Todo List

- [ ] Implement firewall manager
- [ ] Implement SSH hardening
- [ ] Implement fail2ban setup
- [ ] Implement system update
- [ ] Create secure commands
- [ ] Test on VM (ensure no lockout)
- [ ] Add confirmation prompts for dangerous operations

## Success Criteria

- [ ] `vps secure firewall` sets up UFW with 22, 80, 443 open
- [ ] `vps secure ssh` disables root login and password auth
- [ ] `vps secure fail2ban` installs and configures fail2ban
- [ ] `vps secure update` runs apt update && upgrade
- [ ] `vps secure all` runs all security measures
- [ ] Original configs backed up before changes
- [ ] SSH config validated before applying

## Risk Assessment

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| Lock out from server | Medium | Critical | Backup configs, validate, warn user |
| UFW blocks SSH | Low | Critical | Allow SSH first, confirm before enable |
| SSH config invalid | Low | High | Validate with sshd -t before applying |

## Next Steps

- Phase 8: Backup
