package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var rpnCmd = &cobra.Command{
	Use:   "rpn",
	Short: "Manage RPN (Real Private Network)",
	Long:  `Manage RPN v1 and v2 groups for private networking between servers.`,
}

// RPN v1 commands
var rpnV1Cmd = &cobra.Command{
	Use:   "v1",
	Short: "Manage RPN v1 groups",
}

var rpnV1ListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all RPN v1 groups",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := getClient()
		if err != nil {
			return err
		}

		groups, err := client.ListRPNGroups()
		if err != nil {
			return fmt.Errorf("failed to list RPN groups: %w", err)
		}

		if len(groups) == 0 {
			formatter.PrintMessage("No RPN v1 groups found")
			return nil
		}

		return formatter.Print(groups)
	},
}

var rpnV1GetCmd = &cobra.Command{
	Use:   "get [group-id]",
	Short: "Get RPN v1 group details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		groupID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid group ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		group, err := client.GetRPNGroup(groupID)
		if err != nil {
			return fmt.Errorf("failed to get RPN group: %w", err)
		}

		return formatter.Print(group)
	},
}

var rpnV1CreateCmd = &cobra.Command{
	Use:   "create [name]",
	Short: "Create a new RPN v1 group",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		serverIDsStr, _ := cmd.Flags().GetString("servers")

		var serverIDs []int64
		if serverIDsStr != "" {
			for _, idStr := range strings.Split(serverIDsStr, ",") {
				id, err := strconv.ParseInt(strings.TrimSpace(idStr), 10, 64)
				if err != nil {
					return fmt.Errorf("invalid server ID: %s", idStr)
				}
				serverIDs = append(serverIDs, id)
			}
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		group, err := client.CreateRPNGroup(name, serverIDs)
		if err != nil {
			return fmt.Errorf("failed to create RPN group: %w", err)
		}

		formatter.PrintSuccess("Created RPN v1 group: %s (ID: %d)", group.Name, group.ID)
		return formatter.Print(group)
	},
}

var rpnV1AddServersCmd = &cobra.Command{
	Use:   "add-servers [group-id]",
	Short: "Add servers to an RPN v1 group",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		groupID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid group ID: %s", args[0])
		}

		serverIDsStr, _ := cmd.Flags().GetString("servers")
		if serverIDsStr == "" {
			return fmt.Errorf("--servers flag is required")
		}

		var serverIDs []int64
		for _, idStr := range strings.Split(serverIDsStr, ",") {
			id, err := strconv.ParseInt(strings.TrimSpace(idStr), 10, 64)
			if err != nil {
				return fmt.Errorf("invalid server ID: %s", idStr)
			}
			serverIDs = append(serverIDs, id)
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.AddServersToRPNGroup(groupID, serverIDs); err != nil {
			return fmt.Errorf("failed to add servers: %w", err)
		}

		formatter.PrintSuccess("Added servers to RPN group %d", groupID)
		return nil
	},
}

var rpnV1RemoveServersCmd = &cobra.Command{
	Use:   "remove-servers [group-id]",
	Short: "Remove servers from an RPN v1 group",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		groupID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid group ID: %s", args[0])
		}

		serverIDsStr, _ := cmd.Flags().GetString("servers")
		if serverIDsStr == "" {
			return fmt.Errorf("--servers flag is required")
		}

		var serverIDs []int64
		for _, idStr := range strings.Split(serverIDsStr, ",") {
			id, err := strconv.ParseInt(strings.TrimSpace(idStr), 10, 64)
			if err != nil {
				return fmt.Errorf("invalid server ID: %s", idStr)
			}
			serverIDs = append(serverIDs, id)
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.RemoveServersFromRPNGroup(groupID, serverIDs); err != nil {
			return fmt.Errorf("failed to remove servers: %w", err)
		}

		formatter.PrintSuccess("Removed servers from RPN group %d", groupID)
		return nil
	},
}

// RPN v2 commands
var rpnV2Cmd = &cobra.Command{
	Use:   "v2",
	Short: "Manage RPN v2 groups",
}

var rpnV2ListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all RPN v2 groups",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := getClient()
		if err != nil {
			return err
		}

		groups, err := client.ListRPNv2Groups()
		if err != nil {
			return fmt.Errorf("failed to list RPN v2 groups: %w", err)
		}

		if len(groups) == 0 {
			formatter.PrintMessage("No RPN v2 groups found")
			return nil
		}

		return formatter.Print(groups)
	},
}

var rpnV2GetCmd = &cobra.Command{
	Use:   "get [group-id]",
	Short: "Get RPN v2 group details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		groupID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid group ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		group, err := client.GetRPNv2Group(groupID)
		if err != nil {
			return fmt.Errorf("failed to get RPN v2 group: %w", err)
		}

		return formatter.Print(group)
	},
}

