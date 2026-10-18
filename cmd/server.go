package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/yan/online-cli/pkg/api"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Manage servers",
	Long:  `Manage your Dedibox servers - list, view details, reboot, boot modes, and more.`,
}

var serverListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all servers",
	Long:  `List all servers across all configured accounts (aggregated view).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		allAccounts, _ := cmd.Flags().GetBool("all-accounts")

		type serverInfo struct {
			Account    string
			ID         int64
			Hostname   string
			Offer      string
			Power      string
			BootMode   string
			Datacenter string
		}

		var servers []serverInfo

		if allAccounts {
			// Aggregate from all accounts
			for _, acc := range cfg.Accounts {
				client := getClientForAccount(&acc)
				links, err := client.ListServers()
				if err != nil {
					formatter.PrintWarning("Failed to list servers for account %s: %v", acc.Name, err)
					continue
				}

				for _, link := range links {
					srv, err := client.GetServer(link.ID)
					if err != nil {
						formatter.PrintWarning("Failed to get server %d: %v", link.ID, err)
						continue
					}
					servers = append(servers, serverInfo{
						Account:    acc.Name,
						ID:         srv.ID,
						Hostname:   srv.Hostname,
						Offer:      srv.Offer,
						Power:      srv.Power,
						BootMode:   srv.BootMode,
						Datacenter: srv.Location.Datacenter,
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

			links, err := client.ListServers()
			if err != nil {
				return fmt.Errorf("failed to list servers: %w", err)
			}

			for _, link := range links {
				srv, err := client.GetServer(link.ID)
				if err != nil {
					formatter.PrintWarning("Failed to get server %d: %v", link.ID, err)
					continue
				}
				servers = append(servers, serverInfo{
					Account:    acc.Name,
					ID:         srv.ID,
					Hostname:   srv.Hostname,
					Offer:      srv.Offer,
					Power:      srv.Power,
					BootMode:   srv.BootMode,
					Datacenter: srv.Location.Datacenter,
				})
			}
		}

		if len(servers) == 0 {
			formatter.PrintMessage("No servers found")
			return nil
		}

		headers := []string{"ACCOUNT", "ID", "HOSTNAME", "OFFER", "POWER", "BOOT", "DATACENTER"}
		var rows [][]string
		for _, s := range servers {
			rows = append(rows, []string{
				s.Account,
				fmt.Sprintf("%d", s.ID),
				s.Hostname,
				s.Offer,
				s.Power,
				s.BootMode,
				s.Datacenter,
			})
		}
		formatter.CustomTable(headers, rows)
		return nil
	},
}

var serverGetCmd = &cobra.Command{
	Use:   "get [server-id]",
	Short: "Get server details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		server, err := client.GetServer(serverID)
		if err != nil {
			return fmt.Errorf("failed to get server: %w", err)
		}

		return formatter.Print(server)
	},
}

var serverRebootCmd = &cobra.Command{
	Use:   "reboot [server-id]",
	Short: "Reboot a server",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		reason, _ := cmd.Flags().GetString("reason")
		email, _ := cmd.Flags().GetString("email")

		if !confirmAction(fmt.Sprintf("Are you sure you want to reboot server %d?", serverID)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.RebootServer(serverID, reason, email); err != nil {
			return fmt.Errorf("failed to reboot server: %w", err)
		}

		formatter.PrintSuccess("Server %d reboot initiated", serverID)
		return nil
	},
}

var serverShutdownCmd = &cobra.Command{
	Use:   "shutdown [server-id]",
	Short: "Gracefully shutdown a server",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		reason, _ := cmd.Flags().GetString("reason")
		email, _ := cmd.Flags().GetString("email")

		if !confirmAction(fmt.Sprintf("Are you sure you want to shutdown server %d?", serverID)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.ShutdownServer(serverID, reason, email); err != nil {
			return fmt.Errorf("failed to shutdown server: %w", err)
		}

		formatter.PrintSuccess("Server %d shutdown initiated", serverID)
		return nil
	},
}

var serverBootCmd = &cobra.Command{
	Use:   "boot",
	Short: "Boot server commands",
	Long:  `Commands for booting servers in different modes.`,
}

var serverBootNormalCmd = &cobra.Command{
	Use:   "normal [server-id]",
	Short: "Boot server in normal mode",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.BootNormal(serverID); err != nil {
			return fmt.Errorf("failed to boot server: %w", err)
		}

		formatter.PrintSuccess("Server %d boot to normal mode initiated", serverID)
		return nil
	},
}

var serverBootRescueCmd = &cobra.Command{
	Use:   "rescue [server-id]",
	Short: "Boot server in rescue mode",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		image, _ := cmd.Flags().GetString("image")
		staffAccess, _ := cmd.Flags().GetBool("staff-access")

		client, err := getClient()
		if err != nil {
			return err
		}

		// If no image specified, list available images
		if image == "" {
			images, err := client.GetRescueImages(serverID)
			if err != nil {
				return fmt.Errorf("failed to get rescue images: %w", err)
			}

			if len(images) == 0 {
				return fmt.Errorf("no rescue images available for this server")
			}

			formatter.PrintMessage("Available rescue images:")
			for _, img := range images {
				fmt.Printf("  %s: %s\n", img.ID, img.Name)
			}
			return fmt.Errorf("please specify an image with --image")
		}

		if err := client.BootRescue(serverID, image, staffAccess); err != nil {
			return fmt.Errorf("failed to boot server in rescue mode: %w", err)
		}

		formatter.PrintSuccess("Server %d boot to rescue mode initiated (image: %s)", serverID, image)
		return nil
	},
}

var serverRescueImagesCmd = &cobra.Command{
	Use:   "rescue-images [server-id]",
	Short: "List available rescue images",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		images, err := client.GetRescueImages(serverID)
		if err != nil {
			return fmt.Errorf("failed to get rescue images: %w", err)
		}

		return formatter.Print(images)
	},
}

var serverHostnameCmd = &cobra.Command{
	Use:   "set-hostname [server-id] [hostname]",
	Short: "Set server hostname",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}
		hostname := args[1]

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.UpdateServerHostname(serverID, hostname); err != nil {
			return fmt.Errorf("failed to update hostname: %w", err)
		}

		formatter.PrintSuccess("Server %d hostname updated to %s", serverID, hostname)
		return nil
	},
}

var serverBackupCmd = &cobra.Command{
	Use:   "backup [server-id]",
	Short: "Get FTP backup information",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		backup, err := client.GetBackupInfo(serverID)
		if err != nil {
			return fmt.Errorf("failed to get backup info: %w", err)
		}

		return formatter.Print(backup)
	},
}

var serverBMCCmd = &cobra.Command{
	Use:   "bmc",
	Short: "BMC/IPMI session management",
	Long:  `Manage BMC/IPMI sessions for out-of-band server management.`,
}

var serverBMCGetCmd = &cobra.Command{
	Use:   "get [server-id]",
	Short: "Get current BMC session",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		session, err := client.GetBMCSession(serverID)
		if err != nil {
			return fmt.Errorf("failed to get BMC session: %w", err)
		}

		return formatter.Print(session)
	},
}

var serverBMCCreateCmd = &cobra.Command{
	Use:   "create [server-id]",
	Short: "Create a new BMC session",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		ip, _ := cmd.Flags().GetString("ip")
		if ip == "" {
			return fmt.Errorf("--ip flag is required")
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		session, err := client.CreateBMCSession(serverID, ip)
		if err != nil {
			return fmt.Errorf("failed to create BMC session: %w", err)
		}

		return formatter.Print(session)
	},
}

var serverBMCCloseCmd = &cobra.Command{
	Use:   "close [server-id]",
	Short: "Close BMC session",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.CloseBMCSession(serverID); err != nil {
			return fmt.Errorf("failed to close BMC session: %w", err)
		}

		formatter.PrintSuccess("BMC session closed for server %d", serverID)
		return nil
	},
}

var serverOSCmd = &cobra.Command{
	Use:   "os [server-id]",
	Short: "List available operating systems",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		oses, err := client.GetOperatingSystems(serverID)
		if err != nil {
			return fmt.Errorf("failed to get operating systems: %w", err)
		}

		return formatter.Print(oses)
	},
}

var serverInstallCmd = &cobra.Command{
	Use:   "install [server-id]",
	Short: "Install an operating system",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		osID, _ := cmd.Flags().GetInt64("os-id")
		hostname, _ := cmd.Flags().GetString("hostname")
		sshKeyID, _ := cmd.Flags().GetInt64("ssh-key-id")

		if osID == 0 {
			return fmt.Errorf("--os-id is required")
		}
		if hostname == "" {
			return fmt.Errorf("--hostname is required")
		}

		if !confirmAction(fmt.Sprintf("Are you sure you want to reinstall server %d? This will DESTROY ALL DATA!", serverID)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		install := api.Installation{
			OSID:     osID,
			Hostname: hostname,
			SSHKeyID: sshKeyID,
		}

		if err := client.InstallServer(serverID, install); err != nil {
			return fmt.Errorf("failed to start installation: %w", err)
		}

		formatter.PrintSuccess("Installation started for server %d", serverID)
		return nil
	},
}

var serverTerminateCmd = &cobra.Command{
	Use:   "terminate [server-id]",
	Short: "Terminate a server",
	Long:  `Terminate a server. This is a DANGEROUS operation and cannot be undone!`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		keepOptions, _ := cmd.Flags().GetBool("keep-options")

		// Extra confirmation for dangerous operation
		fmt.Printf("WARNING: You are about to TERMINATE server %d.\n", serverID)
		fmt.Println("This action CANNOT be undone!")
		if !confirmAction("Type 'yes' to confirm termination") {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		// Double confirmation
		var confirm string
		fmt.Printf("Enter the server ID (%d) to confirm: ", serverID)
		fmt.Scanln(&confirm)
		if confirm != args[0] {
			formatter.PrintMessage("Server ID does not match. Cancelled.")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.TerminateServer(serverID, keepOptions); err != nil {
			return fmt.Errorf("failed to terminate server: %w", err)
		}

		formatter.PrintSuccess("Server %d termination initiated", serverID)
		return nil
	},
}

var serverIPsCmd = &cobra.Command{
	Use:   "ips [server-id]",
	Short: "List IPs associated with a server",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		server, err := client.GetServer(serverID)
		if err != nil {
			return fmt.Errorf("failed to get server: %w", err)
		}

		if len(server.IP) == 0 {
			formatter.PrintMessage("No IPs found for server %d", serverID)
			return nil
		}

		headers := []string{"ADDRESS", "TYPE", "REVERSE", "MAC"}
		var rows [][]string
		for _, ip := range server.IP {
			rows = append(rows, []string{
				ip.Address,
				ip.Type,
				ip.Reverse,
				ip.MAC,
			})
		}

		formatter.CustomTable(headers, rows)
		return nil
	},
}

var serverEnableIPv6Cmd = &cobra.Command{
	Use:   "enable-ipv6 [server-id]",
	Short: "Enable IPv6 on a server",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.EnableIPv6(serverID); err != nil {
			return fmt.Errorf("failed to enable IPv6: %w", err)
		}

		formatter.PrintSuccess("IPv6 enabled for server %d", serverID)
		return nil
	},
}

var serverHardwareWatchCmd = &cobra.Command{
	Use:   "hardware-watch",
	Short: "Manage HardwareWatch monitoring",
}

var serverHardwareWatchEnableCmd = &cobra.Command{
	Use:   "enable [server-id]",
	Short: "Enable HardwareWatch monitoring",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.EnableHardwareWatch(serverID); err != nil {
			return fmt.Errorf("failed to enable HardwareWatch: %w", err)
		}

		formatter.PrintSuccess("HardwareWatch enabled for server %d", serverID)
		return nil
	},
}

var serverHardwareWatchDisableCmd = &cobra.Command{
	Use:   "disable [server-id]",
	Short: "Disable HardwareWatch monitoring",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.DisableHardwareWatch(serverID); err != nil {
			return fmt.Errorf("failed to disable HardwareWatch: %w", err)
		}

		formatter.PrintSuccess("HardwareWatch disabled for server %d", serverID)
		return nil
	},
}

var serverProductCmd = &cobra.Command{
	Use:   "product [server-id]",
	Short: "Get server product information",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		serverID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		product, err := client.GetServerProduct(serverID)
		if err != nil {
			return fmt.Errorf("failed to get product info: %w", err)
		}

		return formatter.Print(product)
	},
}

var serverDiskCmd = &cobra.Command{
	Use:   "disk [disk-id]",
	Short: "Get detailed disk information",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		diskID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid disk ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		disk, err := client.GetDiskInfo(diskID)
		if err != nil {
			return fmt.Errorf("failed to get disk info: %w", err)
		}

		return formatter.Print(disk)
	},
}

var serverRAIDCmd = &cobra.Command{
	Use:   "raid [controller-id]",
	Short: "Get RAID controller information",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		controllerID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid controller ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		controller, err := client.GetRAIDController(controllerID)
		if err != nil {
			return fmt.Errorf("failed to get RAID controller info: %w", err)
		}

		return formatter.Print(controller)
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)

	// Server list
	serverCmd.AddCommand(serverListCmd)
	serverListCmd.Flags().Bool("all-accounts", false, "List servers from all configured accounts")

	// Server get
	serverCmd.AddCommand(serverGetCmd)

	// Server reboot
	serverCmd.AddCommand(serverRebootCmd)
	serverRebootCmd.Flags().String("reason", "", "Reason for reboot")
	serverRebootCmd.Flags().String("email", "", "E-mail address to notify")

	// Server shutdown
	serverCmd.AddCommand(serverShutdownCmd)
	serverShutdownCmd.Flags().String("reason", "", "Reason for shutdown")
	serverShutdownCmd.Flags().String("email", "", "E-mail address to notify")

	// Server boot commands
	serverCmd.AddCommand(serverBootCmd)
	serverBootCmd.AddCommand(serverBootNormalCmd)
	serverBootCmd.AddCommand(serverBootRescueCmd)
	serverBootRescueCmd.Flags().String("image", "", "Rescue image to use")
	serverBootRescueCmd.Flags().Bool("staff-access", false, "Allow Scaleway staff to connect while in rescue")

	// Server rescue images
	serverCmd.AddCommand(serverRescueImagesCmd)

	// Server hostname
	serverCmd.AddCommand(serverHostnameCmd)

	// Server backup
	serverCmd.AddCommand(serverBackupCmd)

	// Server BMC
	serverCmd.AddCommand(serverBMCCmd)
	serverBMCCmd.AddCommand(serverBMCGetCmd)
	serverBMCCmd.AddCommand(serverBMCCreateCmd)
	serverBMCCreateCmd.Flags().String("ip", "", "Your IP address for BMC access (required)")
	serverBMCCmd.AddCommand(serverBMCCloseCmd)

	// Server OS
	serverCmd.AddCommand(serverOSCmd)

	// Server install
	serverCmd.AddCommand(serverInstallCmd)
	serverInstallCmd.Flags().Int64("os-id", 0, "Operating system ID (required)")
	serverInstallCmd.Flags().String("hostname", "", "Hostname for the server (required)")
	serverInstallCmd.Flags().Int64("ssh-key-id", 0, "SSH key ID for authentication")

	// Server terminate
	serverCmd.AddCommand(serverTerminateCmd)
	serverTerminateCmd.Flags().Bool("keep-options", false, "Keep additional options (IPs, etc.)")

	// Server IPs
	serverCmd.AddCommand(serverIPsCmd)

	// Server IPv6
	serverCmd.AddCommand(serverEnableIPv6Cmd)

	// Server HardwareWatch
	serverCmd.AddCommand(serverHardwareWatchCmd)
	serverHardwareWatchCmd.AddCommand(serverHardwareWatchEnableCmd)
	serverHardwareWatchCmd.AddCommand(serverHardwareWatchDisableCmd)

	// Server product
	serverCmd.AddCommand(serverProductCmd)

	// Server disk info
	serverCmd.AddCommand(serverDiskCmd)

	// Server RAID controller
	serverCmd.AddCommand(serverRAIDCmd)
}

// Helper to get primary IP from server
func getServerPrimaryIP(server *api.Server) string {
	for _, ip := range server.IP {
		if ip.Type == "public" {
			return ip.Address
		}
	}
	if len(server.IP) > 0 {
		return server.IP[0].Address
	}
	return ""
}

// Format server IPs for display
func formatServerIPs(ips []api.IP) string {
	var addrs []string
	for _, ip := range ips {
		addrs = append(addrs, ip.Address)
	}
	return strings.Join(addrs, ", ")
}
