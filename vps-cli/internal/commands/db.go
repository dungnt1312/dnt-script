package commands

import (
	"crypto/rand"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/dungnt/vps-cli/internal/database"
	"github.com/dungnt/vps-cli/internal/utils"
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
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*"
	b := make([]byte, length)
	rand.Read(b)
	for i := range b {
		b[i] = chars[int(b[i])%len(chars)]
	}
	return string(b)
}
