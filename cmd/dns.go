package cmd

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/yan/online-cli/pkg/api"
)

var dnsCmd = &cobra.Command{
	Use:     "dns",
	Aliases: []string{"domain", "zone"},
	Short:   "Manage DNS zones and records",
	Long: `Manage DNS zones and records for your domains.

Supports full CRUD operations on DNS records with batch import/export capabilities.
Zone versioning allows you to create and test changes before activating them.`,
}

// Domain commands
var domainListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all domains",
	Long:  `List all domains across all configured accounts.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		allAccounts, _ := cmd.Flags().GetBool("all-accounts")

		type domainInfo struct {
			Account string
			Name    string
			Status  string
			DNSSec  bool
		}

		var domains []domainInfo

		if allAccounts {
			for _, acc := range cfg.Accounts {
				client := getClientForAccount(&acc)
				doms, err := client.ListDomains()
				if err != nil {
					formatter.PrintWarning("Failed to list domains for account %s: %v", acc.Name, err)
					continue
				}

				for _, d := range doms {
					domains = append(domains, domainInfo{
						Account: acc.Name,
						Name:    d.Name,
						Status:  d.Status,
						DNSSec:  d.DNSSec,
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

			doms, err := client.ListDomains()
			if err != nil {
				return fmt.Errorf("failed to list domains: %w", err)
			}

			for _, d := range doms {
				domains = append(domains, domainInfo{
					Account: acc.Name,
					Name:    d.Name,
					Status:  d.Status,
					DNSSec:  d.DNSSec,
				})
			}
		}

		if len(domains) == 0 {
			formatter.PrintMessage("No domains found")
			return nil
		}

		headers := []string{"ACCOUNT", "DOMAIN", "STATUS", "DNSSEC"}
		var rows [][]string
		for _, d := range domains {
			dnssec := "no"
			if d.DNSSec {
				dnssec = "yes"
			}
			rows = append(rows, []string{
				d.Account,
				d.Name,
				d.Status,
				dnssec,
			})
		}
		formatter.CustomTable(headers, rows)
		return nil
	},
}

var domainGetCmd = &cobra.Command{
	Use:   "get [domain]",
	Short: "Get domain details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		domainName := args[0]

		client, err := getClient()
		if err != nil {
			return err
		}

		domain, err := client.GetDomain(domainName)
		if err != nil {
			return fmt.Errorf("failed to get domain: %w", err)
		}

		return formatter.Print(domain)
	},
}

// Zone version commands
var zoneVersionCmd = &cobra.Command{
	Use:   "version",
	Short: "Manage zone versions",
	Long: `Manage DNS zone versions.

