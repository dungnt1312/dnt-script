# Phase 4: Database Operations

## Overview
- **Priority:** P1
- **Status:** Pending
- **Effort:** 3h
- **Depends on:** Phase 1, Phase 2 (MySQL install)

Implement `vps db` command for MySQL database management.

## Key Insights
- MySQL root password must be stored securely
- Use mysql CLI for operations (not drivers)
- mysqldump for backups
- Confirmation required for destructive ops

## Requirements

### Functional
- `vps db create myapp_db --user=myuser --password=secret` - Create DB + user
- `vps db list` - List all databases
- `vps db dump myapp_db > backup.sql` - Export database
- `vps db import myapp_db < backup.sql` - Import database
- `vps db drop myapp_db` - Drop database (confirm)

### Non-Functional
- Store root password in config (encrypted ideally)
- Handle special characters in passwords
- Show progress for large dumps
- Timeout for long operations

## Architecture

```
vps db <action> [name] [flags]
     │
     ▼
internal/commands/db.go
     │
     ▼
internal/services/database.go
     │
     ▼
internal/runner/executor.go → mysql, mysqldump
```

## Related Code Files

### Create
| File | Purpose |
|------|---------|
| `internal/commands/db.go` | DB command definition |
| `internal/services/database.go` | DB operations logic |

## Implementation Steps

### 4.1 DB Command (30min)
File: `internal/commands/db.go`
```go
package commands

import (
    "os"
    "github.com/spf13/cobra"
    "github.com/yourusername/vps-cli/internal/services"
)

var (
    dbUser     string
    dbPassword string
)

var dbCmd = &cobra.Command{
    Use:   "db",
    Short: "Manage MySQL databases",
}

var dbCreateCmd = &cobra.Command{
    Use:   "create <name>",
    Short: "Create database with user",
    Args:  cobra.ExactArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        services.CreateDatabase(args[0], dbUser, dbPassword)
    },
}

var dbListCmd = &cobra.Command{
    Use:   "list",
    Short: "List all databases",
    Run: func(cmd *cobra.Command, args []string) {
        services.ListDatabases()
    },
}

var dbDumpCmd = &cobra.Command{
    Use:   "dump <name>",
    Short: "Export database to stdout",
    Args:  cobra.ExactArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        services.DumpDatabase(args[0], os.Stdout)
    },
}

var dbImportCmd = &cobra.Command{
    Use:   "import <name>",
    Short: "Import database from stdin",
    Args:  cobra.ExactArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        services.ImportDatabase(args[0], os.Stdin)
    },
}

var dbDropCmd = &cobra.Command{
    Use:   "drop <name>",
    Short: "Drop database",
    Args:  cobra.ExactArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        services.DropDatabase(args[0], dryRun)
    },
}

func init() {
    rootCmd.AddCommand(dbCmd)
    dbCmd.AddCommand(dbCreateCmd, dbListCmd, dbDumpCmd, dbImportCmd, dbDropCmd)
    
    dbCreateCmd.Flags().StringVar(&dbUser, "user", "", "Database username")
    dbCreateCmd.Flags().StringVar(&dbPassword, "password", "", "Database password")
    dbCreateCmd.MarkFlagRequired("user")
    dbCreateCmd.MarkFlagRequired("password")
}
```

