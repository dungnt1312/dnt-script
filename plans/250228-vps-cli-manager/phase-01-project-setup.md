# Phase 1: Project Setup

## Overview

**Priority:** P0 (Blocking)  
**Status:** Pending  
**Effort:** 8h

Initialize Go project structure, CLI framework, config system, logging.

## Key Insights

- Cobra auto-generates shell completions, docs
- Viper supports nested config, environment variables
- Zerolog provides structured JSON logging + pretty console
- Embed templates in binary for single-file distribution

## Requirements

### Functional
- Execute `vps` command shows help
- Support `--config` flag for custom config path
- Support `--verbose` / `-v` for debug logging
- Auto-create config directory if not exists
- Detect if running as root (required for most operations)

### Non-Functional
- Binary size < 20MB
- Startup time < 100ms
- Works on Ubuntu 22.04/24.04

## Architecture

```
vps-cli/
├── cmd/vps/main.go           # Entry point
├── internal/
│   ├── commands/
│   │   └── root.go           # Root command + flags
│   ├── config/
│   │   └── config.go         # Config struct + loader
│   └── utils/
│       ├── logger.go         # Zerolog setup
│       ├── root.go           # Root check
│       └── exec.go           # Shell executor helper
├── go.mod
├── go.sum
├── Makefile
└── .gitignore
```

## Related Code Files

| File | Action | Description |
|------|--------|-------------|
| go.mod | Create | Module definition |
| cmd/vps/main.go | Create | Entry point |
| internal/commands/root.go | Create | Root command |
| internal/config/config.go | Create | Config management |
| internal/utils/logger.go | Create | Logging setup |
| internal/utils/root.go | Create | Root check |
| internal/utils/exec.go | Create | Shell executor |
| Makefile | Create | Build commands |
| .gitignore | Create | Git ignore rules |

## Implementation Steps

### 1. Initialize Go Module (15 min)

```bash
mkdir vps-cli && cd vps-cli
go mod init github.com/yourusername/vps-cli
```

### 2. Install Dependencies (10 min)

```bash
go get github.com/spf13/cobra@latest
go get github.com/spf13/viper@latest
go get github.com/rs/zerolog@latest
go get gopkg.in/yaml.v3@latest
```

### 3. Create Directory Structure (5 min)

```bash
mkdir -p cmd/vps
mkdir -p internal/{commands,config,utils}
mkdir -p pkg/templates
```

### 4. Implement Config System (2h)

**internal/config/config.go:**
```go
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
        Path           string `yaml:"path"`
        RetentionDays  int    `yaml:"retention_days"`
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
```

### 5. Implement Logger (1h)

**internal/utils/logger.go:**
```go
package utils

import (
    "os"
    "time"
    
    "github.com/rs/zerolog"
)

var Logger zerolog.Logger

func InitLogger(verbose bool) {
    output := zerolog.ConsoleWriter{
        Out:        os.Stdout,
        TimeFormat: time.RFC3339,
    }
    
    Logger = zerolog.New(output).With().Timestamp().Logger()
    
    if verbose {
        zerolog.SetGlobalLevel(zerolog.DebugLevel)
    } else {
        zerolog.SetGlobalLevel(zerolog.InfoLevel)
    }
}
```

### 6. Implement Root Check (30 min)

**internal/utils/root.go:**
```go
package utils

import (
    "os"
    "fmt"
)

func CheckRoot() error {
    if os.Geteuid() != 0 {
        return fmt.Errorf("this command requires root privileges. Run with sudo")
    }
    return nil
}
```

### 7. Implement Shell Executor (1.5h)

