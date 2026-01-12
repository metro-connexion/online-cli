package api

import (
	"fmt"
	"net/url"
)

// Hosting operations

// ListHostings retrieves all hostings
func (c *Client) ListHostings() ([]Hosting, error) {
	var hostings []Hosting
	if err := c.Get("/hosting", &hostings); err != nil {
		return nil, err
	}
	return hostings, nil
}

// GetHosting retrieves a specific hosting
func (c *Client) GetHosting(hostingID int64) (*Hosting, error) {
	var hosting Hosting
	if err := c.Get(fmt.Sprintf("/hosting/%d", hostingID), &hosting); err != nil {
		return nil, err
	}
	return &hosting, nil
}

// UpdateHosting modifies hosting settings
func (c *Client) UpdateHosting(hostingID int64, settings map[string]interface{}) error {
	return c.Patch(fmt.Sprintf("/hosting/%d", hostingID), settings, nil)
}

// FTP Account operations

// ListHostingFTP retrieves all FTP accounts for a hosting
func (c *Client) ListHostingFTP(hostingID int64) ([]HostingFTP, error) {
	var accounts []HostingFTP
	if err := c.Get(fmt.Sprintf("/hosting/%d/ftp", hostingID), &accounts); err != nil {
		return nil, err
	}
	return accounts, nil
}

// CreateHostingFTP creates a new FTP account
func (c *Client) CreateHostingFTP(hostingID int64, login, password, path string) (*HostingFTP, error) {
	data := url.Values{}
	data.Set("login", login)
	data.Set("password", password)
	data.Set("path", path)
	var account HostingFTP
	if err := c.PostForm(fmt.Sprintf("/hosting/%d/ftp", hostingID), data, &account); err != nil {
		return nil, err
	}
	return &account, nil
}

// GetHostingFTP retrieves a specific FTP account
func (c *Client) GetHostingFTP(hostingID, ftpID int64) (*HostingFTP, error) {
	var account HostingFTP
	if err := c.Get(fmt.Sprintf("/hosting/%d/ftp/%d", hostingID, ftpID), &account); err != nil {
		return nil, err
	}
	return &account, nil
}

// UpdateHostingFTP updates an FTP account
func (c *Client) UpdateHostingFTP(hostingID, ftpID int64, password, path string) error {
	body := map[string]string{}
	if password != "" {
		body["password"] = password
	}
	if path != "" {
		body["path"] = path
	}
	return c.Patch(fmt.Sprintf("/hosting/%d/ftp/%d", hostingID, ftpID), body, nil)
}

// DeleteHostingFTP deletes an FTP account
func (c *Client) DeleteHostingFTP(hostingID, ftpID int64) error {
	return c.Delete(fmt.Sprintf("/hosting/%d/ftp/%d", hostingID, ftpID), nil)
}

// Database operations

// ListHostingDatabases retrieves all databases for a hosting
func (c *Client) ListHostingDatabases(hostingID int64) ([]HostingDatabase, error) {
	var databases []HostingDatabase
	if err := c.Get(fmt.Sprintf("/hosting/%d/database", hostingID), &databases); err != nil {
		return nil, err
	}
	return databases, nil
}

// CreateHostingDatabase creates a new database
func (c *Client) CreateHostingDatabase(hostingID int64, name, dbType, password string) (*HostingDatabase, error) {
	data := url.Values{}
	data.Set("name", name)
	data.Set("type", dbType)
	data.Set("password", password)
	var db HostingDatabase
	if err := c.PostForm(fmt.Sprintf("/hosting/%d/database", hostingID), data, &db); err != nil {
		return nil, err
	}
	return &db, nil
}

// GetHostingDatabase retrieves a specific database
func (c *Client) GetHostingDatabase(hostingID, dbID int64) (*HostingDatabase, error) {
	var db HostingDatabase
	if err := c.Get(fmt.Sprintf("/hosting/%d/database/%d", hostingID, dbID), &db); err != nil {
		return nil, err
	}
	return &db, nil
}

// UpdateHostingDatabase updates a database
func (c *Client) UpdateHostingDatabase(hostingID, dbID int64, password string) error {
	body := map[string]string{"password": password}
	return c.Patch(fmt.Sprintf("/hosting/%d/database/%d", hostingID, dbID), body, nil)
}

