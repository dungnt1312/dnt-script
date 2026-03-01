package site

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/dungnt/vps-cli/internal/utils"
)

const TemplatesDir = "/usr/local/share/vps-cli/templates"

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

func (n *NginxManager) loadTemplate(name string) (string, error) {
	path := filepath.Join(TemplatesDir, name)
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("template not found: %s: %w", name, err)
	}
	return string(data), nil
}

func (n *NginxManager) CreateConfig(templateName, domain string, data NginxConfig) error {
	tmplContent, err := n.loadTemplate(templateName)
	if err != nil {
		return err
	}

	tmpl, err := template.New(templateName).Parse(tmplContent)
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
