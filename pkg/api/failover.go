package api

import (
	"fmt"
	"net/url"
)

// ListFailoverIPs retrieves all failover IPs
func (c *Client) ListFailoverIPs() ([]FailoverIP, error) {
	var ips []FailoverIP
	if err := c.Get("/server/failover", &ips); err != nil {
		return nil, err
	}
	return ips, nil
}

// GetIPInfo retrieves information about a specific IP
func (c *Client) GetIPInfo(address string) (*FailoverIP, error) {
	var ip FailoverIP
	if err := c.Get(fmt.Sprintf("/server/ip/%s", address), &ip); err != nil {
		return nil, err
	}
	return &ip, nil
}

// EditFailoverIP changes the destination of a failover IP
func (c *Client) EditFailoverIP(source, destination string) error {
	data := url.Values{}
	data.Set("source", source)
	data.Set("destination", destination)
	return c.PostForm("/server/failover/edit", data, nil)
}

// GenerateMAC generates a virtual MAC address for a failover IP
func (c *Client) GenerateMAC(address, macType string) (*FailoverIP, error) {
	data := url.Values{}
	data.Set("address", address)
	data.Set("type", macType) // vmware, xen, kvm
	var ip FailoverIP
	if err := c.PostForm("/server/failover/generateMac", data, &ip); err != nil {
		return nil, err
	}
	return &ip, nil
}

// DuplicateMAC copies a MAC address to another failover IP
func (c *Client) DuplicateMAC(source, destination string) error {
	data := url.Values{}
	data.Set("source", source)
	data.Set("destination", destination)
	return c.PostForm("/server/failover/duplicateMac", data, nil)
}

// DeleteMAC removes the virtual MAC address from a failover IP
func (c *Client) DeleteMAC(address string) error {
	data := url.Values{}
	data.Set("address", address)
	return c.PostForm("/server/failover/deleteMac", data, nil)
}

// TerminateFailoverIP terminates a failover IP
func (c *Client) TerminateFailoverIP(address string) error {
	return c.Delete(fmt.Sprintf("/server/failover/%s", address), nil)
}

// OrderFailoverIP orders a new failover IP
func (c *Client) OrderFailoverIP(serverID int64) (*FailoverIP, error) {
	data := url.Values{}
	data.Set("server_id", fmt.Sprintf("%d", serverID))
	var ip FailoverIP
	if err := c.PostForm("/failover/ip", data, &ip); err != nil {
		return nil, err
	}
	return &ip, nil
}

// GetAvailableFailoverIPs retrieves available failover IPs for ordering
func (c *Client) GetAvailableFailoverIPs() ([]FailoverIP, error) {
	var ips []FailoverIP
	if err := c.Get("/failover/ips", &ips); err != nil {
		return nil, err
	}
	return ips, nil
}

// SetFailoverReverse sets the reverse DNS for a failover IP
func (c *Client) SetFailoverReverse(address, reverse string) error {
	data := url.Values{}
	data.Set("address", address)
	data.Set("reverse", reverse)
	return c.PostForm("/server/failover/reverse", data, nil)
}
