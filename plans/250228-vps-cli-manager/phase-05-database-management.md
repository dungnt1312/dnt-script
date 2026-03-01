# Phase 5: Database Management

## Overview

**Priority:** P1  
**Status:** Pending  
**Effort:** 12h

MySQL database creation, management, backup, and restore operations.

## Key Insights

- MySQL root access via socket (no password needed when running as root)
- Use mysql_native_password for PHP compatibility
- mysqldump for backups
- Secure credential storage in /etc/vps-cli/

## Requirements

### Functional

```
vps db create <name> --user=<user> --password=<pass>
vps db list
vps db dump <name> > backup.sql
vps db import <name> < backup.sql
vps db drop <name>
vps db user create <user> --password=<pass>
vps db user list
vps db user drop <user>
vps db shell <name>           # Open MySQL shell
```

### Non-Functional

- Secure credential storage
- Backup compression
- Progress indication for large dumps

## Architecture

```
internal/
├── commands/
│   └── db.go                # Database command
├── database/
│   └── mysql.go             # MySQL operations
├── config/
│   └── credentials.go       # Credential storage
```

## Related Code Files

| File | Action | Description |
|------|--------|-------------|
| internal/commands/db.go | Create | Database command |
| internal/database/mysql.go | Create | MySQL operations |
| internal/config/credentials.go | Create | Credential storage |

## Implementation Steps

### 1. Create Credential Storage (1h)

**internal/config/credentials.go:**
```go
package config

import (
    "crypto/aes"
    "crypto/cipher"
    "crypto/rand"
    "encoding/base64"
    "fmt"
    "io"
    "os"
    "path/filepath"
    
    "gopkg.in/yaml.v3"
)

const CredentialsFile = "credentials.yaml"

type DBCredential struct {
    User     string `yaml:"user"`
    Password string `yaml:"password"`
    Database string `yaml:"database,omitempty"`
}

type CredentialsConfig struct {
    Databases map[string]DBCredential `yaml:"databases"`
    key       []byte
}

func LoadCredentials() (*CredentialsConfig, error) {
    path := filepath.Join(ConfigDir, CredentialsFile)
    
    key, err := getOrCreateKey()
    if err != nil {
        return nil, err
    }
    
    data, err := os.ReadFile(path)
    if os.IsNotExist(err) {
        return &CredentialsConfig{
            Databases: make(map[string]DBCredential),
            key:       key,
        }, nil
    }
    if err != nil {
        return nil, err
    }
    
    var cfg CredentialsConfig
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, err
    }
    
    cfg.key = key
    
    // Decrypt passwords
    for name, cred := range cfg.Databases {
        if decrypted, err := decrypt(key, cred.Password); err == nil {
            cred.Password = decrypted
            cfg.Databases[name] = cred
        }
    }
    
    return &cfg, nil
}

func (c *CredentialsConfig) Save() error {
    path := filepath.Join(ConfigDir, CredentialsFile)
    
    // Encrypt passwords before saving
    encrypted := make(map[string]DBCredential)
    for name, cred := range c.Databases {
        encPass, err := encrypt(c.key, cred.Password)
        if err != nil {
            return err
        }
        encrypted[name] = DBCredential{
            User:     cred.User,
            Password: encPass,
            Database: cred.Database,
        }
    }
    
    tmp := CredentialsConfig{Databases: encrypted}
    data, err := yaml.Marshal(tmp)
    if err != nil {
        return err
    }
    
    return os.WriteFile(path, data, 0600)
}

func (c *CredentialsConfig) AddCredential(dbName, user, password string) {
    c.Databases[dbName] = DBCredential{
        User:     user,
        Password: password,
        Database: dbName,
    }
}

func (c *CredentialsConfig) GetCredential(dbName string) (DBCredential, bool) {
    cred, ok := c.Databases[dbName]
    return cred, ok
}

func (c *CredentialsConfig) RemoveCredential(dbName string) {
    delete(c.Databases, dbName)
}

func getOrCreateKey() ([]byte, error) {
    keyPath := filepath.Join(ConfigDir, ".key")
    
    if data, err := os.ReadFile(keyPath); err == nil {
        return base64.StdEncoding.DecodeString(string(data))
    }
    
    key := make([]byte, 32)
    if _, err := rand.Read(key); err != nil {
        return nil, err
    }
    
    encoded := base64.StdEncoding.EncodeToString(key)
    if err := os.WriteFile(keyPath, []byte(encoded), 0600); err != nil {
        return nil, err
    }
    
    return key, nil
}

func encrypt(key []byte, plaintext string) (string, error) {
    block, err := aes.NewCipher(key)
    if err != nil {
        return "", err
    }
    
    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }
    
    nonce := make([]byte, gcm.NonceSize())
    if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
        return "", err
    }
    
    ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
    return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func decrypt(key []byte, ciphertext string) (string, error) {
    block, err := aes.NewCipher(key)
    if err != nil {
        return "", err
    }
    
    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }
    
    data, err := base64.StdEncoding.DecodeString(ciphertext)
    if err != nil {
        return "", err
    }
    
    nonceSize := gcm.NonceSize()
    if len(data) < nonceSize {
        return "", fmt.Errorf("ciphertext too short")
    }
    
    nonce, cipherData := data[:nonceSize], data[nonceSize:]
    plaintext, err := gcm.Open(nil, nonce, cipherData, nil)
    if err != nil {
        return "", err
    }
    
    return string(plaintext), nil
}
```

