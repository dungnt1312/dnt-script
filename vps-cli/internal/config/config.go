package config

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

const (
	ConfigDir  = "/etc/vps-cli"
	ConfigFile = "config.yaml"
)

type Config struct {
	Version string `yaml:"version"`
	Server  struct {
		Hostname string `yaml:"hostname"`
		Timezone string `yaml:"timezone"`
	} `yaml:"server"`
	Nginx struct {
		SitesAvailable string `yaml:"sites_available"`
		SitesEnabled   string `yaml:"sites_enabled"`
	} `yaml:"nginx"`
	PHP struct {
		DefaultVersion string   `yaml:"default_version"`
		Versions       []string `yaml:"versions"`
	} `yaml:"php"`
	MySQL struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	} `yaml:"mysql"`
	Backup struct {
		Path          string `yaml:"path"`
		RetentionDays int    `yaml:"retention_days"`
	} `yaml:"backup"`
}

func Load(cfgFile string) (*Config, error) {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(ConfigDir)
	}

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			return createDefaultConfig()
		}
		return nil, err
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func createDefaultConfig() (*Config, error) {
	cfg := &Config{
		Version: "1.0",
	}
	cfg.Server.Timezone = "UTC"
	cfg.Nginx.SitesAvailable = "/etc/nginx/sites-available"
	cfg.Nginx.SitesEnabled = "/etc/nginx/sites-enabled"
	cfg.PHP.DefaultVersion = "8.2"
	cfg.PHP.Versions = []string{"8.1", "8.2", "8.3"}
	cfg.MySQL.Host = "localhost"
	cfg.MySQL.Port = 3306
	cfg.Backup.Path = "/var/backups/vps-cli"
	cfg.Backup.RetentionDays = 30

	if err := os.MkdirAll(ConfigDir, 0755); err != nil {
		return nil, err
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return nil, err
	}

	err = os.WriteFile(filepath.Join(ConfigDir, ConfigFile), data, 0644)
	return cfg, err
}
