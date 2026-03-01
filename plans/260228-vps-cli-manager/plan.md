---
title: "VPS CLI Manager - Ubuntu Server Management Tool"
description: "Self-hosted Go CLI for managing Ubuntu VPS servers with runtime installation, website management, SSL, databases, security, and backups."
status: pending
priority: P1
effort: 28h
branch: main
tags: [go, cli, devops, ubuntu, server-management]
created: 2026-02-28
---

# VPS CLI Manager - Implementation Plan

## Overview

Build `vps-cli`: A self-hosted CLI tool for managing Ubuntu VPS servers. Built with Go + Cobra framework, providing 7 core modules: runtime installer, website management, SSL, database, system status, security, and backup.

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    vps-cli (Cobra)                      │
├─────────────────────────────────────────────────────────┤
│  Commands Layer (internal/commands/)                    │
│  ├── install  ├── site    ├── ssl    ├── db            │
│  ├── status   ├── secure  ├── backup                     │
├─────────────────────────────────────────────────────────┤
│  Services Layer (internal/services/)                    │
│  ├── installer ├── site    ├── ssl    ├── database      │
│  ├── system   ├── security ├── backup                    │
├─────────────────────────────────────────────────────────┤
│  Infrastructure (internal/)                             │
│  ├── runner/executor.go    → os/exec wrapper            │
│  ├── config/config.go      → Viper + YAML               │
│  └── templates/*.tmpl      → Nginx, systemd configs     │
└─────────────────────────────────────────────────────────┘
```

## Tech Stack

| Component | Technology | Purpose |
|-----------|------------|---------|
| CLI Framework | cobra v1.8+ | Command parsing, flags |
| Config | viper + YAML | User preferences, site storage |
| Logging | zerolog | Structured, leveled logging |
| Templates | text/template | Nginx configs, systemd units |
| Prompts | survey | Interactive confirmations |
| Shell | os/exec | Command execution |

## Phases

| # | Phase | Status | Effort | Link |
|---|-------|--------|--------|------|
| 1 | Foundation | Pending | 4h | [phase-01-foundation](./phase-01-foundation.md) |
| 2 | Runtime Installer | Pending | 4h | [phase-02-runtime-installer](./phase-02-runtime-installer.md) |
| 3 | Website Management | Pending | 5h | [phase-03-website-management](./phase-03-website-management.md) |
| 4 | Database Operations | Pending | 3h | [phase-04-database](./phase-04-database.md) |
| 5 | SSL Management | Pending | 3h | [phase-05-ssl-management](./phase-05-ssl-management.md) |
| 6 | System Status | Pending | 3h | [phase-06-system-status](./phase-06-system-status.md) |
| 7 | Security | Pending | 3h | [phase-07-security](./phase-07-security.md) |
| 8 | Backup | Pending | 2h | [phase-08-backup](./phase-08-backup.md) |
| 9 | Polish & Docs | Pending | 1h | [phase-09-polish](./phase-09-polish.md) |

**Total Estimated Effort:** 28h

## Dependencies

### External Dependencies (go.mod)
```go
require (
    github.com/spf13/cobra v1.8.0
    github.com/spf13/viper v1.18.0
    github.com/rs/zerolog v1.31.0
    github.com/AlecAivazis/survey/v2 v2.3.7
    golang.org/x/term v0.16.0
)
```

### System Dependencies (Runtime)
- Ubuntu 20.04+ / Debian 11+
- Root/sudo privileges for most operations
- apt, systemctl, nginx, mysql, certbot

## Key Design Decisions

### 1. Command Structure
```
vps <command> <subcommand> [flags]
vps install php 8.2 --ext=mysql,redis
vps site create myapp.com --php=8.2 --mysql
```

### 2. Config Storage
```
~/.vps-cli/
├── config.yaml          # Global settings
└── sites/
    ├── myapp.com.yaml   # Per-site config
    └── api.myapp.com.yaml
```

### 3. Nginx Template Strategy
- Single template file per backend type (php, node, go)
- Variables: `{{.Domain}}`, `{{.Port}}`, `{{.PhpVersion}}`
- Output to `/etc/nginx/sites-available/`

### 4. Idempotency
All operations safe to run multiple times:
- Check existence before create
- Skip if already configured
- Report changes made

## Risk Assessment

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| Breaking production Nginx | Medium | High | Validate configs before reload, backup before changes |
| MySQL root password issues | Medium | High | Store in config, prompt on first use |
| Certbot rate limits | Low | Medium | Implement dry-run, cache cert info |
| Permission errors | High | Medium | Root check, clear error messages |
| Data loss on backup restore | Low | Critical | Confirmation prompts, backup before restore |

## Security Considerations

1. **Privilege Escalation**: Check for root/sudo at startup
2. **Secret Storage**: MySQL passwords in config file with 600 permissions
3. **Input Validation**: Sanitize domain names, database names
4. **Destructive Operations**: Always require confirmation
5. **Command Injection**: Use exec.Command with args, not shell strings

## Non-Goals (MVP)

- Multi-server management
- Web UI
- Docker/container orchestration
- Windows/macOS support
- Auto-scaling features

## Success Criteria

- [ ] All 7 modules functional
- [ ] Commands idempotent
- [ ] Colored, readable output
- [ ] Confirmation for destructive ops
- [ ] `--dry-run` where applicable
- [ ] Single binary distribution
- [ ] `make install` works on fresh Ubuntu
