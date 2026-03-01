package site

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/dungnt/vps-cli/internal/config"
	"github.com/dungnt/vps-cli/internal/utils"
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

	if err := m.createDocumentRoot(root); err != nil {
		return err
	}

	if err := m.createPHPFPMPool(domain, phpVersion); err != nil {
		return err
	}

	nginxData := NginxConfig{
		Domain:     domain,
		Root:       root,
		PHPVersion: phpVersion,
	}
	if err := m.nginx.CreateConfig("nginx-php.conf", domain, nginxData); err != nil {
		return err
	}

	if err := m.nginx.Enable(domain); err != nil {
		return err
	}

	var dbName string
	if createDB {
		dbName = strings.ReplaceAll(domain, ".", "_")
		dbUser := dbName
		dbPass := generatePassword(16)

		utils.Logger.Info().Str("database", dbName).Str("user", dbUser).Str("password", dbPass).Msg("Database credentials")
	}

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

	m.nginx.Remove(domain)

	if site.Type == "php" {
		m.removePHPFPMPool(domain, site.PHPVersion)
	}

	if site.SystemdService != "" {
		m.systemd.Remove(site.SystemdService)
	}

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

	chown := exec.Command("chown", "-R", "www-data:www-data", root)
	return chown.Run()
}

func (m *Manager) loadPHPTemplate() (string, error) {
	return m.nginx.loadTemplate("php-fpm.conf")
}

func (m *Manager) createPHPFPMPool(domain, phpVersion string) error {
	tmplContent, err := m.loadPHPTemplate()
	if err != nil {
		return err
	}

	tmpl, err := template.New("php-fpm.conf").Parse(tmplContent)
	if err != nil {
		return err
	}

	poolData := struct {
		Domain     string
		PHPVersion string
	}{
		Domain:     domain,
		PHPVersion: phpVersion,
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
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*"
	b := make([]byte, length)
	rand.Read(b)
	for i := range b {
		b[i] = chars[int(b[i])%len(chars)]
	}
	return string(b)
}