Zone versioning allows you to create new versions, test them, and activate when ready.
This prevents accidental changes from affecting production immediately.`,
}

var zoneVersionListCmd = &cobra.Command{
	Use:   "list [domain]",
	Short: "List zone versions",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		domainName := args[0]

		client, err := getClient()
		if err != nil {
			return err
		}

		versions, err := client.ListDomainVersions(domainName)
		if err != nil {
			return fmt.Errorf("failed to list versions: %w", err)
		}

		return formatter.Print(versions)
	},
}

var zoneVersionCreateCmd = &cobra.Command{
	Use:   "create [domain] [name]",
	Short: "Create a new zone version",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		domainName := args[0]
		versionName := args[1]

		client, err := getClient()
		if err != nil {
			return err
		}

		version, err := client.CreateDomainVersion(domainName, versionName)
		if err != nil {
			return fmt.Errorf("failed to create version: %w", err)
		}

		formatter.PrintSuccess("Created zone version '%s' (ID: %s)", versionName, version.UUIDRef)
		return formatter.Print(version)
	},
}

var zoneVersionActivateCmd = &cobra.Command{
	Use:   "activate [domain] [version-id]",
	Short: "Activate a zone version",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		domainName := args[0]
		versionID := args[1]

		if !confirmAction(fmt.Sprintf("Activate zone version %s for %s? This will affect live DNS!", versionID, domainName)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.EnableDomainVersion(domainName, versionID); err != nil {
			return fmt.Errorf("failed to activate version: %w", err)
		}

		formatter.PrintSuccess("Activated zone version %s for %s", versionID, domainName)
		return nil
	},
}

var zoneVersionDeleteCmd = &cobra.Command{
	Use:   "delete [domain] [version-id]",
	Short: "Delete a zone version",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		domainName := args[0]
		versionID := args[1]

		if !confirmAction(fmt.Sprintf("Delete zone version %s for %s?", versionID, domainName)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.DeleteDomainVersion(domainName, versionID); err != nil {
			return fmt.Errorf("failed to delete version: %w", err)
		}

		formatter.PrintSuccess("Deleted zone version %s", versionID)
		return nil
	},
}

// Record commands
var recordCmd = &cobra.Command{
	Use:   "record",
	Short: "Manage DNS records",
	Long:  `Manage DNS records within a domain zone.`,
}

var recordListCmd = &cobra.Command{
	Use:   "list [domain]",
	Short: "List DNS records",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		domainName := args[0]
		recordType, _ := cmd.Flags().GetString("type")
		name, _ := cmd.Flags().GetString("name")

		client, err := getClient()
		if err != nil {
			return err
		}

		records, err := client.GetActiveZoneRecords(domainName)
		if err != nil {
			return fmt.Errorf("failed to get records: %w", err)
		}

		// Filter if requested
		var filtered []api.DNSRecord
		for _, r := range records {
			if recordType != "" && r.Type != recordType {
				continue
			}
			if name != "" && r.Name != name {
				continue
			}
			filtered = append(filtered, r)
		}

		if len(filtered) == 0 {
			formatter.PrintMessage("No records found")
			return nil
		}

		headers := []string{"ID", "NAME", "TYPE", "TTL", "DATA", "PRIORITY"}
		var rows [][]string
		for _, r := range filtered {
			priority := ""
			if r.Priority > 0 {
				priority = fmt.Sprintf("%d", r.Priority)
			}
			rows = append(rows, []string{
				fmt.Sprintf("%d", r.ID),
				r.Name,
				r.Type,
				fmt.Sprintf("%d", r.TTL),
				r.Data,
				priority,
			})
		}
		formatter.CustomTable(headers, rows)
		return nil
	},
}

var recordAddCmd = &cobra.Command{
	Use:   "add [domain]",
	Short: "Add a DNS record",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		domainName := args[0]

		name, _ := cmd.Flags().GetString("name")
		recordType, _ := cmd.Flags().GetString("type")
		data, _ := cmd.Flags().GetString("data")
		ttl, _ := cmd.Flags().GetInt("ttl")
		priority, _ := cmd.Flags().GetInt("priority")

		if name == "" || recordType == "" || data == "" {
			return fmt.Errorf("--name, --type, and --data are required")
		}

		record := api.DNSRecord{
			Name:     name,
			Type:     strings.ToUpper(recordType),
			Data:     data,
			TTL:      ttl,
			Priority: priority,
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		created, err := client.CreateActiveZoneRecord(domainName, record)
		if err != nil {
			return fmt.Errorf("failed to create record: %w", err)
		}

		formatter.PrintSuccess("Created %s record for %s.%s -> %s (ID: %d)", created.Type, created.Name, domainName, created.Data, created.ID)
		return nil
	},
}

var recordUpdateCmd = &cobra.Command{
	Use:   "update [domain] [record-id]",
	Short: "Update a DNS record",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		domainName := args[0]
		recordID, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid record ID: %s", args[1])
		}

		name, _ := cmd.Flags().GetString("name")
		recordType, _ := cmd.Flags().GetString("type")
		data, _ := cmd.Flags().GetString("data")
		ttl, _ := cmd.Flags().GetInt("ttl")
		priority, _ := cmd.Flags().GetInt("priority")

		if name == "" || recordType == "" || data == "" {
			return fmt.Errorf("--name, --type, and --data are required")
		}

		record := api.DNSRecord{
			ID:       recordID,
			Name:     name,
			Type:     strings.ToUpper(recordType),
			Data:     data,
			TTL:      ttl,
			Priority: priority,
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		updated, err := client.UpdateZoneRecord(domainName, recordID, record)
		if err != nil {
			return fmt.Errorf("failed to update record: %w", err)
		}

		formatter.PrintSuccess("Updated record %d: %s %s %s", updated.ID, updated.Name, updated.Type, updated.Data)
		return nil
	},
}

var recordDeleteCmd = &cobra.Command{
	Use:   "delete [domain] [record-id]",
	Short: "Delete a DNS record",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		domainName := args[0]
		recordID, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid record ID: %s", args[1])
		}

		if !confirmAction(fmt.Sprintf("Delete record %d from %s?", recordID, domainName)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.DeleteZoneRecord(domainName, recordID); err != nil {
			return fmt.Errorf("failed to delete record: %w", err)
		}

		formatter.PrintSuccess("Deleted record %d", recordID)
		return nil
	},
}

// Subdomain convenience commands
var subdomainCmd = &cobra.Command{
	Use:   "subdomain",
	Short: "Convenience commands for subdomain management",
	Long: `Convenience commands for managing subdomains.

