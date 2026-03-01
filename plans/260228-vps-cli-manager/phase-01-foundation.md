# Phase 1: Foundation

## Overview
- **Priority:** P1 (Blocking)
- **Status:** Pending
- **Effort:** 4h

Set up project scaffold, dependencies, core infrastructure components (config, executor, templates).

## Key Insights
- Cobra is industry standard for Go CLIs - use it
- Viper + YAML for config provides flexibility
- Shell executor must capture output + errors for debugging
- Templates must be valid Nginx syntax

## Requirements

### Functional
- Project structure as specified
- Root command with version, help
- Config file read/write
- Shell command execution with logging
- Nginx config templates

### Non-Functional
- Go 1.22+ compatibility
- Cross-compilation support (amd64)
- <10MB binary size
- Fast startup (<100ms)

## Architecture

```
vps-cli/
├── cmd/vps/main.go              # Entry point
├── internal/
│   ├── commands/root.go         # Root command
│   ├── runner/executor.go       # Shell wrapper
│   ├── config/config.go         # Viper wrapper
│   └── templates/
│       ├── nginx-php.conf.tmpl
│       ├── nginx-node.conf.tmpl
│       └── nginx-go.conf.tmpl
├── pkg/utils/
│   ├── utils.go
│   ├── confirm.go
│   └── validate.go
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## Related Code Files

### Create
| File | Purpose |
|------|---------|
| `cmd/vps/main.go` | Entry point, init cobra |
| `internal/commands/root.go` | Root command definition |
| `internal/runner/executor.go` | Command execution wrapper |
| `internal/config/config.go` | Config management |
| `internal/templates/*.tmpl` | Nginx config templates |
| `pkg/utils/utils.go` | Common helpers |
| `pkg/utils/confirm.go` | Confirmation prompts |
| `pkg/utils/validate.go` | Input validation |
| `go.mod` | Dependencies |
| `Makefile` | Build targets |
| `README.md` | Documentation |

## Implementation Steps

### 1.1 Project Initialization (30min)
```bash
mkdir -p vps-cli/{cmd/vps,internal/{commands,runner,config,templates,services},pkg/utils}
cd vps-cli
go mod init github.com/yourusername/vps-cli
```

### 1.2 Dependencies (15min)
```bash
go get github.com/spf13/cobra@latest
go get github.com/spf13/viper@latest
go get github.com/rs/zerolog@latest
go get github.com/AlecAivazis/survey/v2@latest
```

### 1.3 Root Command (45min)
File: `internal/commands/root.go`
```go
package commands

import (
    "github.com/spf13/cobra"
)

var (
    cfgFile string
    verbose bool
    dryRun  bool
)

var rootCmd = &cobra.Command{
    Use:   "vps",
    Short: "Ubuntu VPS management CLI",
    Long:  "Self-hosted CLI for managing Ubuntu VPS servers",
}

func Execute() error {
    return rootCmd.Execute()
}

func init() {
    cobra.OnInitialize(initConfig)
    rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default ~/.vps-cli/config.yaml)")
    rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
    rootCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "show what would be done without executing")
}
```

### 1.4 Config Management (45min)
File: `internal/config/config.go`
```go
package config

import (
    "os"
    "path/filepath"
    "github.com/spf13/viper"
)

type Config struct {
    BackupDir   string `mapstructure:"backup_dir"`
    SitesDir    string `mapstructure:"sites_dir"`
    MysqlRoot   string `mapstructure:"mysql_root_password"`
}

var Cfg Config

func Init(cfgFile string) error {
    home, _ := os.UserHomeDir()
    configDir := filepath.Join(home, ".vps-cli")
    
    if cfgFile != "" {
        viper.SetConfigFile(cfgFile)
    } else {
        viper.AddConfigPath(configDir)
        viper.SetConfigType("yaml")
        viper.SetConfigName("config")
    }
    
    viper.SetDefault("backup_dir", "/var/backups/vps-cli")
    viper.SetDefault("sites_dir", filepath.Join(configDir, "sites"))
    
    // Create dirs if not exist
    os.MkdirAll(configDir, 0755)
    os.MkdirAll(viper.GetString("sites_dir"), 0755)
    os.MkdirAll(viper.GetString("backup_dir"), 0755)
    
    if err := viper.ReadInConfig(); err != nil {
        // Create default config
        viper.SafeWriteConfig()
    }
    
    return viper.Unmarshal(&Cfg)
}
```

### 1.5 Shell Executor (45min)
File: `internal/runner/executor.go`
```go
package runner

import (
    "bytes"
    "os/exec"
    "strings"
    "github.com/rs/zerolog/log"
)

type Executor struct {
    DryRun bool
}

func NewExecutor(dryRun bool) *Executor {
    return &Executor{DryRun: dryRun}
}

func (e *Executor) Run(name string, args ...string) (string, error) {
    log.Debug().Str("cmd", name).Strs("args", args).Msg("executing")
    
    if e.DryRun {
        log.Info().Msgf("[DRY-RUN] %s %s", name, strings.Join(args, " "))
        return "", nil
    }
    
    cmd := exec.Command(name, args...)
    var stdout, stderr bytes.Buffer
    cmd.Stdout = &stdout
    cmd.Stderr = &stderr
    
    err := cmd.Run()
    if err != nil {
        log.Error().Err(err).Str("stderr", stderr.String()).Msg("command failed")
        return stderr.String(), err
    }
    
    return stdout.String(), nil
}

func (e *Executor) RunWithInput(input string, name string, args ...string) (string, error) {
    // For commands needing stdin (mysql import)
    cmd := exec.Command(name, args...)
    cmd.Stdin = strings.NewReader(input)
    // ... similar to Run
}
```

### 1.6 Nginx Templates (30min)
File: `internal/templates/nginx-php.conf.tmpl`
```nginx
server {
    listen 80;
    listen [::]:80;
    server_name {{.Domain}} www.{{.Domain}};
    
    root /var/www/{{.Domain}}/public;
    index index.php index.html;
    
    location / {
        try_files $uri $uri/ /index.php?$query_string;
    }
    
    location ~ \.php$ {
        fastcgi_pass unix:/run/php/php{{.PhpVersion}}-fpm.sock;
        fastcgi_param SCRIPT_FILENAME $document_root$fastcgi_script_name;
        include fastcgi_params;
    }
    
    location ~ /\.ht {
        deny all;
    }
}
```

File: `internal/templates/nginx-node.conf.tmpl`
```nginx
server {
    listen 80;
    listen [::]:80;
    server_name {{.Domain}} www.{{.Domain}};
    
    location / {
        proxy_pass http://127.0.0.1:{{.Port}};
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_cache_bypass $http_upgrade;
    }
}
```

### 1.7 Utility Functions (30min)
File: `pkg/utils/validate.go`
```go
package utils

import "regexp"

func IsValidDomain(domain string) bool {
    // Basic domain validation
    re := regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9-]{0,61}[a-zA-Z0-9](?:\.[a-zA-Z]{2,})+$`)
    return re.MatchString(domain)
}

func IsValidDbName(name string) bool {
    re := regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]{0,63}$`)
    return re.MatchString(name)
}
```

File: `pkg/utils/confirm.go`
```go
package utils

import (
    "github.com/AlecAivazis/survey/v2"
)

func Confirm(message string) bool {
    result := false
    prompt := &survey.Confirm{
        Message: message,
        Default: false,
    }
    survey.AskOne(prompt, &result)
    return result
}
```

### 1.8 Makefile (15min)
```makefile
.PHONY: build install clean

VERSION := $(shell git describe --tags --always --dirty)
LDFLAGS := -ldflags "-s -w -X main.version=$(VERSION)"

build:
	go build $(LDFLAGS) -o bin/vps ./cmd/vps

install: build
	cp bin/vps /usr/local/bin/

clean:
	rm -rf bin/

test:
	go test -v ./...

lint:
	golangci-lint run
```

## Todo List

- [ ] Initialize go module
- [ ] Add dependencies to go.mod
- [ ] Create main.go entry point
- [ ] Implement root command
- [ ] Implement config management
- [ ] Implement shell executor
- [ ] Create Nginx templates
- [ ] Create utility functions
- [ ] Create Makefile
- [ ] Test `vps --help` output

## Success Criteria

- [ ] `go build ./...` succeeds
- [ ] `./bin/vps --help` shows usage
- [ ] Config file created at `~/.vps-cli/config.yaml`
- [ ] Templates render valid Nginx configs
- [ ] Executor logs commands correctly

## Risk Assessment

| Risk | Mitigation |
|------|------------|
| Template syntax errors | Test with sample domains |
| Config permission issues | Use 0755 for dirs, 0600 for secrets |

## Next Steps

→ Phase 2: Runtime Installer (depends on this phase)
