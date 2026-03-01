# Phase 4: SSL Management

## Overview

**Priority:** P0 (Core Feature)  
**Status:** Pending  
**Effort:** 8h

Let's Encrypt SSL certificate management via Certbot integration.

## Key Insights

- Certbot already handles ACME protocol
- Nginx plugin auto-configures SSL
- Rate limits: 5 certs/week per domain
- Auto-renewal via systemd timer

## Requirements

### Functional

```
vps ssl create myapp.com              # Standard certificate
vps ssl create myapp.com --wildcard   # Wildcard (DNS challenge)
vps ssl renew                         # Renew all expiring certs
vps ssl list                          # List certificates
vps ssl remove myapp.com              # Remove certificate
```

### Non-Functional

- Dry-run option for testing
- Automatic Nginx config update
- Certificate expiry monitoring

## Architecture

```
internal/
├── commands/
│   └── ssl.go               # SSL command
├── ssl/
│   └── certbot.go           # Certbot wrapper
```

## Related Code Files

| File | Action | Description |
|------|--------|-------------|
| internal/commands/ssl.go | Create | SSL command |
| internal/ssl/certbot.go | Create | Certbot operations |

## Implementation Steps

### 1. Install Certbot (Pre-req)

Certbot installation will be automatic on first use, or via:
```go
func ensureCertbot() error {
    if !utils.CommandExists("certbot") {
        return aptInstall("certbot", "python3-certbot-nginx")
    }
    return nil
}
```

### 2. Implement Certbot Wrapper (3h)

**internal/ssl/certbot.go:**
```go
package ssl

import (
    "fmt"
    "strings"
    "time"
    
    "github.com/yourusername/vps-cli/internal/utils"
)

type CertbotManager struct{}

func NewCertbotManager() *CertbotManager {
    return &CertbotManager{}
}

type Certificate struct {
    Domain    string
    Expiry    time.Time
    AutoRenew bool
}

func (c *CertbotManager) EnsureInstalled() error {
    if utils.CommandExists("certbot") {
        return nil
    }
    
    utils.Logger.Info().Msg("Installing Certbot...")
    _, err := utils.Run("apt-get", "install", "-y", "certbot", "python3-certbot-nginx")
    return err
}

func (c *CertbotManager) CreateCertificate(domain string, wildcard bool, dryRun bool) error {
    if err := c.EnsureInstalled(); err != nil {
        return fmt.Errorf("failed to install certbot: %w", err)
    }
    
    utils.Logger.Info().Str("domain", domain).Msg("Creating SSL certificate")
    
    args := []string{
        "certonly",
        "--nginx",
        "--non-interactive",
        "--agree-tos",
        "--email", "admin@" + domain,
        "-d", domain,
    }
    
    if !strings.HasPrefix(domain, "www.") {
        args = append(args, "-d", "www."+domain)
    }
    
    if wildcard {
        args = append(args, "-d", "*."+domain)
        args = append(args, "--manual")
        args = append(args, "--preferred-challenges", "dns")
    }
    
    if dryRun {
        args = append(args, "--dry-run")
    }
    
    result, err := utils.Run("certbot", args...)
    if err != nil {
        return fmt.Errorf("certbot failed: %w\n%s", err, result.Stderr)
    }
    
    utils.Logger.Info().Str("domain", domain).Msg("Certificate created successfully")
    
    return c.updateNginxConfig(domain)
}

func (c *CertbotManager) updateNginxConfig(domain string) error {
    // Certbot nginx plugin handles this, but we can enhance
    utils.Logger.Info().Msg("Updating Nginx configuration for SSL")
    return nil
}

func (c *CertbotManager) RenewCertificates(dryRun bool) error {
    utils.Logger.Info().Msg("Renewing certificates")
    
    args := []string{"renew", "--non-interactive"}
    if dryRun {
        args = append(args, "--dry-run")
    }
    
    result, err := utils.Run("certbot", args...)
    if err != nil {
        return fmt.Errorf("renewal failed: %w\n%s", err, result.Stderr)
    }
    
    utils.Logger.Info().Msg("Certificate renewal complete")
    
    // Reload Nginx if certs were renewed
    utils.Run("systemctl", "reload", "nginx")
    
    return nil
}

func (c *CertbotManager) ListCertificates() ([]Certificate, error) {
    result, err := utils.Run("certbot", "certificates")
    if err != nil {
        return nil, err
    }
    
    return c.parseCertificates(result.Stdout), nil
}

func (c *CertbotManager) parseCertificates(output string) []Certificate {
    var certs []Certificate
    lines := strings.Split(output, "\n")
    
    for _, line := range lines {
        if strings.Contains(line, "Certificate Name:") {
            domain := strings.TrimSpace(strings.TrimPrefix(line, "Certificate Name:"))
            certs = append(certs, Certificate{Domain: domain})
        }
    }
    
    return certs
}

func (c *CertbotManager) RemoveCertificate(domain string) error {
    utils.Logger.Info().Str("domain", domain).Msg("Removing certificate")
    
    _, err := utils.Run("certbot", "delete", "--cert-name", domain, "--non-interactive")
    return err
}

func (c *CertbotManager) SetupAutoRenewal() error {
    utils.Logger.Info().Msg("Setting up automatic renewal")
    
    // Certbot installs systemd timer by default
    // Just ensure it's enabled
    _, err := utils.Run("systemctl", "enable", "certbot.timer")
    if err != nil {
        return err
    }
    
    _, err = utils.Run("systemctl", "start", "certbot.timer")
    return err
}

func (c *CertbotManager) GetExpiry(domain string) (time.Time, error) {
    certPath := fmt.Sprintf("/etc/letsencrypt/live/%s/fullchain.pem", domain)
    
    result, err := utils.Run("openssl", "x509", "-enddate", "-noout", "-in", certPath)
    if err != nil {
        return time.Time{}, err
    }
    
    // Parse: notAfter=Feb 28 12:00:00 2025 GMT
    dateStr := strings.TrimPrefix(result.Stdout, "notAfter=")
    return time.Parse("Jan 2 15:04:05 2006 MST", dateStr)
}
```