// DeleteHostingDatabase deletes a database
func (c *Client) DeleteHostingDatabase(hostingID, dbID int64) error {
	return c.Delete(fmt.Sprintf("/hosting/%d/database/%d", hostingID, dbID), nil)
}

// Email operations

// ListHostingEmails retrieves all email accounts for a hosting
func (c *Client) ListHostingEmails(hostingID int64) ([]HostingEmail, error) {
	var emails []HostingEmail
	if err := c.Get(fmt.Sprintf("/hosting/%d/email", hostingID), &emails); err != nil {
		return nil, err
	}
	return emails, nil
}

// CreateHostingEmail creates a new email account
func (c *Client) CreateHostingEmail(hostingID int64, address, password string, quota int64) (*HostingEmail, error) {
	data := url.Values{}
	data.Set("address", address)
	data.Set("password", password)
	data.Set("quota", fmt.Sprintf("%d", quota))
	var email HostingEmail
	if err := c.PostForm(fmt.Sprintf("/hosting/%d/email", hostingID), data, &email); err != nil {
		return nil, err
	}
	return &email, nil
}

// GetHostingEmail retrieves a specific email account
func (c *Client) GetHostingEmail(hostingID, emailID int64) (*HostingEmail, error) {
	var email HostingEmail
	if err := c.Get(fmt.Sprintf("/hosting/%d/email/%d", hostingID, emailID), &email); err != nil {
		return nil, err
	}
	return &email, nil
}

// UpdateHostingEmail updates an email account
func (c *Client) UpdateHostingEmail(hostingID, emailID int64, password string, quota int64) error {
	body := map[string]interface{}{}
	if password != "" {
		body["password"] = password
	}
	if quota > 0 {
		body["quota"] = quota
	}
	return c.Patch(fmt.Sprintf("/hosting/%d/email/%d", hostingID, emailID), body, nil)
}

// DeleteHostingEmail deletes an email account
func (c *Client) DeleteHostingEmail(hostingID, emailID int64) error {
	return c.Delete(fmt.Sprintf("/hosting/%d/email/%d", hostingID, emailID), nil)
}

// Email Forward operations

// ListHostingEmailForwards retrieves all email forwards for a hosting
func (c *Client) ListHostingEmailForwards(hostingID int64) ([]HostingEmailForward, error) {
	var forwards []HostingEmailForward
	if err := c.Get(fmt.Sprintf("/hosting/%d/email/forward", hostingID), &forwards); err != nil {
		return nil, err
	}
	return forwards, nil
}

// CreateHostingEmailForward creates a new email forward
func (c *Client) CreateHostingEmailForward(hostingID int64, source, destination string) (*HostingEmailForward, error) {
	data := url.Values{}
	data.Set("source", source)
	data.Set("destination", destination)
	var forward HostingEmailForward
	if err := c.PostForm(fmt.Sprintf("/hosting/%d/email/forward", hostingID), data, &forward); err != nil {
		return nil, err
	}
	return &forward, nil
}

// GetHostingEmailForward retrieves a specific email forward
func (c *Client) GetHostingEmailForward(hostingID, forwardID int64) (*HostingEmailForward, error) {
	var forward HostingEmailForward
	if err := c.Get(fmt.Sprintf("/hosting/%d/email/forward/%d", hostingID, forwardID), &forward); err != nil {
		return nil, err
	}
	return &forward, nil
}

// DeleteHostingEmailForward deletes an email forward
func (c *Client) DeleteHostingEmailForward(hostingID, forwardID int64) error {
	return c.Delete(fmt.Sprintf("/hosting/%d/email/forward/%d", hostingID, forwardID), nil)
}

// Domain operations

// ListHostingDomains retrieves all domains linked to a hosting
func (c *Client) ListHostingDomains(hostingID int64) ([]HostingDomain, error) {
	var domains []HostingDomain
	if err := c.Get(fmt.Sprintf("/hosting/%d/domain", hostingID), &domains); err != nil {
		return nil, err
	}
	return domains, nil
}

// LinkHostingDomain links a domain to a hosting
func (c *Client) LinkHostingDomain(hostingID int64, domain, path string, ssl bool) (*HostingDomain, error) {
	data := url.Values{}
	data.Set("domain", domain)
	data.Set("path", path)
	if ssl {
		data.Set("ssl", "true")
	}
	var hd HostingDomain
	if err := c.PostForm(fmt.Sprintf("/hosting/%d/domain", hostingID), data, &hd); err != nil {
		return nil, err
	}
	return &hd, nil
}

