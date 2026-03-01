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