These commands simplify common subdomain operations like creating A records
for new subdomains or updating existing ones.`,
}

var subdomainAddCmd = &cobra.Command{
	Use:   "add [domain] [subdomain] [ip]",
	Short: "Add a subdomain pointing to an IP",
	Long: `Add a new subdomain A record pointing to an IP address.

Example:
  online-cli dns subdomain add example.com www 1.2.3.4
  online-cli dns subdomain add example.com api 1.2.3.4 --ttl 300`,
	Args: cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		domainName := args[0]
		subdomain := args[1]
		ip := args[2]
		ttl, _ := cmd.Flags().GetInt("ttl")

		record := api.DNSRecord{
			Name: subdomain,
			Type: "A",
			Data: ip,
			TTL:  ttl,
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		created, err := client.CreateActiveZoneRecord(domainName, record)
		if err != nil {
			return fmt.Errorf("failed to create subdomain: %w", err)
		}

		formatter.PrintSuccess("Created %s.%s -> %s (ID: %d)", subdomain, domainName, ip, created.ID)
		return nil
	},
}

var subdomainSetCmd = &cobra.Command{
	Use:   "set [domain] [subdomain] [ip]",
	Short: "Set/update a subdomain to point to an IP",
	Long: `Set or update a subdomain A record to point to an IP.

If the subdomain already exists, it will be updated.
If it doesn't exist, it will be created.`,
	Args: cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		domainName := args[0]
		subdomain := args[1]
		ip := args[2]
		ttl, _ := cmd.Flags().GetInt("ttl")

		client, err := getClient()
		if err != nil {
			return err
		}

		// Check if record exists
		records, err := client.GetActiveZoneRecords(domainName)
		if err != nil {
			return fmt.Errorf("failed to get records: %w", err)
		}

		var existingID int64
		for _, r := range records {
			if r.Name == subdomain && r.Type == "A" {
				existingID = r.ID
				break
			}
		}

		record := api.DNSRecord{
			Name: subdomain,
			Type: "A",
			Data: ip,
			TTL:  ttl,
		}

		if existingID > 0 {
			// Update existing
			_, err := client.UpdateZoneRecord(domainName, existingID, record)
			if err != nil {
				return fmt.Errorf("failed to update subdomain: %w", err)
			}
			formatter.PrintSuccess("Updated %s.%s -> %s", subdomain, domainName, ip)
		} else {
			// Create new
			created, err := client.CreateActiveZoneRecord(domainName, record)
			if err != nil {
				return fmt.Errorf("failed to create subdomain: %w", err)
			}
			formatter.PrintSuccess("Created %s.%s -> %s (ID: %d)", subdomain, domainName, ip, created.ID)
		}

		return nil
	},
}

