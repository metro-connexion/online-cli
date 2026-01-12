package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/yan/online-cli/pkg/api"
)

var dediboxCmd = &cobra.Command{
	Use:   "dedibox",
	Short: "Order and manage Dedibox servers",
	Long:  `Order new Dedibox dedicated servers and check order status.`,
}

var dediboxPlansCmd = &cobra.Command{
	Use:   "plans",
	Short: "List available server plans",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := getClient()
		if err != nil {
			return err
		}

		plans, err := client.ListDediboxPlans()
		if err != nil {
			return fmt.Errorf("failed to list plans: %w", err)
		}

		if len(plans) == 0 {
			formatter.PrintMessage("No plans available")
			return nil
		}

		return formatter.Print(plans)
	},
}

var dediboxAvailabilityCmd = &cobra.Command{
	Use:   "availability [plan-id]",
	Short: "Check datacenter availability for a plan",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		planID := args[0]

		client, err := getClient()
		if err != nil {
			return err
		}

		availability, err := client.GetDediboxAvailability(planID)
		if err != nil {
			return fmt.Errorf("failed to get availability: %w", err)
		}

		if len(availability) == 0 {
			formatter.PrintMessage("No availability information")
			return nil
		}

		headers := []string{"DATACENTER", "AVAILABLE"}
		var rows [][]string
		for _, a := range availability {
			rows = append(rows, []string{
				a.Datacenter,
				fmt.Sprintf("%d", a.Available),
			})
		}
		formatter.CustomTable(headers, rows)
		return nil
	},
}

var dediboxOptionsCmd = &cobra.Command{
	Use:   "options [plan-id]",
	Short: "List available options for a plan",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		planID := args[0]

		client, err := getClient()
		if err != nil {
			return err
		}

		options, err := client.GetDediboxOptions(planID)
		if err != nil {
			return fmt.Errorf("failed to get options: %w", err)
		}

		if len(options) == 0 {
			formatter.PrintMessage("No options available")
			return nil
		}

		return formatter.Print(options)
	},
}

var dediboxOrderCmd = &cobra.Command{
	Use:   "order [plan-id] [datacenter]",
	Short: "Order a new Dedibox server",
	Long: `Order a new dedicated server.

Example:
  online-cli dedibox order START2-S-SSD DC2 --hostname myserver`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		planID := args[0]
		datacenter := args[1]

		hostname, _ := cmd.Flags().GetString("hostname")
		sshKeyID, _ := cmd.Flags().GetInt64("ssh-key-id")

		// Confirmation
		fmt.Printf("You are about to order:\n")
		fmt.Printf("  Plan: %s\n", planID)
		fmt.Printf("  Datacenter: %s\n", datacenter)
		if hostname != "" {
			fmt.Printf("  Hostname: %s\n", hostname)
		}
		fmt.Println("\nThis will create a billing commitment!")

		if !confirmAction("Proceed with order?") {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		order := api.DediboxOrder{
			PlanID:     planID,
			Datacenter: datacenter,
			Hostname:   hostname,
			SSHKeyID:   sshKeyID,
		}

		status, err := client.OrderDedibox(order)
		if err != nil {
			return fmt.Errorf("failed to place order: %w", err)
		}

		formatter.PrintSuccess("Order placed successfully!")
		return formatter.Print(status)
	},
}

var dediboxStatusCmd = &cobra.Command{
	Use:   "status [order-id]",
	Short: "Check order status",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		orderID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid order ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		status, err := client.GetDediboxOrderStatus(orderID)
		if err != nil {
			return fmt.Errorf("failed to get order status: %w", err)
		}

		return formatter.Print(status)
	},
}

func init() {
	rootCmd.AddCommand(dediboxCmd)

	dediboxCmd.AddCommand(dediboxPlansCmd)
	dediboxCmd.AddCommand(dediboxAvailabilityCmd)
	dediboxCmd.AddCommand(dediboxOptionsCmd)

	dediboxCmd.AddCommand(dediboxOrderCmd)
	dediboxOrderCmd.Flags().String("hostname", "", "Hostname for the server")
	dediboxOrderCmd.Flags().Int64("ssh-key-id", 0, "SSH key ID for authentication")

	dediboxCmd.AddCommand(dediboxStatusCmd)
}
