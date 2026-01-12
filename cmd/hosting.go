package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

var hostingCmd = &cobra.Command{
	Use:   "hosting",
	Short: "Manage web hosting services",
	Long:  `Manage web hosting services including FTP, databases, email, and domains.`,
}

// Hosting commands
var hostingListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all hostings",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := getClient()
		if err != nil {
			return err
		}

		hostings, err := client.ListHostings()
		if err != nil {
			return fmt.Errorf("failed to list hostings: %w", err)
		}

		if len(hostings) == 0 {
			formatter.PrintMessage("No hostings found")
			return nil
		}

		return formatter.Print(hostings)
	},
}

var hostingGetCmd = &cobra.Command{
	Use:   "get [hosting-id]",
	Short: "Get hosting details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		hostingID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid hosting ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		hosting, err := client.GetHosting(hostingID)
		if err != nil {
			return fmt.Errorf("failed to get hosting: %w", err)
		}

		return formatter.Print(hosting)
	},
}

// FTP commands
var hostingFTPCmd = &cobra.Command{
	Use:   "ftp",
	Short: "Manage FTP accounts",
}

var hostingFTPListCmd = &cobra.Command{
	Use:   "list [hosting-id]",
	Short: "List FTP accounts",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		hostingID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid hosting ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		accounts, err := client.ListHostingFTP(hostingID)
		if err != nil {
			return fmt.Errorf("failed to list FTP accounts: %w", err)
		}

		if len(accounts) == 0 {
			formatter.PrintMessage("No FTP accounts found")
			return nil
		}

		return formatter.Print(accounts)
	},
}

var hostingFTPCreateCmd = &cobra.Command{
	Use:   "create [hosting-id]",
	Short: "Create an FTP account",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		hostingID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid hosting ID: %s", args[0])
		}

		login, _ := cmd.Flags().GetString("login")
		password, _ := cmd.Flags().GetString("password")
		path, _ := cmd.Flags().GetString("path")

		if login == "" || password == "" {
			return fmt.Errorf("--login and --password are required")
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		account, err := client.CreateHostingFTP(hostingID, login, password, path)
		if err != nil {
			return fmt.Errorf("failed to create FTP account: %w", err)
		}

		formatter.PrintSuccess("Created FTP account: %s", account.Login)
		return formatter.Print(account)
	},
}

var hostingFTPDeleteCmd = &cobra.Command{
	Use:   "delete [hosting-id] [ftp-id]",
	Short: "Delete an FTP account",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		hostingID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid hosting ID: %s", args[0])
		}
		ftpID, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid FTP ID: %s", args[1])
		}

		if !confirmAction(fmt.Sprintf("Delete FTP account %d?", ftpID)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.DeleteHostingFTP(hostingID, ftpID); err != nil {
			return fmt.Errorf("failed to delete FTP account: %w", err)
		}

		formatter.PrintSuccess("Deleted FTP account %d", ftpID)
		return nil
	},
}

// Database commands
var hostingDBCmd = &cobra.Command{
	Use:   "database",
	Short: "Manage databases",
}

var hostingDBListCmd = &cobra.Command{
	Use:   "list [hosting-id]",
	Short: "List databases",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		hostingID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid hosting ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		databases, err := client.ListHostingDatabases(hostingID)
		if err != nil {
			return fmt.Errorf("failed to list databases: %w", err)
		}

		if len(databases) == 0 {
			formatter.PrintMessage("No databases found")
			return nil
		}

		return formatter.Print(databases)
	},
}

var hostingDBCreateCmd = &cobra.Command{
	Use:   "create [hosting-id]",
	Short: "Create a database",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		hostingID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid hosting ID: %s", args[0])
		}

		name, _ := cmd.Flags().GetString("name")
		dbType, _ := cmd.Flags().GetString("type")
		password, _ := cmd.Flags().GetString("password")

		if name == "" || dbType == "" || password == "" {
			return fmt.Errorf("--name, --type, and --password are required")
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		db, err := client.CreateHostingDatabase(hostingID, name, dbType, password)
		if err != nil {
			return fmt.Errorf("failed to create database: %w", err)
		}

		formatter.PrintSuccess("Created database: %s", db.Name)
		return formatter.Print(db)
	},
}

var hostingDBDeleteCmd = &cobra.Command{
	Use:   "delete [hosting-id] [database-id]",
	Short: "Delete a database",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		hostingID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid hosting ID: %s", args[0])
		}
		dbID, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid database ID: %s", args[1])
		}

		if !confirmAction(fmt.Sprintf("Delete database %d? This action is IRREVERSIBLE!", dbID)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.DeleteHostingDatabase(hostingID, dbID); err != nil {
			return fmt.Errorf("failed to delete database: %w", err)
		}

		formatter.PrintSuccess("Deleted database %d", dbID)
		return nil
	},
}

// Email commands
var hostingEmailCmd = &cobra.Command{
	Use:   "email",
	Short: "Manage email accounts",
}

var hostingEmailListCmd = &cobra.Command{
	Use:   "list [hosting-id]",
	Short: "List email accounts",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		hostingID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid hosting ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		emails, err := client.ListHostingEmails(hostingID)
		if err != nil {
			return fmt.Errorf("failed to list email accounts: %w", err)
		}

		if len(emails) == 0 {
			formatter.PrintMessage("No email accounts found")
			return nil
		}

		return formatter.Print(emails)
	},
}

