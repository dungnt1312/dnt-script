---
title: "VPS CLI Manager"
description: "Go-based CLI tool for managing Ubuntu VPS - runtimes, sites, SSL, databases"
status: pending
priority: P1
effort: 80h
issue: null
branch: main
tags: [golang, cli, devops, ubuntu]
created: 2025-02-28
---

# VPS CLI Manager - Implementation Plan

## Overview

CLI tool viết bằng Go để quản lý Ubuntu VPS. Chạy trực tiếp trên server qua SSH. Target: personal use, có thể public sau.

**Scope:**
- Ubuntu 22.04/24.04 only
- Single server management
- Direct execution (không phải remote management)
- Nginx only web server

## Tech Stack

| Component | Choice | Rationale |
|-----------|--------|-----------|
| Language | Go 1.22+ | Fast binary, easy deployment |
| CLI Framework | Cobra | Industry standard, auto-docs |
| CLI UX | Survey | Interactive prompts |
| Config | Viper + YAML | Flexible, common pattern |
| Logging | Zerolog | Structured, fast |
| Templates | text/template | Built-in, sufficient |

## Phases

| # | Phase | Status | Effort | Link |
|---|-------|--------|--------|------|
| 1 | Project Setup | Pending | 8h | [phase-01](./phase-01-project-setup.md) |
| 2 | Runtime Installer | Pending | 16h | [phase-02](./phase-02-runtime-installer.md) |
| 3 | Site Management | Pending | 16h | [phase-03](./site-management.md) |
| 4 | SSL Management | Pending | 8h | [phase-04](./phase-04-ssl-management.md) |
| 5 | Database Management | Pending | 12h | [phase-05](./phase-05-database-management.md) |
| 6 | Status & Health | Pending | 8h | [phase-06](./phase-06-status-health.md) |
| 7 | Security | Pending | 8h | [phase-07](./phase-07-security.md) |
| 8 | Backup | Pending | 8h | [phase-08](./phase-08-backup.md) |

**Total: ~80h (2 weeks full-time)**

## Architecture

```
vps-cli/
├── cmd/
│   └── vps/main.go              # Entry point
├── internal/
│   ├── commands/                # Cobra commands
│   │   ├── root.go
│   │   ├── install.go
│   │   ├── site.go
│   │   ├── ssl.go
│   │   ├── db.go
│   │   ├── status.go
│   │   ├── secure.go
│   │   └── backup.go
│   ├── runner/                  # Shell executor
│   │   └── executor.go
│   ├── installer/               # Package installers
│   │   ├── php.go
│   │   ├── node.go
│   │   ├── golang.go
│   │   ├── mysql.go
│   │   └── redis.go
│   ├── site/                    # Site management
│   │   ├── nginx.go
│   │   └── templates.go
│   ├── ssl/                     # SSL management
│   │   └── certbot.go
│   ├── database/                # DB operations
│   │   └── mysql.go
│   ├── config/                  # Config management
│   │   └── config.go
│   └── utils/
│       └── utils.go
├── pkg/
│   └── templates/               # Embedded templates
│       ├── nginx-php.conf
│       ├── nginx-node.conf
│       └── nginx-go.conf
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## Key Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Web Server | Nginx only | Simplicity, market share |
| PHP Source | ondrej/php PPA | Standard, multi-version |
| Node Source | NodeSource | Official, simple |
| Config Location | /etc/vps-cli/ | System-level tool |
| Backup Storage | Local first | Add S3 later |
| Nginx Style | sites-available/enabled | Ubuntu standard |
| PHP-FPM | Pool per site | Isolation |
| Node/Go Process | Systemd | Native, reliable |

## Dependencies

### System Requirements
- Ubuntu 22.04/24.04
- sudo access
- systemd

### Go Dependencies
```go
require (
    github.com/spf13/cobra v1.8.0
    github.com/spf13/viper v1.18.0
    github.com/AlecAivazis/survey/v2 v2.3.7
    github.com/rs/zerolog v1.31.0
    gopkg.in/yaml.v3 v3.0.1
)
```

## Commands Reference

```
vps install php 8.2 [--ext=mysql,redis,curl]
vps install node 20
vps install go 1.22
vps install mysql
vps install redis
vps install composer
vps install pm2

vps site create <domain> --php=8.2 [--mysql]
vps site create <domain> --node --port=3000
vps site create <domain> --go --port=8080
vps site list
vps site remove <domain>
vps site enable <domain>
vps site disable <domain>

vps ssl create <domain> [--wildcard]
vps ssl renew
vps ssl list

vps db create <name> --user=<user> --password=<pass>
vps db list
vps db dump <name> > backup.sql
vps db import <name> < backup.sql
vps db drop <name>

vps status [--services] [--ports] [--security]

vps secure firewall
vps secure ssh
vps secure fail2ban
vps secure update

vps backup create [--sites=all] [--dbs=all]
vps backup list
vps backup restore <file>
```

## Config Schema

```yaml
# /etc/vps-cli/config.yaml
version: "1.0"
server:
  hostname: myserver
  timezone: UTC

nginx:
  sites_available: /etc/nginx/sites-available
  sites_enabled: /etc/nginx/sites-enabled

php:
  default_version: "8.2"
  versions: ["8.1", "8.2", "8.3"]

mysql:
  host: localhost
  port: 3306

backup:
  path: /var/backups/vps-cli
  retention_days: 30
```

## Sites Registry

```yaml
# /etc/vps-cli/sites.yaml
sites:
  myapp.com:
    type: php
    php_version: "8.2"
    root: /var/www/myapp.com
    ssl: true
    database: myapp_db
    created: 2025-02-28T10:00:00Z
  
  api.myapp.com:
    type: node
    port: 3000
    root: /var/www/api.myapp.com
    ssl: true
    systemd_service: api-myapp
    created: 2025-02-28T11:00:00Z
```

## Risk Assessment

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| Package conflicts | Medium | High | Version pinning, pre-flight checks |
| Nginx config errors | Medium | High | Validate before reload, backup configs |
| Certbot rate limits | Low | Medium | Implement dry-run, cache certs |
| MySQL root access | Medium | High | Secure credential storage |
| Breaking changes in Ubuntu | Low | Medium | Version detection, compatibility checks |

## Security Considerations

1. **Credential Storage**
   - MySQL passwords in /etc/vps-cli/ with 600 permissions
   - Root access only

2. **Command Execution**
   - Validate all inputs
   - Escape shell arguments
   - No raw string interpolation

3. **File Permissions**
   - Config files: 600
   - Scripts: 700
   - Logs: 640

4. **Backup Security**
   - Encrypt sensitive data
   - Restrict backup directory access

## Unresolved Questions

None currently. All decisions documented above.

## Next Steps

1. Start with Phase 1: Project Setup
2. Implement incrementally: install → site → ssl → db
3. Test each phase on fresh Ubuntu VM
4. Document as you go
