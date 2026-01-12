package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

var networkCmd = &cobra.Command{
	Use:   "network",
	Short: "Network management",
	Long:  `Manage network-related settings including DDoS alerts.`,
}

var ddosCmd = &cobra.Command{
	Use:   "ddos",
	Short: "Manage DDoS alerts",
}

var ddosListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all DDoS alerts",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := getClient()
		if err != nil {
			return err
		}

		alerts, err := client.ListDDoSAlerts()
		if err != nil {
			return fmt.Errorf("failed to list DDoS alerts: %w", err)
		}

		if len(alerts) == 0 {
			formatter.PrintMessage("No DDoS alerts found")
			return nil
		}

		return formatter.Print(alerts)
	},
}

var ddosGetCmd = &cobra.Command{
	Use:   "get [alert-id]",
	Short: "Get DDoS alert details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		alertID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid alert ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		alert, err := client.GetDDoSAlert(alertID)
		if err != nil {
			return fmt.Errorf("failed to get DDoS alert: %w", err)
		}

		return formatter.Print(alert)
	},
}

func init() {
	rootCmd.AddCommand(networkCmd)

	// DDoS commands
	networkCmd.AddCommand(ddosCmd)
	ddosCmd.AddCommand(ddosListCmd)
	ddosCmd.AddCommand(ddosGetCmd)
}