var hostingEmailCreateCmd = &cobra.Command{
	Use:   "create [hosting-id]",
	Short: "Create an email account",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		hostingID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid hosting ID: %s", args[0])
		}

		address, _ := cmd.Flags().GetString("address")
		password, _ := cmd.Flags().GetString("password")
		quota, _ := cmd.Flags().GetInt64("quota")

		if address == "" || password == "" {
			return fmt.Errorf("--address and --password are required")
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		email, err := client.CreateHostingEmail(hostingID, address, password, quota)
		if err != nil {
			return fmt.Errorf("failed to create email account: %w", err)
		}

		formatter.PrintSuccess("Created email account: %s", email.Address)
		return formatter.Print(email)
	},
}

var hostingEmailDeleteCmd = &cobra.Command{
	Use:   "delete [hosting-id] [email-id]",
	Short: "Delete an email account",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		hostingID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid hosting ID: %s", args[0])
		}
		emailID, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid email ID: %s", args[1])
		}

		if !confirmAction(fmt.Sprintf("Delete email account %d?", emailID)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.DeleteHostingEmail(hostingID, emailID); err != nil {
			return fmt.Errorf("failed to delete email account: %w", err)
		}

		formatter.PrintSuccess("Deleted email account %d", emailID)
		return nil
	},
}

// Task (cron) commands
var hostingTaskCmd = &cobra.Command{
	Use:   "task",
	Short: "Manage scheduled tasks (cron jobs)",
}

var hostingTaskListCmd = &cobra.Command{
	Use:   "list [hosting-id]",
	Short: "List scheduled tasks",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		hostingID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid hosting ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		tasks, err := client.ListHostingTasks(hostingID)
		if err != nil {
			return fmt.Errorf("failed to list tasks: %w", err)
		}

		if len(tasks) == 0 {
			formatter.PrintMessage("No scheduled tasks found")
			return nil
		}

		return formatter.Print(tasks)
	},
}

var hostingTaskCreateCmd = &cobra.Command{
	Use:   "create [hosting-id]",
	Short: "Create a scheduled task",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		hostingID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid hosting ID: %s", args[0])
		}

		command, _ := cmd.Flags().GetString("command")
		schedule, _ := cmd.Flags().GetString("schedule")

		if command == "" || schedule == "" {
			return fmt.Errorf("--command and --schedule are required")
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		task, err := client.CreateHostingTask(hostingID, command, schedule)
		if err != nil {
			return fmt.Errorf("failed to create task: %w", err)
		}

		formatter.PrintSuccess("Created scheduled task (ID: %d)", task.ID)
		return formatter.Print(task)
	},
}

var hostingTaskDeleteCmd = &cobra.Command{
	Use:   "delete [hosting-id] [task-id]",
	Short: "Delete a scheduled task",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		hostingID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid hosting ID: %s", args[0])
		}
		taskID, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid task ID: %s", args[1])
		}

		if !confirmAction(fmt.Sprintf("Delete scheduled task %d?", taskID)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.DeleteHostingTask(hostingID, taskID); err != nil {
			return fmt.Errorf("failed to delete task: %w", err)
		}

		formatter.PrintSuccess("Deleted scheduled task %d", taskID)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(hostingCmd)

	// Hosting commands
	hostingCmd.AddCommand(hostingListCmd)
	hostingCmd.AddCommand(hostingGetCmd)

	// FTP commands
	hostingCmd.AddCommand(hostingFTPCmd)
	hostingFTPCmd.AddCommand(hostingFTPListCmd)
	hostingFTPCmd.AddCommand(hostingFTPCreateCmd)
	hostingFTPCreateCmd.Flags().String("login", "", "FTP login (required)")
	hostingFTPCreateCmd.Flags().String("password", "", "FTP password (required)")
	hostingFTPCreateCmd.Flags().String("path", "/", "FTP home path")
	hostingFTPCmd.AddCommand(hostingFTPDeleteCmd)

	// Database commands
	hostingCmd.AddCommand(hostingDBCmd)
	hostingDBCmd.AddCommand(hostingDBListCmd)
	hostingDBCmd.AddCommand(hostingDBCreateCmd)
	hostingDBCreateCmd.Flags().String("name", "", "Database name (required)")
	hostingDBCreateCmd.Flags().String("type", "mysql", "Database type (mysql/postgresql)")
	hostingDBCreateCmd.Flags().String("password", "", "Database password (required)")
	hostingDBCmd.AddCommand(hostingDBDeleteCmd)

	// Email commands
	hostingCmd.AddCommand(hostingEmailCmd)
	hostingEmailCmd.AddCommand(hostingEmailListCmd)
	hostingEmailCmd.AddCommand(hostingEmailCreateCmd)
	hostingEmailCreateCmd.Flags().String("address", "", "Email address (required)")
	hostingEmailCreateCmd.Flags().String("password", "", "Email password (required)")
	hostingEmailCreateCmd.Flags().Int64("quota", 0, "Mailbox quota in bytes")
	hostingEmailCmd.AddCommand(hostingEmailDeleteCmd)

	// Task commands
	hostingCmd.AddCommand(hostingTaskCmd)
	hostingTaskCmd.AddCommand(hostingTaskListCmd)
	hostingTaskCmd.AddCommand(hostingTaskCreateCmd)
	hostingTaskCreateCmd.Flags().String("command", "", "Command to execute (required)")
	hostingTaskCreateCmd.Flags().String("schedule", "", "Cron schedule (required)")
	hostingTaskCmd.AddCommand(hostingTaskDeleteCmd)
}
