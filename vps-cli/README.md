# VPS CLI Manager

Self-hosted CLI tool for managing Ubuntu VPS servers.

## Installation

```bash
git clone https://github.com/dnt/vps-cli.git
cd vps-cli
make install
```

## Usage

```bash
vps --help
```

## Commands

### Runtime Installation
```bash
vps install php 8.2
vps install php 8.2 --ext=mysql,redis,curl
vps install node 20
vps install go 1.22
vps install mysql
vps install redis
vps install composer
vps install pm2
```

### Website Management
```bash
vps site create myapp.com --php=8.2
vps site create api.myapp.com --node --port=3000
vps site create app.myapp.com --go --port=8080
vps site list
vps site enable myapp.com
vps site disable myapp.com
vps site remove myapp.com
```

### SSL Certificates
```bash
vps ssl create myapp.com
vps ssl create myapp.com --wildcard
vps ssl renew
vps ssl list
```

### Database
```bash
vps db create myapp_db --user=myuser --password=secret
vps db list
vps db dump myapp_db > backup.sql
vps db import myapp_db < backup.sql
vps db drop myapp_db
```

### System Status
```bash
vps status
vps status --services
vps status --ports
vps status --security
```

### Security
```bash
vps secure firewall
vps secure ssh
vps secure fail2ban
vps secure update
```

### Backup
```bash
vps backup create --sites=all --dbs=all
vps backup create myapp.com
vps backup list
vps backup restore backup-2024-02-28.tar.gz
```

## Configuration

Config file: `~/.vps-cli/config.yaml`

```yaml
backup_dir: /var/backups/vps-cli
sites_dir: ~/.vps-cli/sites
mysql_root_password: ""
```

## Requirements

- Ubuntu 20.04+ or Debian 11+
- Root/sudo privileges
- Go 1.22+ (for building)

## License

MIT
