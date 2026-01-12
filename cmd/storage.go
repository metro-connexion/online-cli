package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

var storageCmd = &cobra.Command{
	Use:   "storage",
	Short: "Manage storage services",
	Long:  `Manage RPN rsync backups and SAN storage.`,
}

// RPN Rsync commands
var rsyncCmd = &cobra.Command{
	Use:   "rsync",
	Short: "Manage RPN rsync backups",
}

var rsyncListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all RPN rsync backups",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := getClient()
		if err != nil {
			return err
		}

		storage, err := client.ListStorageRsync()
		if err != nil {
			return fmt.Errorf("failed to list rsync backups: %w", err)
		}

		if len(storage) == 0 {
			formatter.PrintMessage("No RPN rsync backups found")
			return nil
		}

		return formatter.Print(storage)
	},
}

var rsyncEditCmd = &cobra.Command{
	Use:   "edit [storage-id] [name]",
	Short: "Edit RPN rsync backup properties",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		storageID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid storage ID: %s", args[0])
		}
		name := args[1]

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.EditStorageRsync(storageID, name); err != nil {
			return fmt.Errorf("failed to edit rsync backup: %w", err)
		}

		formatter.PrintSuccess("Updated rsync backup %d", storageID)
		return nil
	},
}

// RPN SAN commands
var sanCmd = &cobra.Command{
	Use:   "san",
	Short: "Manage RPN SAN storage",
}

var sanListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all RPN SAN storage",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := getClient()
		if err != nil {
			return err
		}

		storage, err := client.ListStorageSAN()
		if err != nil {
			return fmt.Errorf("failed to list SAN storage: %w", err)
		}

		if len(storage) == 0 {
			formatter.PrintMessage("No RPN SAN storage found")
			return nil
		}

		return formatter.Print(storage)
	},
}

var sanAddServerCmd = &cobra.Command{
	Use:   "add-server [san-id] [server-id]",
	Short: "Allow a server to access RPN SAN",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		sanID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid SAN ID: %s", args[0])
		}
		serverID, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[1])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.AddServerToSAN(sanID, serverID); err != nil {
			return fmt.Errorf("failed to add server to SAN: %w", err)
		}

		formatter.PrintSuccess("Added server %d to SAN %d", serverID, sanID)
		return nil
	},
}

var sanRemoveServerCmd = &cobra.Command{
	Use:   "remove-server [san-id] [server-id]",
	Short: "Revoke a server's access to RPN SAN",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		sanID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid SAN ID: %s", args[0])
		}
		serverID, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[1])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.RemoveServerFromSAN(sanID, serverID); err != nil {
			return fmt.Errorf("failed to remove server from SAN: %w", err)
		}

		formatter.PrintSuccess("Removed server %d from SAN %d", serverID, sanID)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(storageCmd)

	// Rsync commands
	storageCmd.AddCommand(rsyncCmd)
	rsyncCmd.AddCommand(rsyncListCmd)
	rsyncCmd.AddCommand(rsyncEditCmd)

	// SAN commands
	storageCmd.AddCommand(sanCmd)
	sanCmd.AddCommand(sanListCmd)
	sanCmd.AddCommand(sanAddServerCmd)
	sanCmd.AddCommand(sanRemoveServerCmd)
}