### 2. Implement MySQL Manager (4h)

**internal/database/mysql.go:**
```go
package database

import (
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "time"
    
    "github.com/yourusername/vps-cli/internal/config"
    "github.com/yourusername/vps-cli/internal/utils"
)

type MySQLManager struct {
    creds *config.CredentialsConfig
}

func NewMySQLManager() (*MySQLManager, error) {
    creds, err := config.LoadCredentials()
    if err != nil {
        return nil, err
    }
    
    return &MySQLManager{creds: creds}, nil
}

func (m *MySQLManager) CreateDatabase(name, user, password string) error {
    utils.Logger.Info().Str("database", name).Msg("Creating database")
    
    // Validate inputs
    if strings.ContainsAny(name, "`'\";") {
        return fmt.Errorf("invalid database name")
    }
    if strings.ContainsAny(user, `'\";`) {
        return fmt.Errorf("invalid username")
    }
    
    queries := []string{
        fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", name),
        fmt.Sprintf("CREATE USER IF NOT EXISTS '%s'@'localhost' IDENTIFIED BY '%s'", user, escapePassword(password)),
        fmt.Sprintf("GRANT ALL PRIVILEGES ON `%s`.* TO '%s'@'localhost'", name, user),
        "FLUSH PRIVILEGES",
    }
    
    for _, q := range queries {
        if _, err := utils.Run("mysql", "-e", q); err != nil {
            return fmt.Errorf("failed: %w", err)
        }
    }
    
    // Store credentials
    m.creds.AddCredential(name, user, password)
    if err := m.creds.Save(); err != nil {
        utils.Logger.Warn().Err(err).Msg("Failed to save credentials")
    }
    
    utils.Logger.Info().Str("database", name).Msg("Database created successfully")
    return nil
}

func (m *MySQLManager) DropDatabase(name string) error {
    utils.Logger.Info().Str("database", name).Msg("Dropping database")
    
    queries := []string{
        fmt.Sprintf("DROP DATABASE IF EXISTS `%s`", name),
        "FLUSH PRIVILEGES",
    }
    
    for _, q := range queries {
        if _, err := utils.Run("mysql", "-e", q); err != nil {
            return err
        }
    }
    
    m.creds.RemoveCredential(name)
    m.creds.Save()
    
    return nil
}

func (m *MySQLManager) ListDatabases() ([]DatabaseInfo, error) {
    result, err := utils.Run("mysql", "-N", "-e", 
        "SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME NOT IN ('information_schema', 'mysql', 'performance_schema', 'sys')")
    if err != nil {
        return nil, err
    }
    
    var dbs []DatabaseInfo
    for _, name := range strings.Split(result.Stdout, "\n") {
        name = strings.TrimSpace(name)
        if name == "" {
            continue
        }
        
        size, _ := m.getDatabaseSize(name)
        
        info := DatabaseInfo{
            Name: name,
            Size: size,
        }
        
        if cred, ok := m.creds.GetCredential(name); ok {
            info.User = cred.User
        }
        
        dbs = append(dbs, info)
    }
    
    return dbs, nil
}