var subdomainDeleteCmd = &cobra.Command{
	Use:   "delete [domain] [subdomain]",
	Short: "Delete a subdomain",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		domainName := args[0]
		subdomain := args[1]
		recordType, _ := cmd.Flags().GetString("type")

		if recordType == "" {
			recordType = "A"
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		// Find the record
		records, err := client.GetActiveZoneRecords(domainName)
		if err != nil {
			return fmt.Errorf("failed to get records: %w", err)
		}

		var toDelete []api.DNSRecord
		for _, r := range records {
			if r.Name == subdomain && r.Type == strings.ToUpper(recordType) {
				toDelete = append(toDelete, r)
			}
		}

		if len(toDelete) == 0 {
			return fmt.Errorf("no %s record found for %s.%s", recordType, subdomain, domainName)
		}

		if !confirmAction(fmt.Sprintf("Delete %d %s record(s) for %s.%s?", len(toDelete), recordType, subdomain, domainName)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		for _, r := range toDelete {
			if err := client.DeleteZoneRecord(domainName, r.ID); err != nil {
				formatter.PrintWarning("Failed to delete record %d: %v", r.ID, err)
			} else {
				formatter.PrintSuccess("Deleted %s %s -> %s (ID: %d)", r.Name, r.Type, r.Data, r.ID)
			}
		}

		return nil
	},
}

// Batch operations
var batchCmd = &cobra.Command{
	Use:   "batch",
	Short: "Batch DNS operations",
	Long:  `Perform batch DNS operations like importing zone files or exporting zones.`,
}

var batchImportCmd = &cobra.Command{
	Use:   "import [domain]",
	Short: "Import DNS records from a file",
	Long: `Import DNS records from a zone file or CSV.

Supported formats:
  - Zone file format (BIND-style)
  - CSV (name,type,ttl,data,priority)

Example zone file:
  www     A     3600  1.2.3.4
  mail    MX    3600  10 mail.example.com.
  @       TXT   3600  "v=spf1 include:_spf.google.com ~all"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		domainName := args[0]
		file, _ := cmd.Flags().GetString("file")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		replace, _ := cmd.Flags().GetBool("replace")

		if file == "" {
			return fmt.Errorf("--file is required")
		}

		records, err := parseZoneFile(file)
		if err != nil {
			return fmt.Errorf("failed to parse zone file: %w", err)
		}

		if len(records) == 0 {
			return fmt.Errorf("no records found in file")
		}

		fmt.Printf("Parsed %d records from %s:\n", len(records), file)
		for _, r := range records {
			fmt.Printf("  %s\t%s\t%d\t%s\n", r.Name, r.Type, r.TTL, r.Data)
		}

		if dryRun {
			formatter.PrintMessage("\nDry run - no changes made")
			return nil
		}

		if !confirmAction(fmt.Sprintf("Import %d records to %s?", len(records), domainName)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		// If replace, delete existing records first
		if replace {
			existing, err := client.GetActiveZoneRecords(domainName)
			if err != nil {
				return fmt.Errorf("failed to get existing records: %w", err)
			}

			fmt.Printf("Deleting %d existing records...\n", len(existing))
			for _, r := range existing {
				if err := client.DeleteZoneRecord(domainName, r.ID); err != nil {
					formatter.PrintWarning("Failed to delete record %d: %v", r.ID, err)
				}
			}
		}

		// Import new records
		var success, failed int
		for _, r := range records {
			_, err := client.CreateActiveZoneRecord(domainName, r)
			if err != nil {
				formatter.PrintWarning("Failed to create %s %s: %v", r.Name, r.Type, err)
				failed++
			} else {
				success++
			}
		}

		formatter.PrintMessage("\nImport complete: %d succeeded, %d failed", success, failed)
		return nil
	},
}

var batchExportCmd = &cobra.Command{
	Use:   "export [domain]",
	Short: "Export DNS records to a file",
	Long: `Export DNS records to a zone file format.

Output can be used for backup or to import to another domain.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		domainName := args[0]
		file, _ := cmd.Flags().GetString("file")

		client, err := getClient()
		if err != nil {
			return err
		}

		records, err := client.GetActiveZoneRecords(domainName)
		if err != nil {
			return fmt.Errorf("failed to get records: %w", err)
		}

		var output strings.Builder
		output.WriteString(fmt.Sprintf("; Zone file for %s\n", domainName))
		output.WriteString(fmt.Sprintf("; Exported by online-cli\n"))
		output.WriteString(fmt.Sprintf("; %d records\n\n", len(records)))

		for _, r := range records {
			if r.Priority > 0 {
				output.WriteString(fmt.Sprintf("%s\t%d\tIN\t%s\t%d %s\n", r.Name, r.TTL, r.Type, r.Priority, r.Data))
			} else {
				output.WriteString(fmt.Sprintf("%s\t%d\tIN\t%s\t%s\n", r.Name, r.TTL, r.Type, r.Data))
			}
		}

		if file != "" {
			if err := os.WriteFile(file, []byte(output.String()), 0644); err != nil {
				return fmt.Errorf("failed to write file: %w", err)
			}
			formatter.PrintSuccess("Exported %d records to %s", len(records), file)
		} else {
			fmt.Print(output.String())
		}

		return nil
	},
}

