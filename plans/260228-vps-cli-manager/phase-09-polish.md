# Phase 9: Polish & Documentation

## Overview
- **Priority:** P2
- **Status:** Pending
- **Effort:** 1h
- **Depends on:** All previous phases

Final polish: error handling, validation, documentation, and release preparation.

## Key Insights
- Good errors save debugging time
- README is the first impression
- Makefile enables easy installation
- Version embedding helps support

## Requirements

### Functional
- Comprehensive error messages
- Input validation
- Colored output consistently
- README documentation
- Makefile for build/install

### Non-Functional
- Single binary distribution
- Version info embedded
- Help text for all commands

## Implementation Steps

### 9.1 Error Handling Enhancement (20min)

Create `pkg/utils/errors.go`:
```go
package utils

import (
    "fmt"
    "github.com/fatih/color"
)

var (
    red    = color.New(color.FgRed).SprintFunc()
    yellow = color.New(color.FgYellow).SprintFunc()
)

type VpsError struct {
    Op  string // Operation that failed
    Err error  // Underlying error
    Msg string // User-friendly message
}

func (e *VpsError) Error() string {
    return fmt.Sprintf("%s: %s", e.Op, e.Err)
}

func (e *VpsError) UserMessage() string {
    if e.Msg != "" {
        return e.Msg
    }
    return e.Error()
}

func PrintError(err error) {
    if vpsErr, ok := err.(*VpsError); ok {
        fmt.Printf("%s %s\n", red("Error:"), vpsErr.UserMessage())
    } else {
        fmt.Printf("%s %s\n", red("Error:"), err.Error())
    }
}

func PrintWarning(msg string) {
    fmt.Printf("%s %s\n", yellow("Warning:"), msg)
}

func PrintSuccess(msg string) {
    fmt.Printf("%s %s\n", color.New(color.FgGreen).SprintFunc()("✓"), msg)
}
```

### 9.2 Version Embedding (15min)

Update `cmd/vps/main.go`:
```go
package main

import (
    "github.com/yourusername/vps-cli/internal/commands"
)

var (
    version = "dev"
    commit  = "none"
    date    = "unknown"
)

func main() {
    commands.SetVersion(version, commit, date)
    if err := commands.Execute(); err != nil {
        os.Exit(1)
    }
}
```

Add version command to `internal/commands/root.go`:
```go
var versionCmd = &cobra.Command{
    Use:   "version",
    Short: "Print version information",
    Run: func(cmd *cobra.Command, args []string) {
        fmt.Printf("vps-cli %s\n", version)
        fmt.Printf("  Commit: %s\n", commit)
        fmt.Printf("  Built:  %s\n", buildDate)
    },
}
```

### 9.3 Makefile (15min)

```makefile
.PHONY: build install clean test lint release

VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
DATE := $(shell date +%Y-%m-%d)
LDFLAGS := -ldflags "-s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)"

# Build for current platform
build:
	go build $(LDFLAGS) -o bin/vps ./cmd/vps

# Install to /usr/local/bin
install: build
	cp bin/vps /usr/local/bin/vps
	chmod +x /usr/local/bin/vps

# Clean build artifacts
clean:
	rm -rf bin/
	go clean

# Run tests
test:
	go test -v -race ./...

# Run linter
lint:
	golangci-lint run ./...

# Build for release (Linux amd64)
release:
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o releases/vps-linux-amd64 ./cmd/vps
	cd releases && tar -czvf vps-cli-$(VERSION)-linux-amd64.tar.gz vps-linux-amd64

# Development with hot reload (requires air)
dev:
	air

# Generate docs
docs:
	go run ./cmd/vps docs --dir ./docs/cli
```

### 9.4 README Documentation (20min)

```markdown
# VPS CLI Manager

A self-hosted CLI tool for managing Ubuntu VPS servers.

## Features

- **Runtime Installer**: Install PHP, Node.js, Go, MySQL, Redis, Composer, PM2
- **Website Management**: Create, list, enable, disable, remove sites
- **SSL Management**: Let's Encrypt certificates via certbot
- **Database Operations**: Create, list, dump, import, drop MySQL databases
- **System Status**: CPU, RAM, disk, services, ports monitoring
- **Security Hardening**: UFW firewall, SSH hardening, fail2ban
- **Backup & Restore**: Full or per-site backup with database dumps

## Installation

### From Release
```bash
curl -sL https://github.com/yourusername/vps-cli/releases/latest/download/vps-cli-linux-amd64.tar.gz | tar xz
sudo mv vps-linux-amd64 /usr/local/bin/vps
```

### From Source
```bash
git clone https://github.com/yourusername/vps-cli.git
cd vps-cli
make install
```

## Quick Start

```bash
# Install PHP 8.2 with MySQL
vps install php 8.2
vps install mysql

# Create a PHP website
vps site create myapp.com --php=8.2 --mysql

# Add SSL certificate
vps ssl create myapp.com

# Check system status
vps status
```

## Commands

| Command | Description |
|---------|-------------|
| `vps install <runtime>` | Install runtime (php, node, go, mysql, redis, composer, pm2) |
| `vps site <action>` | Manage websites |
| `vps ssl <action>` | Manage SSL certificates |
| `vps db <action>` | Manage databases |
| `vps status` | Show system status |
| `vps secure <action>` | Security hardening |
| `vps backup <action>` | Backup management |

## Configuration

Config stored at `~/.vps-cli/config.yaml`:

```yaml
backup_dir: /var/backups/vps-cli
sites_dir: ~/.vps-cli/sites
mysql_root_password: your_password
acme_email: your@email.com
```

## Requirements

- Ubuntu 20.04+ or Debian 11+
- Root/sudo privileges
- Go 1.22+ (for building from source)

## License

MIT
```

### 9.5 .gitignore (5min)

```
# Binaries
bin/
releases/
*.exe
*.exe~
*.dll
*.so
*.dylib

# Go
*.test
*.out
go.work

# IDE
.idea/
.vscode/
*.swp
*.swo

# OS
.DS_Store
Thumbs.db

# Test coverage
coverage.out
coverage.html
```

## Todo List

- [ ] Implement error types
- [ ] Add version command
- [ ] Update Makefile
- [ ] Write README.md
- [ ] Create .gitignore
- [ ] Add godoc comments
- [ ] Test installation process
- [ ] Test release build

## Success Criteria

- [ ] `vps version` shows version info
- [ ] `vps --help` shows all commands
- [ ] `make install` works on fresh Ubuntu
- [ ] README covers all features
- [ ] Single binary < 15MB
- [ ] No panics on invalid input

## Final Checklist

Before release:
- [ ] All 7 modules functional
- [ ] Tests pass
- [ ] Documentation complete
- [ ] Release binary builds
- [ ] Installation tested on fresh VPS
- [ ] Error messages helpful
- [ ] No hardcoded values

## Unresolved Questions

1. **Distribution**: GitHub releases only, or also Homebrew/AUR?
2. **Config encryption**: Should MySQL password be encrypted in config?
3. **Multi-server**: Plan for future multi-server support?
4. **Auto-updates**: Built-in self-update mechanism?
5. **Telemetry**: Anonymous usage analytics?