var rpnV2CreateCmd = &cobra.Command{
	Use:   "create [name]",
	Short: "Create a new RPN v2 group",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		description, _ := cmd.Flags().GetString("description")

		client, err := getClient()
		if err != nil {
			return err
		}

		group, err := client.CreateRPNv2Group(name, description)
		if err != nil {
			return fmt.Errorf("failed to create RPN v2 group: %w", err)
		}

		formatter.PrintSuccess("Created RPN v2 group: %s (ID: %d)", group.Name, group.ID)
		return formatter.Print(group)
	},
}

var rpnV2DeleteCmd = &cobra.Command{
	Use:   "delete [group-id]",
	Short: "Delete an RPN v2 group",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		groupID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid group ID: %s", args[0])
		}

		if !confirmAction(fmt.Sprintf("Delete RPN v2 group %d?", groupID)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.DeleteRPNv2Group(groupID); err != nil {
			return fmt.Errorf("failed to delete RPN v2 group: %w", err)
		}

		formatter.PrintSuccess("Deleted RPN v2 group %d", groupID)
		return nil
	},
}

var rpnV2AddMemberCmd = &cobra.Command{
	Use:   "add-member [group-id] [server-id]",
	Short: "Add a server to an RPN v2 group",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		groupID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid group ID: %s", args[0])
		}
		serverID, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid server ID: %s", args[1])
		}

		vlanID, _ := cmd.Flags().GetInt("vlan-id")

		client, err := getClient()
		if err != nil {
			return err
		}

		member, err := client.AddRPNv2Member(groupID, serverID, vlanID)
		if err != nil {
			return fmt.Errorf("failed to add member: %w", err)
		}

		formatter.PrintSuccess("Added server %d to RPN v2 group %d", serverID, groupID)
		return formatter.Print(member)
	},
}

var rpnV2RemoveMemberCmd = &cobra.Command{
	Use:   "remove-member [group-id] [member-id]",
	Short: "Remove a member from an RPN v2 group",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		groupID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid group ID: %s", args[0])
		}
		memberID, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid member ID: %s", args[1])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.RemoveRPNv2Member(groupID, memberID); err != nil {
			return fmt.Errorf("failed to remove member: %w", err)
		}

		formatter.PrintSuccess("Removed member %d from RPN v2 group %d", memberID, groupID)
		return nil
	},
}

var rpnV2CompatibilityCmd = &cobra.Command{
	Use:   "compatibility",
	Short: "Manage v1/v2 compatibility mode",
}

var rpnV2CompatibilityEnableCmd = &cobra.Command{
	Use:   "enable [group-id]",
	Short: "Enable v1/v2 compatibility mode",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		groupID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid group ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.EnableRPNv2Compatibility(groupID); err != nil {
			return fmt.Errorf("failed to enable compatibility: %w", err)
		}

		formatter.PrintSuccess("Enabled v1/v2 compatibility for group %d", groupID)
		return nil
	},
}

var rpnV2CompatibilityDisableCmd = &cobra.Command{
	Use:   "disable [group-id]",
	Short: "Disable v1/v2 compatibility mode",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		groupID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid group ID: %s", args[0])
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.DisableRPNv2Compatibility(groupID); err != nil {
			return fmt.Errorf("failed to disable compatibility: %w", err)
		}

		formatter.PrintSuccess("Disabled v1/v2 compatibility for group %d", groupID)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(rpnCmd)

	// RPN v1 commands
	rpnCmd.AddCommand(rpnV1Cmd)
	rpnV1Cmd.AddCommand(rpnV1ListCmd)
	rpnV1Cmd.AddCommand(rpnV1GetCmd)
	rpnV1Cmd.AddCommand(rpnV1CreateCmd)
	rpnV1CreateCmd.Flags().String("servers", "", "Comma-separated list of server IDs")
	rpnV1Cmd.AddCommand(rpnV1AddServersCmd)
	rpnV1AddServersCmd.Flags().String("servers", "", "Comma-separated list of server IDs (required)")
	rpnV1Cmd.AddCommand(rpnV1RemoveServersCmd)
	rpnV1RemoveServersCmd.Flags().String("servers", "", "Comma-separated list of server IDs (required)")

	// RPN v2 commands
	rpnCmd.AddCommand(rpnV2Cmd)
	rpnV2Cmd.AddCommand(rpnV2ListCmd)
	rpnV2Cmd.AddCommand(rpnV2GetCmd)
	rpnV2Cmd.AddCommand(rpnV2CreateCmd)
	rpnV2CreateCmd.Flags().String("description", "", "Group description")
	rpnV2Cmd.AddCommand(rpnV2DeleteCmd)
	rpnV2Cmd.AddCommand(rpnV2AddMemberCmd)
	rpnV2AddMemberCmd.Flags().Int("vlan-id", 0, "VLAN ID for the member")
	rpnV2Cmd.AddCommand(rpnV2RemoveMemberCmd)

	// Compatibility commands
	rpnV2Cmd.AddCommand(rpnV2CompatibilityCmd)
	rpnV2CompatibilityCmd.AddCommand(rpnV2CompatibilityEnableCmd)
	rpnV2CompatibilityCmd.AddCommand(rpnV2CompatibilityDisableCmd)
}
