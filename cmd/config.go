package cmd

import (
	"fmt"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
	"github.com/yan/online-cli/pkg/config"
	"github.com/yan/online-cli/pkg/output"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage CLI configuration",
	Long:  `Manage CLI configuration including accounts, tokens, and settings.`,
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize configuration with interactive setup",
	Long:  `Initialize the CLI configuration interactively. Creates a new configuration file with at least one account.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := config.ConfigPath()
		if err != nil {
			return err
		}

		cfg := config.DefaultConfig()

		fmt.Println("Welcome to online-cli configuration!")
		fmt.Printf("Configuration will be saved to: %s\n\n", path)

		// Add first account
		account, err := promptForAccount()
		if err != nil {
			return err
		}
		account.Default = true
		cfg.AddAccount(account)

		// Ask if user wants to add more accounts
		for {
			var addMore bool
			survey.AskOne(&survey.Confirm{
				Message: "Add another account?",
				Default: false,
			}, &addMore)

			if !addMore {
				break
			}

			account, err := promptForAccount()
			if err != nil {
				return err
			}
			cfg.AddAccount(account)
		}

		// Ask for default output format
		var format string
		survey.AskOne(&survey.Select{
			Message: "Default output format:",
			Options: []string{"table", "json", "yaml"},
			Default: "table",
		}, &format)
		cfg.OutputFormat = format

		if err := cfg.Save(); err != nil {
			return fmt.Errorf("failed to save configuration: %w", err)
		}

		fmt.Printf("\nConfiguration saved to %s\n", path)
		fmt.Printf("Added %d account(s)\n", len(cfg.Accounts))
		return nil
	},
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	Long:  `Display the current CLI configuration (tokens are masked).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Create a masked copy
		type maskedAccount struct {
			Name        string   `json:"name"`
			Token       string   `json:"token"`
			Description string   `json:"description,omitempty"`
			Tags        []string `json:"tags,omitempty"`
			Default     bool     `json:"default,omitempty"`
			Domains     []string `json:"domains,omitempty"`
		}

		type maskedConfig struct {
			Accounts       []maskedAccount `json:"accounts"`
			DefaultAccount string          `json:"default_account,omitempty"`
			OutputFormat   string          `json:"output_format"`
			APIBaseURL     string          `json:"api_base_url"`
			Timeout        int             `json:"timeout"`
		}

		masked := maskedConfig{
			DefaultAccount: cfg.DefaultAccount,
			OutputFormat:   cfg.OutputFormat,
			APIBaseURL:     cfg.APIBaseURL,
			Timeout:        cfg.Timeout,
		}

		for _, acc := range cfg.Accounts {
			maskedToken := maskToken(acc.Token)
			masked.Accounts = append(masked.Accounts, maskedAccount{
				Name:        acc.Name,
				Token:       maskedToken,
				Description: acc.Description,
				Tags:        acc.Tags,
				Default:     acc.Default,
				Domains:     acc.Domains,
			})
		}

		return formatter.Print(masked)
	},
}

var configAccountCmd = &cobra.Command{
	Use:   "account",
	Short: "Manage accounts",
	Long:  `Manage API accounts and tokens.`,
}

var configAccountListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all configured accounts",
	RunE: func(cmd *cobra.Command, args []string) error {
		accounts := cfg.ListAccounts()
		if len(accounts) == 0 {
			formatter.PrintMessage("No accounts configured. Run 'online-cli config init' to get started.")
			return nil
		}

		headers := []string{"NAME", "DESCRIPTION", "DEFAULT", "TAGS", "DOMAINS"}
		var rows [][]string

		for _, acc := range accounts {
			defaultStr := ""
			if acc.Default {
				defaultStr = "yes"
			}
			rows = append(rows, []string{
				acc.Name,
				acc.Description,
				defaultStr,
				strings.Join(acc.Tags, ", "),
				strings.Join(acc.Domains, ", "),
			})
		}

		formatter.CustomTable(headers, rows)
		return nil
	},
}

var configAccountAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new account",
	Long:  `Add a new API account interactively.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		account, err := promptForAccount()
		if err != nil {
			return err
		}

		if err := cfg.AddAccount(account); err != nil {
			return err
		}

		if err := cfg.Save(); err != nil {
			return fmt.Errorf("failed to save configuration: %w", err)
		}

		formatter.PrintSuccess("Account '%s' added successfully", account.Name)
		return nil
	},
}

var configAccountRemoveCmd = &cobra.Command{
	Use:   "remove [name]",
	Short: "Remove an account",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		if !confirmAction(fmt.Sprintf("Are you sure you want to remove account '%s'?", name)) {
			formatter.PrintMessage("Cancelled")
			return nil
		}

		if err := cfg.RemoveAccount(name); err != nil {
			return err
		}

		if err := cfg.Save(); err != nil {
			return fmt.Errorf("failed to save configuration: %w", err)
		}

		formatter.PrintSuccess("Account '%s' removed", name)
		return nil
	},
}

var configAccountSetDefaultCmd = &cobra.Command{
	Use:   "set-default [name]",
	Short: "Set the default account",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		// Verify account exists
		if _, err := cfg.GetAccount(name); err != nil {
			return err
		}

		// Clear existing defaults
		for i := range cfg.Accounts {
			cfg.Accounts[i].Default = false
		}

		// Set new default
		for i := range cfg.Accounts {
			if cfg.Accounts[i].Name == name {
				cfg.Accounts[i].Default = true
				break
			}
		}
		cfg.DefaultAccount = name

		if err := cfg.Save(); err != nil {
			return fmt.Errorf("failed to save configuration: %w", err)
		}

		formatter.PrintSuccess("Default account set to '%s'", name)
		return nil
	},
}

var configSetCmd = &cobra.Command{
	Use:   "set [key] [value]",
	Short: "Set a configuration value",
	Long: `Set a configuration value.

Available keys:
  output_format    Output format (json, table, yaml)
  api_base_url     API base URL
  timeout          Request timeout in seconds`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := args[0]
		value := args[1]

		switch key {
		case "output_format":
			if value != "json" && value != "table" && value != "yaml" {
				return fmt.Errorf("invalid output format: %s (must be json, table, or yaml)", value)
			}
			cfg.OutputFormat = value
		case "api_base_url":
			cfg.APIBaseURL = value
		case "timeout":
			var timeout int
			if _, err := fmt.Sscanf(value, "%d", &timeout); err != nil {
				return fmt.Errorf("invalid timeout value: %s", value)
			}
			cfg.Timeout = timeout
		default:
			return fmt.Errorf("unknown configuration key: %s", key)
		}

		if err := cfg.Save(); err != nil {
			return fmt.Errorf("failed to save configuration: %w", err)
		}

		formatter.PrintSuccess("Configuration updated: %s = %s", key, value)
		return nil
	},
}

var configPathCmd = &cobra.Command{
	Use:   "path",
	Short: "Show configuration file path",
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := config.ConfigPath()
		if err != nil {
			return err
		}
		fmt.Println(path)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configInitCmd)
	configCmd.AddCommand(configShowCmd)
	configCmd.AddCommand(configSetCmd)
	configCmd.AddCommand(configPathCmd)
	configCmd.AddCommand(configAccountCmd)
	configAccountCmd.AddCommand(configAccountListCmd)
	configAccountCmd.AddCommand(configAccountAddCmd)
	configAccountCmd.AddCommand(configAccountRemoveCmd)
	configAccountCmd.AddCommand(configAccountSetDefaultCmd)
}

// promptForAccount prompts the user to create a new account
func promptForAccount() (config.Account, error) {
	var account config.Account

	questions := []*survey.Question{
		{
			Name: "name",
			Prompt: &survey.Input{
				Message: "Account name (e.g., production, staging):",
			},
			Validate: survey.Required,
		},
		{
			Name: "token",
			Prompt: &survey.Password{
				Message: "API token:",
			},
			Validate: survey.Required,
		},
		{
			Name: "description",
			Prompt: &survey.Input{
				Message: "Description (optional):",
			},
		},
		{
			Name: "tags",
			Prompt: &survey.Input{
				Message: "Tags (comma-separated, e.g., production,dns,servers):",
			},
		},
		{
			Name: "domains",
			Prompt: &survey.Input{
				Message: "Domains this account manages (comma-separated, leave empty for all):",
			},
		},
	}

	answers := struct {
		Name        string
		Token       string
		Description string
		Tags        string
		Domains     string
	}{}

	if err := survey.Ask(questions, &answers); err != nil {
		return account, err
	}

	account.Name = answers.Name
	account.Token = answers.Token
	account.Description = answers.Description

	if answers.Tags != "" {
		for _, tag := range strings.Split(answers.Tags, ",") {
			tag = strings.TrimSpace(tag)
			if tag != "" {
				account.Tags = append(account.Tags, tag)
			}
		}
	}

	if answers.Domains != "" {
		for _, domain := range strings.Split(answers.Domains, ",") {
			domain = strings.TrimSpace(domain)
			if domain != "" {
				account.Domains = append(account.Domains, domain)
			}
		}
	}

	return account, nil
}

// maskToken masks a token for display
func maskToken(token string) string {
	if len(token) <= 8 {
		return "****"
	}
	return token[:4] + "..." + token[len(token)-4:]
}

// Ensure formatter is initialized for config commands
func init() {
	configShowCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		var err error
		cfg, err = config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}
		format := outputFormat
		if format == "" {
			format = cfg.OutputFormat
		}
		formatter = output.NewFormatter(format)
		return nil
	}
}