type DatabaseInfo struct {
    Name string
    User string
    Size string
}

func (m *MySQLManager) getDatabaseSize(name string) (string, error) {
    query := fmt.Sprintf(
        "SELECT ROUND(SUM(data_length + index_length) / 1024 / 1024, 2) FROM information_schema.tables WHERE table_schema = '%s'",
        name,
    )
    result, err := utils.Run("mysql", "-N", "-e", query)
    if err != nil {
        return "0", err
    }
    return strings.TrimSpace(result.Stdout) + " MB", nil
}

func (m *MySQLManager) DumpDatabase(name, outputPath string) error {
    utils.Logger.Info().Str("database", name).Msg("Dumping database")
    
    if outputPath == "" {
        outputPath = fmt.Sprintf("/var/backups/vps-cli/%s_%s.sql.gz",
            name, time.Now().Format("20060102_150405"))
    }
    
    // Ensure backup directory exists
    dir := filepath.Dir(outputPath)
    if err := os.MkdirAll(dir, 0755); err != nil {
        return err
    }
    
    // Get credentials
    var dumpCmd *exec.Cmd
    if cred, ok := m.creds.GetCredential(name); ok {
        dumpCmd = exec.Command("bash", "-c",
            fmt.Sprintf("mysqldump -u %s -p'%s' %s | gzip > %s",
                cred.User, cred.Password, name, outputPath))
    } else {
        dumpCmd = exec.Command("bash", "-c",
            fmt.Sprintf("mysqldump %s | gzip > %s", name, outputPath))
    }
    
    output, err := dumpCmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("mysqldump failed: %w\n%s", err, output)
    }
    
    utils.Logger.Info().Str("path", outputPath).Msg("Database dumped successfully")
    return nil
}

func (m *MySQLManager) ImportDatabase(name, inputPath string) error {
    utils.Logger.Info().Str("database", name).Str("file", inputPath).Msg("Importing database")
    
    if _, err := os.Stat(inputPath); os.IsNotExist(err) {
        return fmt.Errorf("file not found: %s", inputPath)
    }
    
    var importCmd *exec.Cmd
    if cred, ok := m.creds.GetCredential(name); ok {
        importCmd = exec.Command("bash", "-c",
            fmt.Sprintf("gunzip -c %s | mysql -u %s -p'%s' %s",
                inputPath, cred.User, cred.Password, name))
    } else {
        importCmd = exec.Command("bash", "-c",
            fmt.Sprintf("gunzip -c %s | mysql %s", inputPath, name))
    }
    
    output, err := importCmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("import failed: %w\n%s", err, output)
    }
    
    utils.Logger.Info().Str("database", name).Msg("Database imported successfully")
    return nil
}

func (m *MySQLManager) CreateUser(user, password string) error {
    utils.Logger.Info().Str("user", user).Msg("Creating user")
    
    queries := []string{
        fmt.Sprintf("CREATE USER IF NOT EXISTS '%s'@'localhost' IDENTIFIED BY '%s'", user, escapePassword(password)),
        "FLUSH PRIVILEGES",
    }
    
    for _, q := range queries {
        if _, err := utils.Run("mysql", "-e", q); err != nil {
            return err
        }
    }
    
    return nil
}

func (m *MySQLManager) DropUser(user string) error {
    queries := []string{
        fmt.Sprintf("DROP USER IF EXISTS '%s'@'localhost'", user),
        "FLUSH PRIVILEGES",
    }
    
    for _, q := range queries {
        if _, err := utils.Run("mysql", "-e", q); err != nil {
            return err
        }
    }
    
    return nil
}

func (m *MySQLManager) ListUsers() ([]string, error) {
    result, err := utils.Run("mysql", "-N", "-e",
        "SELECT User FROM mysql.user WHERE Host = 'localhost' AND User NOT IN ('root', 'mysql.session', 'mysql.sys', 'debian-sys-maint')")
    if err != nil {
        return nil, err
    }
    
    var users []string
    for _, u := range strings.Split(result.Stdout, "\n") {
        if u = strings.TrimSpace(u); u != "" {
            users = append(users, u)
        }
    }
    
    return users, nil
}

func (m *MySQLManager) OpenShell(database string) error {
    cmd := exec.Command("mysql", database)
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    return cmd.Run()
}

