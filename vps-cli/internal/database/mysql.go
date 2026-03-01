package database

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/dungnt/vps-cli/internal/config"
	"github.com/dungnt/vps-cli/internal/utils"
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

type DatabaseInfo struct {
	Name string
	User string
	Size string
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

	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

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