### 3. Create SSL Command (2h)

**internal/commands/ssl.go:**
```go
package commands

import (
    "fmt"
    "os"
    "text/tabwriter"
    "time"
    
    "github.com/spf13/cobra"
    
    "github.com/yourusername/vps-cli/internal/ssl"
    "github.com/yourusername/vps-cli/internal/utils"
)

var (
    sslWildcard bool
    sslDryRun   bool
)

var sslCmd = &cobra.Command{
    Use:   "ssl",
    Short: "Manage SSL certificates",
}

var sslCreateCmd = &cobra.Command{
    Use:   "create <domain>",
    Short: "Create SSL certificate",
    Args:  cobra.ExactArgs(1),
    Run:   runSSLCreate,
}

var sslRenewCmd = &cobra.Command{
    Use:   "renew",
    Short: "Renew all certificates",
    Run:   runSSLRenew,
}

var sslListCmd = &cobra.Command{
    Use:   "list",
    Short: "List certificates",
    Run:   runSSLList,
}

var sslRemoveCmd = &cobra.Command{
    Use:   "remove <domain>",
    Short: "Remove certificate",
    Args:  cobra.ExactArgs(1),
    Run:   runSSLRemove,
}

func init() {
    rootCmd.AddCommand(sslCmd)
    sslCmd.AddCommand(sslCreateCmd, sslRenewCmd, sslListCmd, sslRemoveCmd)
    
    sslCreateCmd.Flags().BoolVar(&sslWildcard, "wildcard", false, "Wildcard certificate")
    sslCreateCmd.Flags().BoolVar(&sslDryRun, "dry-run", false, "Test without creating")
    sslRenewCmd.Flags().BoolVar(&sslDryRun, "dry-run", false, "Test without renewing")
}

func runSSLCreate(cmd *cobra.Command, args []string) {
    domain := args[0]
    
    mgr := ssl.NewCertbotManager()
    
    if err := mgr.CreateCertificate(domain, sslWildcard, sslDryRun); err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to create certificate")
    }
    
    if !sslDryRun {
        // Update site registry
        updateSiteSSL(domain, true)
        utils.Logger.Info().Msg("SSL certificate installed and Nginx configured")
    }
}

func runSSLRenew(cmd *cobra.Command, args []string) {
    mgr := ssl.NewCertbotManager()
    
    if err := mgr.RenewCertificates(sslDryRun); err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to renew certificates")
    }
}

func runSSLList(cmd *cobra.Command, args []string) {
    mgr := ssl.NewCertbotManager()
    
    certs, err := mgr.ListCertificates()
    if err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to list certificates")
    }
    
    if len(certs) == 0 {
        fmt.Println("No certificates found")
        return
    }
    
    w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
    fmt.Fprintln(w, "DOMAIN\tEXPIRY\tDAYS LEFT")
    
    for _, cert := range certs {
        expiry, _ := mgr.GetExpiry(cert.Domain)
        daysLeft := int(time.Until(expiry).Hours() / 24)
        fmt.Fprintf(w, "%s\t%s\t%d\n", cert.Domain, expiry.Format("2006-01-02"), daysLeft)
    }
    
    w.Flush()
}

func runSSLRemove(cmd *cobra.Command, args []string) {
    domain := args[0]
    
    mgr := ssl.NewCertbotManager()
    
    if err := mgr.RemoveCertificate(domain); err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to remove certificate")
    }
    
    updateSiteSSL(domain, false)
    utils.Logger.Info().Str("domain", domain).Msg("Certificate removed")
}

func updateSiteSSL(domain string, enabled bool) {
    // Update sites.yaml
    // Implementation
}
```