func (m *MySQLManager) GetCredential(dbName string) (string, string, bool) {
    cred, ok := m.creds.GetCredential(dbName)
    if !ok {
        return "", "", false
    }
    return cred.User, cred.Password, true
}

func escapePassword(p string) string {
    return strings.ReplaceAll(p, "'", "\\'")
}
```

### 3. Create Database Command (3h)

**internal/commands/db.go:**
```go
package commands

import (
    "fmt"
    "os"
    "text/tabwriter"
    
    "github.com/spf13/cobra"
    
    "github.com/yourusername/vps-cli/internal/database"
    "github.com/yourusername/vps-cli/internal/utils"
)

var (
    dbUser     string
    dbPassword string
    dbOutput   string
    dbInput    string
)

var dbCmd = &cobra.Command{
    Use:   "db",
    Short: "Manage MySQL databases",
}

var dbCreateCmd = &cobra.Command{
    Use:   "create <name>",
    Short: "Create database",
    Args:  cobra.ExactArgs(1),
    Run:   runDBCreate,
}

var dbListCmd = &cobra.Command{
    Use:   "list",
    Short: "List databases",
    Run:   runDBList,
}

var dbDropCmd = &cobra.Command{
    Use:   "drop <name>",
    Short: "Drop database",
    Args:  cobra.ExactArgs(1),
    Run:   runDBDrop,
}

var dbDumpCmd = &cobra.Command{
    Use:   "dump <name>",
    Short: "Dump database to file",
    Args:  cobra.ExactArgs(1),
    Run:   runDBDump,
}

var dbImportCmd = &cobra.Command{
    Use:   "import <name>",
    Short: "Import database from file",
    Args:  cobra.ExactArgs(1),
    Run:   runDBImport,
}

var dbShellCmd = &cobra.Command{
    Use:   "shell [database]",
    Short: "Open MySQL shell",
    Args:  cobra.MaximumNArgs(1),
    Run:   runDBShell,
}

var dbUserCmd = &cobra.Command{
    Use:   "user",
    Short: "Manage database users",
}

var dbUserCreateCmd = &cobra.Command{
    Use:   "create <name>",
    Short: "Create database user",
    Args:  cobra.ExactArgs(1),
    Run:   runDBUserCreate,
}

var dbUserListCmd = &cobra.Command{
    Use:   "list",
    Short: "List database users",
    Run:   runDBUserList,
}

var dbUserDropCmd = &cobra.Command{
    Use:   "drop <name>",
    Short: "Drop database user",
    Args:  cobra.ExactArgs(1),
    Run:   runDBUserDrop,
}

func init() {
    rootCmd.AddCommand(dbCmd)
    dbCmd.AddCommand(dbCreateCmd, dbListCmd, dbDropCmd, dbDumpCmd, dbImportCmd, dbShellCmd, dbUserCmd)
    
    dbUserCmd.AddCommand(dbUserCreateCmd, dbUserListCmd, dbUserDropCmd)
    
    dbCreateCmd.Flags().StringVar(&dbUser, "user", "", "Database user (default: same as database name)")
    dbCreateCmd.Flags().StringVar(&dbPassword, "password", "", "Database password (auto-generated if not specified)")
    
    dbDumpCmd.Flags().StringVar(&dbOutput, "output", "", "Output file path")
    dbImportCmd.Flags().StringVar(&dbInput, "input", "", "Input file path")
    
    dbUserCreateCmd.Flags().StringVar(&dbPassword, "password", "", "User password")
}

func runDBCreate(cmd *cobra.Command, args []string) {
    name := args[0]
    
    if dbUser == "" {
        dbUser = name
    }
    if dbPassword == "" {
        dbPassword = generatePassword(24)
    }
    
    mgr, err := database.NewMySQLManager()
    if err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to connect to MySQL")
    }
    
    if err := mgr.CreateDatabase(name, dbUser, dbPassword); err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to create database")
    }
    
    fmt.Printf("Database: %s\nUser: %s\nPassword: %s\n", name, dbUser, dbPassword)
}

