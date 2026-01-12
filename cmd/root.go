package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/yan/online-cli/pkg/api"
	"github.com/yan/online-cli/pkg/config"
	"github.com/yan/online-cli/pkg/output"
)

var (
	// Global flags
	cfgFile       string
	outputFormat  string
	accountName   string
	forceFlag     bool

	// Global state
	cfg       *config.Config
	formatter *output.Formatter
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "online-cli",
	Short: "CLI client for Online.net (Scaleway Dedibox) API",
	Long: `A comprehensive CLI tool for managing Online.net (Scaleway Dedibox) resources.

Supports multi-account configuration with per-resource token management,
DNS zone operations with batch support, failover IP management, and server operations.

Configuration is stored in ~/.config/online-cli/config.yaml

Example configuration:
  accounts:
    - name: production
      token: your-api-token
      default: true
      domains:
        - example.com
      tags:
        - production
    - name: staging
      token: another-token
      domains:
        - staging.example.com
      tags:
        - staging`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Skip config loading for config init command
		if cmd.Name() == "init" && cmd.Parent() != nil && cmd.Parent().Name() == "config" {
			return nil
		}

		var err error
		cfg, err = config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		// Set output format
		format := outputFormat
		if format == "" {
			format = cfg.OutputFormat
		}
		formatter = output.NewFormatter(format)

		return nil
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is ~/.config/online-cli/config.yaml)")
	rootCmd.PersistentFlags().StringVarP(&outputFormat, "output", "o", "", "output format: json, table, yaml (default table)")
	rootCmd.PersistentFlags().StringVarP(&accountName, "account", "a", "", "account name to use (default: default account)")
	rootCmd.PersistentFlags().BoolVarP(&forceFlag, "force", "f", false, "skip confirmation prompts for dangerous operations")
}

// getClient returns an API client for the specified or default account
func getClient() (*api.Client, error) {
	var account *config.Account
	var err error

	if accountName != "" {
		account, err = cfg.GetAccount(accountName)
	} else {
		account, err = cfg.GetDefaultAccount()
	}

	if err != nil {
		return nil, err
	}

	timeout := time.Duration(cfg.Timeout) * time.Second
	return api.NewClient(cfg.APIBaseURL, account.Token, timeout), nil
}

// getClientForAccount returns an API client for a specific account
func getClientForAccount(acc *config.Account) *api.Client {
	timeout := time.Duration(cfg.Timeout) * time.Second
	return api.NewClient(cfg.APIBaseURL, acc.Token, timeout)
}

// getAccountsForDomain returns all accounts that can manage a domain
func getAccountsForDomain(domain string) []*config.Account {
	return cfg.GetAccountsForDomain(domain)
}

// getAccountsForServer returns all accounts that can manage a server
func getAccountsForServer(serverID int64) []*config.Account {
	return cfg.GetAccountsForServer(serverID)
}

// confirmAction asks for user confirmation unless --force is set
func confirmAction(prompt string) bool {
	if forceFlag {
		return true
	}

	fmt.Printf("%s [y/N]: ", prompt)
	var response string
	fmt.Scanln(&response)
	return response == "y" || response == "Y" || response == "yes" || response == "Yes"
}

// getFormatter returns the output formatter
func getFormatter() *output.Formatter {
	return formatter
}
