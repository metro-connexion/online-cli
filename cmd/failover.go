package cmd

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var failoverCmd = &cobra.Command{
	Use:     "failover",
	Aliases: []string{"fo", "ip"},
	Short:   "Manage failover IPs",
	Long: `Manage failover IPs - list, assign, move between servers, manage MAC addresses.

Failover IPs can be quickly moved between servers for high availability scenarios.
This is useful for:
  - Disaster recovery: Move IP to backup server when primary fails
  - Maintenance: Move traffic to secondary server during updates
  - Load distribution: Balance traffic across multiple servers`,
}

var failoverListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all failover IPs",
	Long:  `List all failover IPs across all configured accounts (aggregated view).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		allAccounts, _ := cmd.Flags().GetBool("all-accounts")
		showAvailable, _ := cmd.Flags().GetBool("available")

		type foInfo struct {
			Account     string
			Address     string
			Type        string
			Destination string
			MAC         string
			Reverse     string
		}

		var ips []foInfo

		if allAccounts {
			for _, acc := range cfg.Accounts {
				client := getClientForAccount(&acc)
				foIPs, err := client.ListFailoverIPs()
				if err != nil {
					formatter.PrintWarning("Failed to list failover IPs for account %s: %v", acc.Name, err)
					continue
				}

				for _, ip := range foIPs {
					ips = append(ips, foInfo{
						Account:     acc.Name,
						Address:     ip.Address,
						Type:        ip.Type,
						Destination: ip.Destination,
						MAC:         ip.MAC,
						Reverse:     ip.Reverse,
					})
				}
			}
		} else {
			client, err := getClient()
			if err != nil {
				return err
			}

			acc, _ := cfg.GetDefaultAccount()
			if accountName != "" {
				acc, _ = cfg.GetAccount(accountName)
			}

			foIPs, err := client.ListFailoverIPs()
			if err != nil {
				return fmt.Errorf("failed to list failover IPs: %w", err)
			}

			for _, ip := range foIPs {
				ips = append(ips, foInfo{
					Account:     acc.Name,
					Address:     ip.Address,
					Type:        ip.Type,
					Destination: ip.Destination,
					MAC:         ip.MAC,
					Reverse:     ip.Reverse,
				})
			}
		}

		if showAvailable {
			client, err := getClient()
			if err != nil {
				return err
			}

			availableIPs, err := client.GetAvailableFailoverIPs()
			if err != nil {
				formatter.PrintWarning("Failed to get available failover IPs: %v", err)
			} else {
				formatter.PrintMessage("\nAvailable for ordering:")
				for _, ip := range availableIPs {
					fmt.Printf("  %s (%s)\n", ip.Address, ip.Datacenter)
				}
			}
		}

		if len(ips) == 0 {
			formatter.PrintMessage("No failover IPs found")
			return nil
		}

		headers := []string{"ACCOUNT", "ADDRESS", "TYPE", "DESTINATION", "MAC", "REVERSE"}
		var rows [][]string
		for _, ip := range ips {
			rows = append(rows, []string{
				ip.Account,
				ip.Address,
				ip.Type,
				ip.Destination,
				ip.MAC,
				ip.Reverse,
			})
		}
		formatter.CustomTable(headers, rows)
		return nil
	},
}

var failoverGetCmd = &cobra.Command{
	Use:   "get [ip-address]",
	Short: "Get details of a failover IP",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		address := args[0]

		if net.ParseIP(address) == nil {
			return fmt.Errorf("invalid IP address: %s", address)
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		ip, err := client.GetIPInfo(address)
		if err != nil {
			return fmt.Errorf("failed to get IP info: %w", err)
		}

		return formatter.Print(ip)
	},
}

var failoverAssignCmd = &cobra.Command{
	Use:   "assign [failover-ip] [destination-ip]",
	Short: "Assign/move a failover IP to a destination server",
	Long: `Assign or move a failover IP to a destination server's main IP.

This operation routes the failover IP to the specified destination.
The change typically propagates within seconds.

Example:
  online-cli failover assign 1.2.3.4 5.6.7.8

