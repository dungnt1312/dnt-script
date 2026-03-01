package ssl

import (
	"fmt"
	"strings"
	"time"

	"github.com/dungnt/vps-cli/internal/utils"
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

	dateStr := strings.TrimPrefix(result.Stdout, "notAfter=")
	return time.Parse("Jan 2 15:04:05 2006 MST", dateStr)
}