**internal/utils/exec.go:**
```go
package utils

import (
    "bytes"
    "fmt"
    "os/exec"
    "strings"
)

type ExecResult struct {
    Stdout   string
    Stderr   string
    ExitCode int
    Success  bool
}

func Run(name string, args ...string) (*ExecResult, error) {
    return RunWithDir("", name, args...)
}

func RunWithDir(dir, name string, args ...string) (*ExecResult, error) {
    cmd := exec.Command(name, args...)
    if dir != "" {
        cmd.Dir = dir
    }
    
    var stdout, stderr bytes.Buffer
    cmd.Stdout = &stdout
    cmd.Stderr = &stderr
    
    Logger.Debug().
        Str("cmd", name).
        Strs("args", args).
        Msg("Executing command")
    
    err := cmd.Run()
    
    result := &ExecResult{
        Stdout:   strings.TrimSpace(stdout.String()),
        Stderr:   strings.TrimSpace(stderr.String()),
        ExitCode: 0,
        Success:  true,
    }
    
    if err != nil {
        if exitErr, ok := err.(*exec.ExitError); ok {
            result.ExitCode = exitErr.ExitCode()
            result.Success = false
        }
        return result, fmt.Errorf("command failed: %s %v: %w\nstderr: %s", 
            name, args, err, result.Stderr)
    }
    
    return result, nil
}

func RunShell(script string) (*ExecResult, error) {
    return Run("bash", "-c", script)
}

func CommandExists(name string) bool {
    _, err := exec.LookPath(name)
    return err == nil
}
```

### 8. Implement Root Command (2h)

**internal/commands/root.go:**
```go
package commands

import (
    "fmt"
    "os"
    
    "github.com/spf13/cobra"
    
    "github.com/yourusername/vps-cli/internal/config"
    "github.com/yourusername/vps-cli/internal/utils"
)

var (
    cfgFile string
    verbose bool
    Cfg     *config.Config
)

var rootCmd = &cobra.Command{
    Use:   "vps",
    Short: "VPS management CLI for Ubuntu",
    Long: `A CLI tool for managing Ubuntu VPS servers.
    
Manage runtimes (PHP, Node.js, Go), websites, SSL certificates,
databases, and system security.`,
    PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
        utils.InitLogger(verbose)
        
        var err error
        Cfg, err = config.Load(cfgFile)
        if err != nil {
            return fmt.Errorf("failed to load config: %w", err)
        }
        
        if cmd.Name() != "version" && cmd.Name() != "help" {
            if err := utils.CheckRoot(); err != nil {
                return err
            }
        }
        
        return nil
    },
}

func Execute() {
    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}

func init() {
    rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", 
        "config file (default is /etc/vps-cli/config.yaml)")
    rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, 
        "verbose output")
}

func GetConfig() *config.Config {
    return Cfg
}
```

### 9. Create Main Entry Point (30 min)

**cmd/vps/main.go:**
```go
package main

import "github.com/yourusername/vps-cli/internal/commands"

func main() {
    commands.Execute()
}
```

### 10. Create Makefile (30 min)

```makefile
.PHONY: build install clean test

BINARY=vps
MAIN=cmd/vps/main.go

build:
	go build -o $(BINARY) $(MAIN)

install: build
	cp $(BINARY) /usr/local/bin/

clean:
	rm -f $(BINARY)

test:
	go test -v ./...

fmt:
	go fmt ./...

lint:
	golangci-lint run
```

### 11. Create .gitignore (5 min)

```
vps
*.exe
*.exe~
*.dll
*.so
*.dylib
*.test
*.out
go.work
.env
.idea/
.vscode/
```

## Todo List

- [ ] Initialize Go module
- [ ] Install dependencies
- [ ] Create directory structure
- [ ] Implement config system
- [ ] Implement logger
- [ ] Implement root check
- [ ] Implement shell executor
- [ ] Implement root command
- [ ] Create main entry point
- [ ] Create Makefile
- [ ] Create .gitignore
- [ ] Build and test binary

## Success Criteria

- [ ] `go build ./...` succeeds
- [ ] `./vps` shows help output
- [ ] `./vps --verbose` enables debug logging
- [ ] `./vps --config /custom/path` loads custom config
- [ ] Config file auto-created at /etc/vps-cli/config.yaml
- [ ] Non-root execution shows error message
- [ ] Binary size < 20MB

## Risk Assessment

| Risk | Mitigation |
|------|------------|
| Viper config unmarshal issues | Use yaml.v3 directly as fallback |
| Permission denied on /etc | Check root first, clear error message |

## Next Steps

- Phase 2: Runtime Installer (depends on shell executor)