### 4.2 Database Service (1.5h)
File: `internal/services/database.go`
```go
package services

import (
    "fmt"
    "io"
    "os"
    "github.com/spf13/viper"
    "github.com/yourusername/vps-cli/internal/runner"
    "github.com/yourusername/vps-cli/pkg/utils"
    "github.com/rs/zerolog/log"
)

// CreateDatabase creates a MySQL database and user
func CreateDatabase(name, user, password string) error {
    utils.RequireRoot()
    
    if !utils.IsValidDbName(name) {
        return fmt.Errorf("invalid database name: %s", name)
    }
    
    rootPass := viper.GetString("mysql_root_password")
    if rootPass == "" {
        return fmt.Errorf("mysql root password not configured. Run 'vps config set mysql_root_password'")
    }
    
    log.Info().Str("db", name).Str("user", user).Msg("Creating database")
    
    // Create database
    sql := fmt.Sprintf(`
        CREATE DATABASE IF NOT EXISTS %s CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
        CREATE USER IF NOT EXISTS '%s'@'localhost' IDENTIFIED BY '%s';
        GRANT ALL PRIVILEGES ON %s.* TO '%s'@'localhost';
        FLUSH PRIVILEGES;
    `, name, user, password, name, user)
    
    exec := runner.NewExecutor(false)
    _, err := exec.RunWithInput(sql, "mysql", "-u", "root", fmt.Sprintf("-p%s", rootPass))
    
    if err != nil {
        return fmt.Errorf("failed to create database: %w", err)
    }
    
    log.Info().Msg("Database created successfully")
    return nil
}

// ListDatabases lists all non-system databases
func ListDatabases() {
    rootPass := viper.GetString("mysql_root_password")
    
    exec := runner.NewExecutor(false)
    output, err := exec.Run("mysql", "-u", "root", fmt.Sprintf("-p%s", rootPass), 
        "-e", "SHOW DATABASES;")
    
    if err != nil {
        log.Error().Err(err).Msg("Failed to list databases")
        return
    }
    
    fmt.Println("Databases:")
    fmt.Println("==========")
    fmt.Println(output)
}

// DumpDatabase exports database to writer
func DumpDatabase(name string, w io.Writer) error {
    rootPass := viper.GetString("mysql_root_password")
    
    exec := runner.NewExecutor(false)
    output, err := exec.Run("mysqldump", "-u", "root", fmt.Sprintf("-p%s", rootPass), name)
    
    if err != nil {
        return fmt.Errorf("failed to dump database: %w", err)
    }
    
    fmt.Fprint(w, output)
    return nil
}

// ImportDatabase imports from reader
func ImportDatabase(name string, r io.Reader) error {
    rootPass := viper.GetString("mysql_root_password")
    
    // Read from stdin
    content, _ := io.ReadAll(r)
    
    exec := runner.NewExecutor(false)
    _, err := exec.RunWithInput(string(content), "mysql", "-u", "root", 
        fmt.Sprintf("-p%s", rootPass), name)
    
    if err != nil {
        return fmt.Errorf("failed to import database: %w", err)
    }
    
    log.Info().Msg("Database imported successfully")
    return nil
}

// DropDatabase drops a database with confirmation
func DropDatabase(name string, dryRun bool) error {
    // Prevent dropping system databases
    systemDbs := []string{"mysql", "information_schema", "performance_schema", "sys"}
    for _, db := range systemDbs {
        if name == db {
            return fmt.Errorf("cannot drop system database: %s", name)
        }
    }
    
    if !utils.Confirm(fmt.Sprintf("Are you sure you want to drop database '%s'? This cannot be undone!", name)) {
        return nil
    }
    
    if dryRun {
        log.Info().Msgf("[DRY-RUN] Would drop database: %s", name)
        return nil
    }
    
    rootPass := viper.GetString("mysql_root_password")
    
    exec := runner.NewExecutor(false)
    sql := fmt.Sprintf("DROP DATABASE IF EXISTS %s;", name)
    _, err := exec.RunWithInput(sql, "mysql", "-u", "root", fmt.Sprintf("-p%s", rootPass))
    
    if err != nil {
        return fmt.Errorf("failed to drop database: %w", err)
    }
    
    log.Info().Msg("Database dropped")
    return nil
}

// SetRootPassword saves MySQL root password to config
func SetRootPassword(password string) error {
    viper.Set("mysql_root_password", password)
    return viper.WriteConfig()
}
```

### 4.3 Config Command Addition (30min)
Add to `internal/commands/`:
```go
var configCmd = &cobra.Command{
    Use:   "config",
    Short: "Manage configuration",
}

var configSetCmd = &cobra.Command{
    Use:   "set <key> <value>",
    Short: "Set config value",
    Args:  cobra.ExactArgs(2),
    Run: func(cmd *cobra.Command, args []string) {
        viper.Set(args[0], args[1])
        viper.WriteConfig()
        fmt.Printf("Set %s = %s\n", args[0], args[1])
    },
}

// Add to init()
rootCmd.AddCommand(configCmd)
configCmd.AddCommand(configSetCmd)
```

## Todo List

- [ ] Create db command structure
- [ ] Implement db create
- [ ] Implement db list
- [ ] Implement db dump
- [ ] Implement db import
- [ ] Implement db drop with confirmation
- [ ] Add config set command
- [ ] Test all operations

## Success Criteria

- [ ] `vps db create myapp_db --user=myuser --password=secret` works
- [ ] `vps db list` shows databases
- [ ] `vps db dump myapp_db > backup.sql` exports correctly
- [ ] `vps db import myapp_db < backup.sql` imports correctly
- [ ] `vps db drop myapp_db` prompts and drops
- [ ] Root password stored in config
- [ ] System databases protected from drop

## Risk Assessment

| Risk | Mitigation |
|------|------------|
| Password in plaintext | Document security implications, suggest restricted file permissions |
| SQL injection via DB name | Validate input, whitelist characters |
| Large dump timeout | Consider streaming approach |

## Next Steps

→ Phase 5: SSL Management