// GetHostingDomain retrieves a specific linked domain
func (c *Client) GetHostingDomain(hostingID, domainID int64) (*HostingDomain, error) {
	var domain HostingDomain
	if err := c.Get(fmt.Sprintf("/hosting/%d/domain/%d", hostingID, domainID), &domain); err != nil {
		return nil, err
	}
	return &domain, nil
}

// UpdateHostingDomain updates a linked domain
func (c *Client) UpdateHostingDomain(hostingID, domainID int64, path string, ssl bool) error {
	body := map[string]interface{}{
		"path": path,
		"ssl":  ssl,
	}
	return c.Patch(fmt.Sprintf("/hosting/%d/domain/%d", hostingID, domainID), body, nil)
}

// UnlinkHostingDomain unlinks a domain from a hosting
func (c *Client) UnlinkHostingDomain(hostingID, domainID int64) error {
	return c.Delete(fmt.Sprintf("/hosting/%d/domain/%d", hostingID, domainID), nil)
}

// Subdomain operations

// ListHostingSubdomains retrieves all subdomains for a hosting
func (c *Client) ListHostingSubdomains(hostingID int64) ([]HostingSubdomain, error) {
	var subdomains []HostingSubdomain
	if err := c.Get(fmt.Sprintf("/hosting/%d/subdomain", hostingID), &subdomains); err != nil {
		return nil, err
	}
	return subdomains, nil
}

// CreateHostingSubdomain creates a new subdomain
func (c *Client) CreateHostingSubdomain(hostingID int64, subdomain, path string) (*HostingSubdomain, error) {
	data := url.Values{}
	data.Set("subdomain", subdomain)
	data.Set("path", path)
	var sd HostingSubdomain
	if err := c.PostForm(fmt.Sprintf("/hosting/%d/subdomain", hostingID), data, &sd); err != nil {
		return nil, err
	}
	return &sd, nil
}

// GetHostingSubdomain retrieves a specific subdomain
func (c *Client) GetHostingSubdomain(hostingID, subdomainID int64) (*HostingSubdomain, error) {
	var subdomain HostingSubdomain
	if err := c.Get(fmt.Sprintf("/hosting/%d/subdomain/%d", hostingID, subdomainID), &subdomain); err != nil {
		return nil, err
	}
	return &subdomain, nil
}

// DeleteHostingSubdomain deletes a subdomain
func (c *Client) DeleteHostingSubdomain(hostingID, subdomainID int64) error {
	return c.Delete(fmt.Sprintf("/hosting/%d/subdomain/%d", hostingID, subdomainID), nil)
}

// Scheduled Task operations

// ListHostingTasks retrieves all scheduled tasks for a hosting
func (c *Client) ListHostingTasks(hostingID int64) ([]HostingTask, error) {
	var tasks []HostingTask
	if err := c.Get(fmt.Sprintf("/hosting/%d/task", hostingID), &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

// CreateHostingTask creates a new scheduled task
func (c *Client) CreateHostingTask(hostingID int64, command, schedule string) (*HostingTask, error) {
	data := url.Values{}
	data.Set("command", command)
	data.Set("schedule", schedule)
	var task HostingTask
	if err := c.PostForm(fmt.Sprintf("/hosting/%d/task", hostingID), data, &task); err != nil {
		return nil, err
	}
	return &task, nil
}

// GetHostingTask retrieves a specific scheduled task
func (c *Client) GetHostingTask(hostingID, taskID int64) (*HostingTask, error) {
	var task HostingTask
	if err := c.Get(fmt.Sprintf("/hosting/%d/task/%d", hostingID, taskID), &task); err != nil {
		return nil, err
	}
	return &task, nil
}

// UpdateHostingTask updates a scheduled task
func (c *Client) UpdateHostingTask(hostingID, taskID int64, command, schedule string) error {
	body := map[string]string{}
	if command != "" {
		body["command"] = command
	}
	if schedule != "" {
		body["schedule"] = schedule
	}
	return c.Patch(fmt.Sprintf("/hosting/%d/task/%d", hostingID, taskID), body, nil)
}

// DeleteHostingTask deletes a scheduled task
func (c *Client) DeleteHostingTask(hostingID, taskID int64) error {
	return c.Delete(fmt.Sprintf("/hosting/%d/task/%d", hostingID, taskID), nil)
}