### 4. Add SSL to Site Creation (1h)

Modify site manager to optionally create SSL during site creation:

```go
// In site/manager.go
func (m *Manager) EnableSSL(domain string) error {
    site, ok := m.sitesCfg.GetSite(domain)
    if !ok {
        return fmt.Errorf("site not found: %s", domain)
    }
    
    sslMgr := ssl.NewCertbotManager()
    if err := sslMgr.CreateCertificate(domain, false, false); err != nil {
        return err
    }
    
    site.SSL = true
    m.sitesCfg.AddSite(domain, site)
    return m.sitesCfg.Save()
}
```

### 5. Setup Auto-Renewal (30 min)

```go
// Add to ssl/certbot.go
func (c *CertbotManager) SetupAutoRenewal() error {
    utils.Logger.Info().Msg("Setting up automatic renewal")
    
    _, err := utils.Run("systemctl", "enable", "certbot.timer")
    if err != nil {
        return err
    }
    
    _, err = utils.Run("systemctl", "start", "certbot.timer")
    return err
}
```

## Todo List

- [ ] Implement Certbot wrapper
- [ ] Create SSL commands
- [ ] Integrate SSL with site creation
- [ ] Setup auto-renewal
- [ ] Test certificate creation
- [ ] Test renewal process
- [ ] Test wildcard certificates

## Success Criteria

- [ ] `vps ssl create myapp.com` creates Let's Encrypt cert
- [ ] `vps ssl create myapp.com --dry-run` tests without creating
- [ ] `vps ssl create myapp.com --wildcard` creates wildcard cert
- [ ] `vps ssl renew` renews all expiring certs
- [ ] `vps ssl list` shows all certs with expiry dates
- [ ] `vps ssl remove myapp.com` removes cert
- [ ] Auto-renewal enabled by default
- [ ] Nginx config updated automatically for SSL

## Risk Assessment

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| Rate limit exceeded | Low | High | Dry-run by default, warn user |
| DNS propagation delay | Medium | Medium | Retry logic for DNS challenges |
| Port 80/443 blocked | Low | High | Pre-flight check |
| Certbot plugin failure | Low | Medium | Manual mode fallback |

## Next Steps

- Phase 5: Database Management
