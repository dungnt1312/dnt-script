package site

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/dungnt/vps-cli/internal/utils"
)

type SystemdManager struct{}

func NewSystemdManager() *SystemdManager {
	return &SystemdManager{}
}

type SystemdConfig struct {
	Domain      string
	Root        string
	Port        int
	Entry       string
	Binary      string
	ServiceName string
}

func (s *SystemdManager) loadTemplate(name string) (string, error) {
	path := filepath.Join(TemplatesDir, name)
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("template not found: %s: %w", name, err)
	}
	return string(data), nil
}

func (s *SystemdManager) CreateService(templateName, serviceName string, data SystemdConfig) error {
	tmplContent, err := s.loadTemplate(templateName)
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

	servicePath := filepath.Join("/etc/systemd/system", serviceName+".service")
	if err := os.WriteFile(servicePath, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("failed to write service: %w", err)
	}

	_, err = utils.Run("systemctl", "daemon-reload")
	return err
}

func (s *SystemdManager) Enable(serviceName string) error {
	_, err := utils.Run("systemctl", "enable", serviceName)
	return err
}

func (s *SystemdManager) Start(serviceName string) error {
	_, err := utils.Run("systemctl", "start", serviceName)
	return err
}

func (s *SystemdManager) Stop(serviceName string) error {
	_, err := utils.Run("systemctl", "stop", serviceName)
	return err
}

func (s *SystemdManager) Disable(serviceName string) error {
	utils.Run("systemctl", "stop", serviceName)
	_, err := utils.Run("systemctl", "disable", serviceName)
	return err
}

func (s *SystemdManager) Remove(serviceName string) error {
	s.Stop(serviceName)
	s.Disable(serviceName)

	servicePath := filepath.Join("/etc/systemd/system", serviceName+".service")
	if err := os.Remove(servicePath); err != nil && !os.IsNotExist(err) {
		return err
	}

	_, err := utils.Run("systemctl", "daemon-reload")
	return err
}

func (s *SystemdManager) Status(serviceName string) (string, error) {
	result, err := utils.Run("systemctl", "is-active", serviceName)
	return result.Stdout, err
}
