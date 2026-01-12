package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Account represents a single API account/token configuration
type Account struct {
	Name        string   `yaml:"name"`
	Token       string   `yaml:"token"`
	Description string   `yaml:"description,omitempty"`
	Tags        []string `yaml:"tags,omitempty"`      // e.g., ["domains", "servers", "dns"]
	Default     bool     `yaml:"default,omitempty"`   // Mark as default account
	Domains     []string `yaml:"domains,omitempty"`   // Specific domains this account manages
	Servers     []int64  `yaml:"servers,omitempty"`   // Specific server IDs this account manages
}

// Config represents the full CLI configuration
type Config struct {
	Accounts       []Account `yaml:"accounts"`
	DefaultAccount string    `yaml:"default_account,omitempty"`
	OutputFormat   string    `yaml:"output_format,omitempty"` // json, table, yaml
	APIBaseURL     string    `yaml:"api_base_url,omitempty"`
	Timeout        int       `yaml:"timeout,omitempty"` // seconds
}

// DefaultConfig returns a config with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		Accounts:     []Account{},
		OutputFormat: "table",
		APIBaseURL:   "https://api.online.net/api/v1",
		Timeout:      30,
	}
}

// ConfigPath returns the path to the config file
func ConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, ".config", "online-cli", "config.yaml"), nil
}

// Load loads the configuration from disk
func Load() (*Config, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}

	// If config doesn't exist, return default
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return DefaultConfig(), nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Apply defaults for missing values
	if cfg.APIBaseURL == "" {
		cfg.APIBaseURL = "https://api.online.net/api/v1"
	}
	if cfg.OutputFormat == "" {
		cfg.OutputFormat = "table"
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 30
	}

	return &cfg, nil
}

// Save saves the configuration to disk
func (c *Config) Save() error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}

	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// GetAccount retrieves an account by name
func (c *Config) GetAccount(name string) (*Account, error) {
	for i := range c.Accounts {
		if c.Accounts[i].Name == name {
			return &c.Accounts[i], nil
		}
	}
	return nil, fmt.Errorf("account not found: %s", name)
}

// GetDefaultAccount returns the default account
func (c *Config) GetDefaultAccount() (*Account, error) {
	// First check explicit default
	if c.DefaultAccount != "" {
		return c.GetAccount(c.DefaultAccount)
	}

	// Then check accounts marked as default
	for i := range c.Accounts {
		if c.Accounts[i].Default {
			return &c.Accounts[i], nil
		}
	}

	// Fall back to first account
	if len(c.Accounts) > 0 {
		return &c.Accounts[0], nil
	}

	return nil, fmt.Errorf("no accounts configured")
}

// GetAccountsForDomain returns all accounts that manage a specific domain
func (c *Config) GetAccountsForDomain(domain string) []*Account {
	var accounts []*Account
	for i := range c.Accounts {
		// If no domains specified, account manages all
		if len(c.Accounts[i].Domains) == 0 {
			accounts = append(accounts, &c.Accounts[i])
			continue
		}
		// Check if domain is in the list
		for _, d := range c.Accounts[i].Domains {
			if d == domain {
				accounts = append(accounts, &c.Accounts[i])
				break
			}
		}
	}
	return accounts
}

// GetAccountsForServer returns all accounts that manage a specific server
func (c *Config) GetAccountsForServer(serverID int64) []*Account {
	var accounts []*Account
	for i := range c.Accounts {
		// If no servers specified, account manages all
		if len(c.Accounts[i].Servers) == 0 {
			accounts = append(accounts, &c.Accounts[i])
			continue
		}
		// Check if server is in the list
		for _, s := range c.Accounts[i].Servers {
			if s == serverID {
				accounts = append(accounts, &c.Accounts[i])
				break
			}
		}
	}
	return accounts
}

// GetAccountsByTag returns all accounts with a specific tag
func (c *Config) GetAccountsByTag(tag string) []*Account {
	var accounts []*Account
	for i := range c.Accounts {
		for _, t := range c.Accounts[i].Tags {
			if t == tag {
				accounts = append(accounts, &c.Accounts[i])
				break
			}
		}
	}
	return accounts
}

// AddAccount adds a new account to the configuration
func (c *Config) AddAccount(account Account) error {
	// Check for duplicate name
	for _, a := range c.Accounts {
		if a.Name == account.Name {
			return fmt.Errorf("account with name %s already exists", account.Name)
		}
	}
	c.Accounts = append(c.Accounts, account)
	return nil
}

// RemoveAccount removes an account by name
func (c *Config) RemoveAccount(name string) error {
	for i, a := range c.Accounts {
		if a.Name == name {
			c.Accounts = append(c.Accounts[:i], c.Accounts[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("account not found: %s", name)
}

// UpdateAccount updates an existing account
func (c *Config) UpdateAccount(name string, account Account) error {
	for i := range c.Accounts {
		if c.Accounts[i].Name == name {
			account.Name = name // Preserve original name
			c.Accounts[i] = account
			return nil
		}
	}
	return fmt.Errorf("account not found: %s", name)
}

// ListAccounts returns all configured accounts
func (c *Config) ListAccounts() []Account {
	return c.Accounts
}
