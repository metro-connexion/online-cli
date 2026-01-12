package cmd

import (
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"
)

var userCmd = &cobra.Command{
	Use:   "user",
	Short: "User account operations",
	Long:  `Manage user account information and SSH keys.`,
}

var userInfoCmd = &cobra.Command{
	Use:   "info",
	Short: "Get current user information",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := getClient()
		if err != nil {
			return err
		}

		user, err := client.GetUser()
		if err != nil {
			return fmt.Errorf("failed to get user info: %w", err)
		}

		return formatter.Print(user)
	},
}

var userSSHCmd = &cobra.Command{
	Use:   "ssh",
	Short: "Manage SSH keys",
	Long:  `Manage SSH public keys for server access.`,
}

var userSSHListCmd = &cobra.Command{
	Use:   "list",
	Short: "List SSH keys",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := getClient()
		if err != nil {
			return err
		}

		keys, err := client.ListSSHKeys()
		if err != nil {
			return fmt.Errorf("failed to list SSH keys: %w", err)
		}

		if len(keys) == 0 {
			formatter.PrintMessage("No SSH keys found")
			return nil
		}

		return formatter.Print(keys)
	},
}

var userSSHAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add an SSH key",
	Long: `Add a new SSH public key.

The key can be provided directly with --key or read from a file with --file.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		description, _ := cmd.Flags().GetString("description")
		keyContent, _ := cmd.Flags().GetString("key")
		keyFile, _ := cmd.Flags().GetString("file")

		if description == "" {
			return fmt.Errorf("--description is required")
		}

		if keyContent == "" && keyFile == "" {
			return fmt.Errorf("either --key or --file is required")
		}

		if keyFile != "" {
			data, err := os.ReadFile(keyFile)
			if err != nil {
				return fmt.Errorf("failed to read key file: %w", err)
			}
			keyContent = string(data)
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		key, err := client.AddSSHKey(description, keyContent)
		if err != nil {
			return fmt.Errorf("failed to add SSH key: %w", err)
		}

		formatter.PrintSuccess("Added SSH key: %s (ID: %d)", description, key.ID)
		return formatter.Print(key)
	},
}

var userSSHDeleteCmd = &cobra.Command{
	Use:   "delete [key-id]",
	Short: "Delete an SSH key",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		keyID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid key ID: %s", args[0])
		}

		if !confirmAction(fmt.Sprintf("Delete SSH key %d?", keyID)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.DeleteSSHKey(keyID); err != nil {
			return fmt.Errorf("failed to delete SSH key: %w", err)
		}

		formatter.PrintSuccess("Deleted SSH key %d", keyID)
		return nil
	},
}

var userWhoamiCmd = &cobra.Command{
	Use:   "whoami",
	Short: "Show current account being used",
	RunE: func(cmd *cobra.Command, args []string) error {
		acc, err := cfg.GetDefaultAccount()
		if accountName != "" {
			acc, err = cfg.GetAccount(accountName)
		}
		if err != nil {
			return err
		}

		client := getClientForAccount(acc)
		user, err := client.GetUser()
		if err != nil {
			return fmt.Errorf("failed to get user info: %w", err)
		}

		fmt.Printf("Account: %s\n", acc.Name)
		fmt.Printf("User: %s %s (%s)\n", user.FirstName, user.LastName, user.Login)
		fmt.Printf("Email: %s\n", user.Email)
		if user.Company != "" {
			fmt.Printf("Company: %s\n", user.Company)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(userCmd)

	// User info
	userCmd.AddCommand(userInfoCmd)
	userCmd.AddCommand(userWhoamiCmd)

	// SSH key commands
	userCmd.AddCommand(userSSHCmd)
	userSSHCmd.AddCommand(userSSHListCmd)
	userSSHCmd.AddCommand(userSSHAddCmd)
	userSSHAddCmd.Flags().String("description", "", "Key description (required)")
	userSSHAddCmd.Flags().String("key", "", "SSH public key content")
	userSSHAddCmd.Flags().String("file", "", "Path to SSH public key file")
	userSSHCmd.AddCommand(userSSHDeleteCmd)
}