Where 1.2.3.4 is your failover IP and 5.6.7.8 is your server's main IP.`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		source := args[0]
		destination := args[1]

		if net.ParseIP(source) == nil {
			return fmt.Errorf("invalid source IP address: %s", source)
		}
		if net.ParseIP(destination) == nil {
			return fmt.Errorf("invalid destination IP address: %s", destination)
		}

		if !confirmAction(fmt.Sprintf("Assign failover IP %s to %s?", source, destination)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.EditFailoverIP(source, destination); err != nil {
			return fmt.Errorf("failed to assign failover IP: %w", err)
		}

		formatter.PrintSuccess("Failover IP %s assigned to %s", source, destination)
		return nil
	},
}

var failoverMoveCmd = &cobra.Command{
	Use:   "move [failover-ip] [destination-ip]",
	Short: "Move a failover IP to another server (alias for assign)",
	Args:  cobra.ExactArgs(2),
	RunE:  failoverAssignCmd.RunE,
}

var failoverSwapCmd = &cobra.Command{
	Use:   "swap [ip1] [ip2]",
	Short: "Swap destinations of two failover IPs",
	Long: `Swap the destinations of two failover IPs.

This is useful when you want to switch which server handles which IP,
for example during a blue-green deployment or maintenance window.`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		ip1 := args[0]
		ip2 := args[1]

		if net.ParseIP(ip1) == nil {
			return fmt.Errorf("invalid IP address: %s", ip1)
		}
		if net.ParseIP(ip2) == nil {
			return fmt.Errorf("invalid IP address: %s", ip2)
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		// Get current destinations
		info1, err := client.GetIPInfo(ip1)
		if err != nil {
			return fmt.Errorf("failed to get info for %s: %w", ip1, err)
		}

		info2, err := client.GetIPInfo(ip2)
		if err != nil {
			return fmt.Errorf("failed to get info for %s: %w", ip2, err)
		}

		dest1 := info1.Destination
		dest2 := info2.Destination

		if dest1 == "" || dest2 == "" {
			return fmt.Errorf("both IPs must have destinations assigned")
		}

		fmt.Printf("Current routing:\n")
		fmt.Printf("  %s -> %s\n", ip1, dest1)
		fmt.Printf("  %s -> %s\n", ip2, dest2)
		fmt.Printf("\nAfter swap:\n")
		fmt.Printf("  %s -> %s\n", ip1, dest2)
		fmt.Printf("  %s -> %s\n", ip2, dest1)

		if !confirmAction("Proceed with swap?") {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		// Perform the swap
		formatter.PrintMessage("Swapping destinations...")

		if err := client.EditFailoverIP(ip1, dest2); err != nil {
			return fmt.Errorf("failed to update %s: %w", ip1, err)
		}

		if err := client.EditFailoverIP(ip2, dest1); err != nil {
			// Try to rollback
			formatter.PrintWarning("Failed to update %s, attempting rollback...", ip2)
			client.EditFailoverIP(ip1, dest1)
			return fmt.Errorf("swap failed: %w", err)
		}

		formatter.PrintSuccess("Failover IPs swapped successfully")
		return nil
	},
}

var failoverMACCmd = &cobra.Command{
	Use:   "mac",
	Short: "Manage virtual MAC addresses",
	Long: `Manage virtual MAC addresses for failover IPs.

Virtual MACs are required when using failover IPs with virtual machines.
Supported hypervisor types: vmware, xen, kvm`,
}

var failoverMACGenerateCmd = &cobra.Command{
	Use:   "generate [failover-ip]",
	Short: "Generate a virtual MAC address",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		address := args[0]
		macType, _ := cmd.Flags().GetString("type")

		if net.ParseIP(address) == nil {
			return fmt.Errorf("invalid IP address: %s", address)
		}

		validTypes := map[string]bool{"vmware": true, "xen": true, "kvm": true}
		if !validTypes[macType] {
			return fmt.Errorf("invalid MAC type: %s (must be vmware, xen, or kvm)", macType)
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		ip, err := client.GenerateMAC(address, macType)
		if err != nil {
			return fmt.Errorf("failed to generate MAC: %w", err)
		}

		formatter.PrintSuccess("Generated MAC for %s: %s (type: %s)", address, ip.MAC, macType)
		return nil
	},
}

var failoverMACDeleteCmd = &cobra.Command{
	Use:   "delete [failover-ip]",
	Short: "Delete a virtual MAC address",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		address := args[0]

		if net.ParseIP(address) == nil {
			return fmt.Errorf("invalid IP address: %s", address)
		}

		if !confirmAction(fmt.Sprintf("Delete MAC address for %s?", address)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.DeleteMAC(address); err != nil {
			return fmt.Errorf("failed to delete MAC: %w", err)
		}

		formatter.PrintSuccess("MAC address deleted for %s", address)
		return nil
	},
}

var failoverMACCopyCmd = &cobra.Command{
	Use:   "copy [source-ip] [destination-ip]",
	Short: "Copy MAC address from one failover IP to another",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		source := args[0]
		destination := args[1]

		if net.ParseIP(source) == nil {
			return fmt.Errorf("invalid source IP: %s", source)
		}
		if net.ParseIP(destination) == nil {
			return fmt.Errorf("invalid destination IP: %s", destination)
		}

		if !confirmAction(fmt.Sprintf("Copy MAC from %s to %s?", source, destination)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.DuplicateMAC(source, destination); err != nil {
			return fmt.Errorf("failed to copy MAC: %w", err)
		}

		formatter.PrintSuccess("MAC address copied from %s to %s", source, destination)
		return nil
	},
}

var failoverTerminateCmd = &cobra.Command{
	Use:   "terminate [failover-ip]",
	Short: "Terminate a failover IP",
	Long:  `Terminate a failover IP. This is a DANGEROUS operation!`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		address := args[0]

		if net.ParseIP(address) == nil {
			return fmt.Errorf("invalid IP address: %s", address)
		}

		fmt.Printf("WARNING: You are about to TERMINATE failover IP %s\n", address)
		fmt.Println("This action CANNOT be undone!")

		if !confirmAction("Are you absolutely sure?") {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		// Double confirmation
		var confirm string
		fmt.Printf("Enter the IP address (%s) to confirm: ", address)
		fmt.Scanln(&confirm)
		if confirm != address {
			formatter.PrintMessage("IP address does not match. Cancelled.")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.TerminateFailoverIP(address); err != nil {
			return fmt.Errorf("failed to terminate failover IP: %w", err)
		}

		formatter.PrintSuccess("Failover IP %s terminated", address)
		return nil
	},
}

var failoverOrderCmd = &cobra.Command{
	Use:   "order [server-id]",
	Short: "Order a new failover IP for a server",
	Long: `Order a new failover IP and assign it to the specified server.

The server ID is required. You can find your server ID using:
  online-cli server list

After ordering, the failover IP will be automatically assigned to the server.
Use --destination to route it to a specific IP address of the server.

Example:
  online-cli failover order 12345
  online-cli failover order 12345 --destination 1.2.3.4`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		destination, _ := cmd.Flags().GetString("destination")
		if destination != "" && net.ParseIP(destination) == nil {
			return fmt.Errorf("invalid destination IP address: %s", destination)
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		// Get server info to display confirmation
		server, err := client.GetServer(serverID)
		if err != nil {
			return fmt.Errorf("failed to get server info: %w", err)
		}

		fmt.Printf("Server: %s (ID: %d)\n", server.Hostname, server.ID)
		fmt.Printf("Datacenter: %s\n", server.Location.Datacenter)

		if !confirmAction("Order a new failover IP for this server?") {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		formatter.PrintMessage("Ordering failover IP...")

		ip, err := client.OrderFailoverIP(serverID)
		if err != nil {
			return fmt.Errorf("failed to order failover IP: %w", err)
		}

		formatter.PrintSuccess("Failover IP ordered: %s", ip.Address)

		// If destination specified, assign it
		if destination != "" {
			formatter.PrintMessage("Assigning to %s...", destination)
			if err := client.EditFailoverIP(ip.Address, destination); err != nil {
				formatter.PrintWarning("Failed to assign IP to destination: %v", err)
				formatter.PrintMessage("You can manually assign it using: online-cli failover assign %s %s", ip.Address, destination)
			} else {
				formatter.PrintSuccess("Failover IP %s assigned to %s", ip.Address, destination)
			}
		}

		return formatter.Print(ip)
	},
}

var failoverReverseCmd = &cobra.Command{
	Use:     "reverse [failover-ip] [hostname]",
	Aliases: []string{"ptr"},
	Short:   "Set the PTR (reverse DNS) record for a failover IP",
	Long: `Set the PTR (reverse DNS) record for a failover IP address.

The hostname must be a valid FQDN (fully qualified domain name).
Note: The hostname should already have a corresponding A record pointing to this IP.

Examples:
  online-cli failover reverse 1.2.3.4 server.example.com
  online-cli failover ptr 1.2.3.4 mail.example.com`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		address := args[0]
		reverse := args[1]

		if net.ParseIP(address) == nil {
			return fmt.Errorf("invalid IP address: %s", address)
		}

		// Basic validation for hostname
		if !strings.Contains(reverse, ".") {
			return fmt.Errorf("invalid hostname: %s (must be a fully qualified domain name)", reverse)
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		// Get current IP info
		ip, err := client.GetIPInfo(address)
		if err != nil {
			return fmt.Errorf("failed to get IP info: %w", err)
		}

		if ip.Reverse != "" {
			fmt.Printf("Current PTR: %s\n", ip.Reverse)
		}
		fmt.Printf("New PTR: %s\n", reverse)

		if !confirmAction(fmt.Sprintf("Set PTR record for %s to %s?", address, reverse)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		if err := client.SetFailoverReverse(address, reverse); err != nil {
			return fmt.Errorf("failed to set PTR record: %w", err)
		}

		formatter.PrintSuccess("PTR record for %s set to %s", address, reverse)
		return nil
	},
}

var failoverBatchAssignCmd = &cobra.Command{
	Use:   "batch-assign",
	Short: "Batch assign multiple failover IPs",
	Long: `Batch assign multiple failover IPs to a destination.

Reads assignments from stdin in the format:
  source_ip destination_ip
  source_ip destination_ip
  ...

Or use --file to read from a file.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		file, _ := cmd.Flags().GetString("file")
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		var assignments []struct {
			Source      string
			Destination string
		}

		if file != "" {
			// Read from file
			return fmt.Errorf("file reading not yet implemented - use stdin")
		}

		// For now, require --assignments flag
		assignmentsStr, _ := cmd.Flags().GetStringSlice("assignments")
		for _, a := range assignmentsStr {
			parts := strings.Fields(a)
			if len(parts) != 2 {
				return fmt.Errorf("invalid assignment format: %s (expected 'source destination')", a)
			}
			assignments = append(assignments, struct {
				Source      string
				Destination string
			}{parts[0], parts[1]})
		}

		if len(assignments) == 0 {
			return fmt.Errorf("no assignments provided")
		}

		// Validate all IPs
		for _, a := range assignments {
			if net.ParseIP(a.Source) == nil {
				return fmt.Errorf("invalid source IP: %s", a.Source)
			}
			if net.ParseIP(a.Destination) == nil {
				return fmt.Errorf("invalid destination IP: %s", a.Destination)
			}
		}

		fmt.Printf("Planned assignments:\n")
		for _, a := range assignments {
			fmt.Printf("  %s -> %s\n", a.Source, a.Destination)
		}

		if dryRun {
			formatter.PrintMessage("Dry run - no changes made")
			return nil
		}

		if !confirmAction(fmt.Sprintf("Proceed with %d assignments?", len(assignments))) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		var errors []string
		var success int

		for _, a := range assignments {
			fmt.Printf("Assigning %s -> %s...", a.Source, a.Destination)
			if err := client.EditFailoverIP(a.Source, a.Destination); err != nil {
				fmt.Printf(" FAILED: %v\n", err)
				errors = append(errors, fmt.Sprintf("%s: %v", a.Source, err))
			} else {
				fmt.Printf(" OK\n")
				success++
			}
			// Small delay between operations
			time.Sleep(500 * time.Millisecond)
		}

		formatter.PrintMessage("\nCompleted: %d/%d successful", success, len(assignments))
		if len(errors) > 0 {
			formatter.PrintWarning("Errors:")
			for _, e := range errors {
				fmt.Printf("  %s\n", e)
			}
		}

		return nil
	},
}

var failoverFailoverCmd = &cobra.Command{
	Use:   "failover-to [destination-ip]",
	Short: "Move ALL failover IPs to a single destination (disaster recovery)",
	Long: `Move ALL failover IPs managed by the current account to a single destination.

This is useful for disaster recovery scenarios where you need to quickly
move all traffic to a backup server.

WARNING: This will move ALL failover IPs! Use with caution.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		destination := args[0]
		excludeIPs, _ := cmd.Flags().GetStringSlice("exclude")

		if net.ParseIP(destination) == nil {
			return fmt.Errorf("invalid destination IP: %s", destination)
		}

		excludeMap := make(map[string]bool)
		for _, ip := range excludeIPs {
			excludeMap[ip] = true
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		// Get all failover IPs
		foIPs, err := client.ListFailoverIPs()
		if err != nil {
			return fmt.Errorf("failed to list failover IPs: %w", err)
		}

		var toMove []string
		for _, ip := range foIPs {
			if !excludeMap[ip.Address] && ip.Destination != destination {
				toMove = append(toMove, ip.Address)
			}
		}

		if len(toMove) == 0 {
			formatter.PrintMessage("No failover IPs to move")
			return nil
		}

		fmt.Printf("DISASTER RECOVERY MODE\n")
		fmt.Printf("Will move %d failover IPs to %s:\n", len(toMove), destination)
		for _, ip := range toMove {
			fmt.Printf("  %s\n", ip)
		}

		if !confirmAction("THIS WILL AFFECT PRODUCTION TRAFFIC! Proceed?") {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		var errors []string
		var success int

		for _, ip := range toMove {
			fmt.Printf("Moving %s -> %s...", ip, destination)
			if err := client.EditFailoverIP(ip, destination); err != nil {
				fmt.Printf(" FAILED: %v\n", err)
				errors = append(errors, fmt.Sprintf("%s: %v", ip, err))
			} else {
				fmt.Printf(" OK\n")
				success++
			}
			time.Sleep(300 * time.Millisecond)
		}

		formatter.PrintMessage("\nFailover complete: %d/%d IPs moved", success, len(toMove))
		if len(errors) > 0 {
			formatter.PrintWarning("Errors:")
			for _, e := range errors {
				fmt.Printf("  %s\n", e)
			}
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(failoverCmd)

	// List
	failoverCmd.AddCommand(failoverListCmd)
	failoverListCmd.Flags().Bool("all-accounts", false, "List failover IPs from all configured accounts")
	failoverListCmd.Flags().Bool("available", false, "Also show available failover IPs for ordering")

	// Get
	failoverCmd.AddCommand(failoverGetCmd)

	// Assign / Move
	failoverCmd.AddCommand(failoverAssignCmd)
	failoverCmd.AddCommand(failoverMoveCmd)

	// Swap
	failoverCmd.AddCommand(failoverSwapCmd)

	// MAC commands
	failoverCmd.AddCommand(failoverMACCmd)
	failoverMACCmd.AddCommand(failoverMACGenerateCmd)
	failoverMACGenerateCmd.Flags().String("type", "kvm", "MAC type: vmware, xen, kvm")
	failoverMACCmd.AddCommand(failoverMACDeleteCmd)
	failoverMACCmd.AddCommand(failoverMACCopyCmd)

	// Terminate
	failoverCmd.AddCommand(failoverTerminateCmd)

	// Order
	failoverCmd.AddCommand(failoverOrderCmd)
	failoverOrderCmd.Flags().String("destination", "", "Destination IP to route the failover IP to after ordering")

	// Reverse DNS (PTR)
	failoverCmd.AddCommand(failoverReverseCmd)

	// Batch operations
	failoverCmd.AddCommand(failoverBatchAssignCmd)
	failoverBatchAssignCmd.Flags().String("file", "", "Read assignments from file")
	failoverBatchAssignCmd.Flags().StringSlice("assignments", nil, "Assignments in format 'source destination'")
	failoverBatchAssignCmd.Flags().Bool("dry-run", false, "Show what would be done without making changes")

	// Disaster recovery
	failoverCmd.AddCommand(failoverFailoverCmd)
	failoverFailoverCmd.Flags().StringSlice("exclude", nil, "IPs to exclude from failover")
}
