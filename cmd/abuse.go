package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

var abuseCmd = &cobra.Command{
	Use:   "abuse",
	Short: "Manage abuse reports",
	Long:  `View and respond to abuse reports for your services.`,
}

var abuseListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all abuse reports",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := getClient()
		if err != nil {
			return err
		}

		reports, err := client.ListAbuseReports()
		if err != nil {
			return fmt.Errorf("failed to list abuse reports: %w", err)
		}

		if len(reports) == 0 {
			formatter.PrintMessage("No abuse reports found")
			return nil
		}

		return formatter.Print(reports)
	},
}

var abuseGetCmd = &cobra.Command{
	Use:   "get [alert-id]",
	Short: "Get abuse report details",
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

		report, err := client.GetAbuseReport(alertID)
		if err != nil {
			return fmt.Errorf("failed to get abuse report: %w", err)
		}

		return formatter.Print(report)
	},
}

var abuseReplyCmd = &cobra.Command{
	Use:   "reply [alert-id] [message]",
	Short: "Reply to an abuse report",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		alertID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid alert ID: %s", args[0])
		}
		message := args[1]

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.ReplyToAbuse(alertID, message); err != nil {
			return fmt.Errorf("failed to reply to abuse report: %w", err)
		}

		formatter.PrintSuccess("Reply sent to abuse report %d", alertID)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(abuseCmd)
	abuseCmd.AddCommand(abuseListCmd)
	abuseCmd.AddCommand(abuseGetCmd)
	abuseCmd.AddCommand(abuseReplyCmd)
}
