package api

import (
	"fmt"
	"net/url"
	"time"
)

// ListServers retrieves all servers
func (c *Client) ListServers() ([]ServerLink, error) {
	var servers []ServerLink
	if err := c.Get("/server", &servers); err != nil {
		return nil, err
	}
	return servers, nil
}

// GetServer retrieves a specific server
func (c *Client) GetServer(serverID int64) (*Server, error) {
	var server Server
	if err := c.Get(fmt.Sprintf("/server/%d", serverID), &server); err != nil {
		return nil, err
	}
	return &server, nil
}

// UpdateServerHostname updates the server hostname
func (c *Client) UpdateServerHostname(serverID int64, hostname string) error {
	body := map[string]string{
		"hostname": hostname,
	}
	return c.Put(fmt.Sprintf("/server/%d", serverID), body, nil)
}

// powerForm builds the optional reason/email form shared by reboot and shutdown
func powerForm(reason, email string) url.Values {
	data := url.Values{}
	if reason != "" {
		data.Set("reason", reason)
	}
	if email != "" {
		data.Set("email", email)
	}
	return data
}

// RebootServer reboots a server
func (c *Client) RebootServer(serverID int64, reason, email string) error {
	return c.PostForm(fmt.Sprintf("/server/reboot/%d", serverID), powerForm(reason, email), nil)
}

// ShutdownServer performs a graceful shutdown
func (c *Client) ShutdownServer(serverID int64, reason, email string) error {
	return c.PostForm(fmt.Sprintf("/server/shutdown/%d", serverID), powerForm(reason, email), nil)
}

// BootNormal boots server in normal mode
func (c *Client) BootNormal(serverID int64) error {
	return c.Post(fmt.Sprintf("/server/boot/normal/%d", serverID), nil, nil)
}

// BootRescue boots server in rescue mode
func (c *Client) BootRescue(serverID int64, image string, staffAccess bool) error {
	data := url.Values{}
	data.Set("image", image)
	if staffAccess {
		data.Set("staff_access", "true")
	}
	return c.PostForm(fmt.Sprintf("/server/boot/rescue/%d", serverID), data, nil)
}

// GetRescueImages retrieves available rescue images
func (c *Client) GetRescueImages(serverID int64) ([]RescueImage, error) {
	var images []RescueImage
	if err := c.Get(fmt.Sprintf("/server/rescue_images/%d", serverID), &images); err != nil {
		return nil, err
	}
	return images, nil
}

// GetBackupInfo retrieves FTP backup information
func (c *Client) GetBackupInfo(serverID int64) (*BackupInfo, error) {
	var backup BackupInfo
	if err := c.Get(fmt.Sprintf("/server/backup/%d", serverID), &backup); err != nil {
		return nil, err
	}
	return &backup, nil
}

// GetBMCSession retrieves BMC session information
func (c *Client) GetBMCSession(serverID int64) (*BMCSession, error) {
	var session BMCSession
	if err := c.Get(fmt.Sprintf("/server/bmc/session/%d", serverID), &session); err != nil {
		return nil, err
	}
	return &session, nil
}

// CreateBMCSession creates a new BMC session. The POST only returns a session
// key; the URL and credentials appear on GET once the session is ready, so
// poll until then.
func (c *Client) CreateBMCSession(serverID int64, ip string) (*BMCSession, error) {
	data := url.Values{}
	data.Set("ip", ip)
	if err := c.PostForm(fmt.Sprintf("/server/bmc/session/%d", serverID), data, nil); err != nil {
		return nil, err
	}
	for i := 0; i < 30; i++ {
		session, err := c.GetBMCSession(serverID)
		if err != nil {
			return nil, err
		}
		if session.URL != "" {
			return session, nil
		}
		time.Sleep(2 * time.Second)
	}
	return nil, fmt.Errorf("BMC session not ready after 60s, retry with 'server bmc get'")
}

// CloseBMCSession closes a BMC session
func (c *Client) CloseBMCSession(serverID int64) error {
	return c.Delete(fmt.Sprintf("/server/bmc/session/%d", serverID), nil)
}

// GetOperatingSystems retrieves available operating systems for installation
func (c *Client) GetOperatingSystems(serverID int64) ([]OperatingSystem, error) {
	var os []OperatingSystem
	if err := c.Get(fmt.Sprintf("/server/operatingSystems/%d", serverID), &os); err != nil {
		return nil, err
	}
	return os, nil
}

// InstallServer initiates OS installation
func (c *Client) InstallServer(serverID int64, install Installation) error {
	return c.Post(fmt.Sprintf("/server/install/%d", serverID), install, nil)
}

// TerminateServer terminates a server
func (c *Client) TerminateServer(serverID int64, keepOptions bool) error {
	path := fmt.Sprintf("/server/%d", serverID)
	if keepOptions {
		path += "?keep_options=true"
	}
	return c.Delete(path, nil)
}

// EnableIPv6 enables IPv6 on a server
func (c *Client) EnableIPv6(serverID int64) error {
	return c.Post(fmt.Sprintf("/server/%d/ipv6/enable", serverID), nil, nil)
}

// EnableHardwareWatch enables HardwareWatch monitoring on a server
func (c *Client) EnableHardwareWatch(serverID int64) error {
	return c.Post(fmt.Sprintf("/server/hardwareWatch/enable/%d", serverID), nil, nil)
}

// DisableHardwareWatch disables HardwareWatch monitoring on a server
func (c *Client) DisableHardwareWatch(serverID int64) error {
	return c.Post(fmt.Sprintf("/server/hardwareWatch/disable/%d", serverID), nil, nil)
}

// GetServerProduct retrieves product information for a server
func (c *Client) GetServerProduct(serverID int64) (*ServerProduct, error) {
	var product ServerProduct
	if err := c.Get(fmt.Sprintf("/server/product/%d", serverID), &product); err != nil {
		return nil, err
	}
	return &product, nil
}

// GetDiskInfo retrieves detailed disk information
func (c *Client) GetDiskInfo(diskID int64) (*DiskInfo, error) {
	var disk DiskInfo
	if err := c.Get(fmt.Sprintf("/server/hardware/disk/%d", diskID), &disk); err != nil {
		return nil, err
	}
	return &disk, nil
}

// GetRAIDController retrieves RAID controller information
func (c *Client) GetRAIDController(controllerID int64) (*RAIDController, error) {
	var controller RAIDController
	if err := c.Get(fmt.Sprintf("/server/hardware/raidController/%d", controllerID), &controller); err != nil {
		return nil, err
	}
	return &controller, nil
}

// EditBackup updates backup properties
func (c *Client) EditBackup(serverID int64, acl []ACL) error {
	body := map[string]interface{}{
		"server_id": serverID,
		"acl":       acl,
	}
	return c.Post("/server/backup/edit", body, nil)
}
