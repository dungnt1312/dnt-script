# Phase 5: SSL Management

## Overview
- **Priority:** P1
- **Status:** Pending
- **Effort:** 3h
- **Depends on:** Phase 1, Phase 3 (site management)

Implement `vps ssl` command for Let's Encrypt certificate management via certbot.

## Key Insights
- certbot is standard for Let's Encrypt
- Wildcard certs require DNS challenge (Cloudflare)
- Rate limits: 50 certs/week per domain
- Auto-renewal via cron

## Requirements

### Functional
- `vps ssl create myapp.com` - Standard cert via HTTP challenge
- `vps ssl create myapp.com --wildcard` - Wildcard via DNS (Cloudflare)
- `vps ssl renew` - Renew all certificates
- `vps ssl list` - List certs with expiry dates

### Non-Functional
- Check cert existence before creating
- Validate domain ownership
- Set up auto-renewal cron
- Handle rate limit errors gracefully

## Architecture

```
vps ssl <action> <domain> [flags]
     │
     ▼
internal/commands/ssl.go
     │
     ▼
internal/services/ssl.go
     │
     ▼
internal/runner/executor.go → certbot
```

## Related Code Files

### Create
| File | Purpose |
|------|---------|
| `internal/commands/ssl.go` | SSL command definition |
| `internal/services/ssl.go` | SSL management logic |

## Implementation Steps

### 5.1 SSL Command (30min)
File: `internal/commands/ssl.go`
```go
package commands

import (
    "github.com/spf13/cobra"
    "github.com/yourusername/vps-cli/internal/services"
)

var (
    sslWildcard bool
)

var sslCmd = &cobra.Command{
    Use:   "ssl",
    Short: "Manage SSL certificates",
}

var sslCreateCmd = &cobra.Command{
    Use:   "create <domain>",
    Short: "Create SSL certificate",
    Args:  cobra.ExactArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        services.CreateSSLCert(args[0], sslWildcard, dryRun)
    },
}

var sslRenewCmd = &cobra.Command{
    Use:   "renew",
    Short: "Renew all certificates",
    Run: func(cmd *cobra.Command, args []string) {
        services.RenewSSLCerts(dryRun)
    },
}

var sslListCmd = &cobra.Command{
    Use:   "list",
    Short: "List SSL certificates",
    Run: func(cmd *cobra.Command, args []string) {
        services.ListSSLCerts()
    },
}

func init() {
    rootCmd.AddCommand(sslCmd)
    sslCmd.AddCommand(sslCreateCmd, sslRenewCmd, sslListCmd)
    
    sslCreateCmd.Flags().BoolVar(&sslWildcard, "wildcard", false, "Create wildcard certificate")
}
```

### 5.2 SSL Service (1.5h)
File: `internal/services/ssl.go`
```go
package services

import (
    "fmt"
    "os"
    "strings"
    "time"
    "github.com/yourusername/vps-cli/pkg/utils"
    "github.com/rs/zerolog/log"
)

// CreateSSLCert creates a Let's Encrypt certificate
func CreateSSLCert(domain string, wildcard bool, dryRun bool) error {
    utils.RequireRoot()
    
    // Check if certbot installed
    if !CheckInstalled("certbot") {
        log.Info().Msg("Installing certbot...")
        exec.Run("apt-get", "install", "-y", "certbot", "python3-certbot-nginx")
    }
    
    // Check existing cert
    certPath := fmt.Sprintf("/etc/letsencrypt/live/%s/fullchain.pem", domain)
    if _, err := os.Stat(certPath); err == nil {
        log.Info().Msg("Certificate already exists. Use 'vps ssl renew' to renew.")
        return nil
    }
    
    if dryRun {
        log.Info().Msgf("[DRY-RUN] Would create SSL cert for %s (wildcard: %v)", domain, wildcard)
        return nil
    }
    
    if wildcard {
        return createWildcardCert(domain)
    }
    
    return createStandardCert(domain)
}

func createStandardCert(domain string) error {
    log.Info().Str("domain", domain).Msg("Creating standard SSL certificate")
    
    // Ensure site is enabled first
    EnableSite(domain, false)
    
    // Use nginx plugin
    _, err := exec.Run("certbot", "--nginx", "-d", domain, "-d", "www."+domain,
        "--non-interactive", "--agree-tos", "--email", getConfigEmail(),
        "--redirect")
    
    if err != nil {
        return fmt.Errorf("certbot failed: %w", err)
    }
    
    // Setup auto-renewal
    setupAutoRenewal()
    
    log.Info().Msg("SSL certificate created successfully")
    return nil
}

func createWildcardCert(domain string) error {
    log.Info().Str("domain", domain).Msg("Creating wildcard SSL certificate")
    
    // Check for Cloudflare API credentials
    cfToken := os.Getenv("CF_Token")
    cfEmail := os.Getenv("CF_Account_Email")
    
    if cfToken == "" || cfEmail == "" {
        return fmt.Errorf("wildcard certificates require Cloudflare API credentials. Set CF_Token and CF_Account_Email")
    }
    
    // Install DNS plugin
    exec.Run("apt-get", "install", "-y", "python3-certbot-dns-cloudflare")
    
    // Create credentials file
    credsContent := fmt.Sprintf(`