func runDBList(cmd *cobra.Command, args []string) {
    mgr, err := database.NewMySQLManager()
    if err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to connect to MySQL")
    }
    
    dbs, err := mgr.ListDatabases()
    if err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to list databases")
    }
    
    if len(dbs) == 0 {
        fmt.Println("No databases found")
        return
    }
    
    w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
    fmt.Fprintln(w, "NAME\tUSER\tSIZE")
    
    for _, db := range dbs {
        fmt.Fprintf(w, "%s\t%s\t%s\n", db.Name, db.User, db.Size)
    }
    
    w.Flush()
}

func runDBDrop(cmd *cobra.Command, args []string) {
    name := args[0]
    
    mgr, err := database.NewMySQLManager()
    if err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to connect to MySQL")
    }
    
    if err := mgr.DropDatabase(name); err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to drop database")
    }
    
    utils.Logger.Info().Str("database", name).Msg("Database dropped")
}

func runDBDump(cmd *cobra.Command, args []string) {
    name := args[0]
    
    mgr, err := database.NewMySQLManager()
    if err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to connect to MySQL")
    }
    
    if err := mgr.DumpDatabase(name, dbOutput); err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to dump database")
    }
}

func runDBImport(cmd *cobra.Command, args []string) {
    name := args[0]
    
    if dbInput == "" {
        utils.Logger.Fatal().Msg("Input file required: --input <file>")
    }
    
    mgr, err := database.NewMySQLManager()
    if err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to connect to MySQL")
    }
    
    if err := mgr.ImportDatabase(name, dbInput); err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to import database")
    }
}

func runDBShell(cmd *cobra.Command, args []string) {
    db := ""
    if len(args) > 0 {
        db = args[0]
    }
    
    mgr, err := database.NewMySQLManager()
    if err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to connect to MySQL")
    }
    
    if err := mgr.OpenShell(db); err != nil {
        utils.Logger.Fatal().Err(err).Msg("Shell exited with error")
    }
}

func runDBUserCreate(cmd *cobra.Command, args []string) {
    user := args[0]
    
    if dbPassword == "" {
        dbPassword = generatePassword(24)
    }
    
    mgr, err := database.NewMySQLManager()
    if err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to connect to MySQL")
    }
    
    if err := mgr.CreateUser(user, dbPassword); err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to create user")
    }
    
    fmt.Printf("User: %s\nPassword: %s\n", user, dbPassword)
}

func runDBUserList(cmd *cobra.Command, args []string) {
    mgr, err := database.NewMySQLManager()
    if err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to connect to MySQL")
    }
    
    users, err := mgr.ListUsers()
    if err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to list users")
    }
    
    for _, u := range users {
        fmt.Println(u)
    }
}

func runDBUserDrop(cmd *cobra.Command, args []string) {
    user := args[0]
    
    mgr, err := database.NewMySQLManager()
    if err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to connect to MySQL")
    }
    
    if err := mgr.DropUser(user); err != nil {
        utils.Logger.Fatal().Err(err).Msg("Failed to drop user")
    }
    
    utils.Logger.Info().Str("user", user).Msg("User dropped")
}

func generatePassword(length int) string {
    // Use crypto/rand for secure generation
    const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*"
    b := make([]byte, length)
    rand.Read(b)
    for i := range b {
        b[i] = chars[int(b[i])%len(chars)]
    }
    return string(b)
}
```

## Todo List

- [ ] Implement credential storage with encryption
- [ ] Implement MySQL manager
- [ ] Create database commands
- [ ] Add auto-generated passwords
- [ ] Test database creation
- [ ] Test dump/import
- [ ] Test user management

## Success Criteria

- [ ] `vps db create myapp --user=myuser --password=mypass` creates database
- [ ] `vps db list` shows all databases with sizes
- [ ] `vps db dump myapp --output=backup.sql.gz` creates compressed backup
- [ ] `vps db import myapp --input=backup.sql.gz` restores database
- [ ] `vps db drop myapp` removes database
- [ ] `vps db shell myapp` opens MySQL shell
- [ ] `vps db user create myuser --password=pass` creates user
- [ ] Credentials stored encrypted
- [ ] Passwords auto-generated if not specified

## Risk Assessment

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| SQL injection | Low | High | Input validation, prepared statements |
| Credential leak | Medium | High | Encryption, file permissions |
| Large dump timeout | Medium | Medium | Compression, streaming |

## Next Steps

- Phase 6: Status & Health
