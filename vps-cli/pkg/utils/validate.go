package utils

import (
	"regexp"
	"strings"
)

func IsValidDomain(domain string) bool {
	domain = strings.TrimSpace(domain)
	if len(domain) < 1 || len(domain) > 253 {
		return false
	}
	re := regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`)
	return re.MatchString(domain)
}

func IsValidDbName(name string) bool {
	name = strings.TrimSpace(name)
	if len(name) < 1 || len(name) > 64 {
		return false
	}
	re := regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
	return re.MatchString(name)
}

func IsValidUsername(name string) bool {
	return IsValidDbName(name)
}

func SanitizeName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	re := regexp.MustCompile(`[^a-z0-9_-]`)
	return re.ReplaceAllString(name, "_")
}

func IsValidPort(port int) bool {
	return port > 0 && port <= 65535
}

func IsValidPhpVersion(version string) bool {
	validVersions := []string{"7.4", "8.0", "8.1", "8.2", "8.3"}
	for _, v := range validVersions {
		if version == v {
			return true
		}
	}
	return false
}