dns_cloudflare_api_token = %s
`, cfToken)
    
    credsPath := "/root/.secrets/certbot/cloudflare.ini"
    os.MkdirAll("/root/.secrets/certbot", 0700)
    os.WriteFile(credsPath, []byte(credsContent), 0600)
    
    // Run certbot with DNS challenge
    _, err := exec.Run("certbot", "certonly",
        "--dns-cloudflare",
        "--dns-cloudflare-credentials", credsPath,
        "-d", domain,
        "-d", "*."+domain,
        "--non-interactive",
        "--agree-tos",
        "--email", getConfigEmail())
    
    if err != nil {
        return fmt.Errorf("wildcard cert creation failed: %w", err)
    }
    
    // Update nginx config for SSL
    updateNginxForSSL(domain)
    
    log.Info().Msg("Wildcard certificate created successfully")
    return nil
}

// RenewSSLCerts renews all certificates
func RenewSSLCerts(dryRun bool) error {
    utils.RequireRoot()
    
    if dryRun {
        log.Info().Msg("[DRY-RUN] Would renew all SSL certificates")
        return nil
    }
    
    log.Info().Msg("Renewing SSL certificates")
    
    output, err := exec.Run("certbot", "renew", "--quiet")
    if err != nil {
        return fmt.Errorf("renewal failed: %w", err)
    }
    
    // Reload nginx if certs were renewed
    if strings.Contains(output, "renewed") {
        exec.Run("systemctl", "reload", "nginx")
    }
    
    log.Info().Msg("Certificate renewal complete")
    return nil
}

// ListSSLCerts lists all certificates with expiry
func ListSSLCerts() {
    output, err := exec.Run("certbot", "certificates")
    if err != nil {
        log.Error().Err(err).Msg("Failed to list certificates")
        return
    }
    
    fmt.Println("SSL Certificates:")
    fmt.Println("==================")
    fmt.Println(output)
}

func setupAutoRenewal() {
    // Add cron job for auto-renewal
    cronJob := "0 3 * * * /usr/bin/certbot renew --quiet --post-hook 'systemctl reload nginx'"
    
    // Check if already exists
    current, _ := exec.Run("crontab", "-l")
    if strings.Contains(current, "certbot renew") {
        return
    }
    
    // Add to crontab
    exec.Run("bash", "-c", fmt.Sprintf("(crontab -l 2>/dev/null; echo '%s') | crontab -", cronJob))
    log.Info().Msg("Auto-renewal cron job added")
}

func getConfigEmail() string {
    email := viper.GetString("acme_email")
    if email == "" {
        email = "admin@example.com" // Should prompt or require
    }
    return email
}

func updateNginxForSSL(domain string) {
    // Read current config, add SSL block
    // Or use certbot --nginx for automatic update
    exec.Run("certbot", "install", "--cert-name", domain, 
        "--nginx", "-d", domain, "-d", "www."+domain)
}
```

### 5.3 Email Config (30min)
Add to config command:
```go
var configGetCmd = &cobra.Command{
    Use:   "get <key>",
    Short: "Get config value",
    Args:  cobra.ExactArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        fmt.Println(viper.GetString(args[0]))
    },
}
```

## Todo List

- [ ] Create ssl command structure
- [ ] Implement standard cert creation
- [ ] Implement wildcard cert creation
- [ ] Implement cert renewal
- [ ] Implement cert listing
- [ ] Add auto-renewal cron setup
- [ ] Add ACME email config
- [ ] Test HTTP challenge
- [ ] Test DNS challenge (Cloudflare)

## Success Criteria

- [ ] `vps ssl create myapp.com` creates standard cert
- [ ] `vps ssl create myapp.com --wildcard` creates wildcard (with CF creds)
- [ ] `vps ssl renew` renews all certs
- [ ] `vps ssl list` shows certs with expiry
- [ ] Auto-renewal cron installed
- [ ] Nginx config updated with SSL
- [ ] HTTP to HTTPS redirect configured

## Risk Assessment

| Risk | Mitigation |
|------|------------|
| Rate limit exceeded | Check existing certs, dry-run first |
| DNS propagation delay | Retry logic for DNS challenges |
| Cloudflare API changes | Document required permissions |

## Next Steps

→ Phase 6: System Status