// Secondary DNS
var secondaryDNSCmd = &cobra.Command{
	Use:   "secondary",
	Short: "Manage secondary DNS",
	Long:  `Manage secondary DNS entries for external domains.`,
}

var secondaryDNSListCmd = &cobra.Command{
	Use:   "list",
	Short: "List secondary DNS entries",
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := getClient()
		if err != nil {
			return err
		}

		entries, err := client.ListSecondaryDNS()
		if err != nil {
			return fmt.Errorf("failed to list secondary DNS: %w", err)
		}

		return formatter.Print(entries)
	},
}

var secondaryDNSAddCmd = &cobra.Command{
	Use:   "add [domain] [ip]",
	Short: "Add a secondary DNS entry",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		domain := args[0]
		ip := args[1]

		client, err := getClient()
		if err != nil {
			return err
		}

		entry, err := client.AddSecondaryDNS(domain, ip)
		if err != nil {
			return fmt.Errorf("failed to add secondary DNS: %w", err)
		}

		formatter.PrintSuccess("Added secondary DNS for %s", domain)
		return formatter.Print(entry)
	},
}

var secondaryDNSDeleteCmd = &cobra.Command{
	Use:   "delete [domain]",
	Short: "Delete a secondary DNS entry",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		domain := args[0]

		if !confirmAction(fmt.Sprintf("Delete secondary DNS for %s?", domain)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		client, err := getClient()
		if err != nil {
			return err
		}

		if err := client.DeleteSecondaryDNS(domain); err != nil {
			return fmt.Errorf("failed to delete secondary DNS: %w", err)
		}

		formatter.PrintSuccess("Deleted secondary DNS for %s", domain)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(dnsCmd)

	// Domain commands
	dnsCmd.AddCommand(domainListCmd)
	domainListCmd.Flags().Bool("all-accounts", false, "List domains from all configured accounts")
	dnsCmd.AddCommand(domainGetCmd)

	// Zone version commands
	dnsCmd.AddCommand(zoneVersionCmd)
	zoneVersionCmd.AddCommand(zoneVersionListCmd)
	zoneVersionCmd.AddCommand(zoneVersionCreateCmd)
	zoneVersionCmd.AddCommand(zoneVersionActivateCmd)
	zoneVersionCmd.AddCommand(zoneVersionDeleteCmd)

	// Record commands
	dnsCmd.AddCommand(recordCmd)
	recordCmd.AddCommand(recordListCmd)
	recordListCmd.Flags().String("type", "", "Filter by record type (A, AAAA, CNAME, MX, TXT, etc.)")
	recordListCmd.Flags().String("name", "", "Filter by record name")

	recordCmd.AddCommand(recordAddCmd)
	recordAddCmd.Flags().String("name", "", "Record name (subdomain or @ for root)")
	recordAddCmd.Flags().String("type", "", "Record type (A, AAAA, CNAME, MX, TXT, etc.)")
	recordAddCmd.Flags().String("data", "", "Record data/value")
	recordAddCmd.Flags().Int("ttl", 3600, "Time to live in seconds")
	recordAddCmd.Flags().Int("priority", 0, "Priority (for MX, SRV records)")

	recordCmd.AddCommand(recordUpdateCmd)
	recordUpdateCmd.Flags().String("name", "", "Record name")
	recordUpdateCmd.Flags().String("type", "", "Record type")
	recordUpdateCmd.Flags().String("data", "", "Record data/value")
	recordUpdateCmd.Flags().Int("ttl", 3600, "Time to live")
	recordUpdateCmd.Flags().Int("priority", 0, "Priority")

	recordCmd.AddCommand(recordDeleteCmd)

	// Subdomain commands
	dnsCmd.AddCommand(subdomainCmd)
	subdomainCmd.AddCommand(subdomainAddCmd)
	subdomainAddCmd.Flags().Int("ttl", 3600, "Time to live")

	subdomainCmd.AddCommand(subdomainSetCmd)
	subdomainSetCmd.Flags().Int("ttl", 3600, "Time to live")

	subdomainCmd.AddCommand(subdomainDeleteCmd)
	subdomainDeleteCmd.Flags().String("type", "A", "Record type to delete")

	// Batch commands
	dnsCmd.AddCommand(batchCmd)
	batchCmd.AddCommand(batchImportCmd)
	batchImportCmd.Flags().String("file", "", "Zone file to import (required)")
	batchImportCmd.Flags().Bool("dry-run", false, "Show what would be imported without making changes")
	batchImportCmd.Flags().Bool("replace", false, "Delete all existing records before importing")

	batchCmd.AddCommand(batchExportCmd)
	batchExportCmd.Flags().String("file", "", "Output file (stdout if not specified)")

	// Secondary DNS commands
	dnsCmd.AddCommand(secondaryDNSCmd)
	secondaryDNSCmd.AddCommand(secondaryDNSListCmd)
	secondaryDNSCmd.AddCommand(secondaryDNSAddCmd)
	secondaryDNSCmd.AddCommand(secondaryDNSDeleteCmd)
}

// parseZoneFile parses a simple zone file format
func parseZoneFile(filename string) ([]api.DNSRecord, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var records []api.DNSRecord
	scanner := bufio.NewScanner(file)

	// Simple zone file parser
	// Format: name [ttl] [class] type data
	// Or CSV: name,type,ttl,data[,priority]
	lineRegex := regexp.MustCompile(`^(\S+)\s+(\d+)?\s*(IN)?\s*(A|AAAA|CNAME|MX|TXT|NS|SRV|PTR)\s+(.+)$`)
	csvRegex := regexp.MustCompile(`^([^,]+),([^,]+),(\d+),(.+?)(?:,(\d+))?$`)

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}

		// Try zone file format
		if matches := lineRegex.FindStringSubmatch(line); matches != nil {
			name := matches[1]
			ttl := 3600
			if matches[2] != "" {
				ttl, _ = strconv.Atoi(matches[2])
			}
			recordType := matches[4]
			data := strings.TrimSpace(matches[5])

			// Handle MX priority
			var priority int
			if recordType == "MX" {
				parts := strings.SplitN(data, " ", 2)
				if len(parts) == 2 {
					priority, _ = strconv.Atoi(parts[0])
					data = parts[1]
				}
			}

			records = append(records, api.DNSRecord{
				Name:     name,
				Type:     recordType,
				TTL:      ttl,
				Data:     data,
				Priority: priority,
			})
			continue
		}

		// Try CSV format
		if matches := csvRegex.FindStringSubmatch(line); matches != nil {
			name := matches[1]
			recordType := strings.ToUpper(matches[2])
			ttl, _ := strconv.Atoi(matches[3])
			data := matches[4]
			priority := 0
			if matches[5] != "" {
				priority, _ = strconv.Atoi(matches[5])
			}

			records = append(records, api.DNSRecord{
				Name:     name,
				Type:     recordType,
				TTL:      ttl,
				Data:     data,
				Priority: priority,
			})
			continue
		}

		formatter.PrintWarning("Skipping unrecognized line %d: %s", lineNum, line)
	}

	return records, scanner.Err()
}
