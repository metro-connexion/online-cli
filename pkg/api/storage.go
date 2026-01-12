package api

import (
	"fmt"
	"net/url"
)

// RPN Rsync operations

// ListStorageRsync retrieves all RPN rsync backups
func (c *Client) ListStorageRsync() ([]StorageRsync, error) {
	var storage []StorageRsync
	if err := c.Get("/storage/rpn/rsync", &storage); err != nil {
		return nil, err
	}
	return storage, nil
}

// EditStorageRsync updates rsync backup properties
func (c *Client) EditStorageRsync(storageID int64, name string) error {
	data := url.Values{}
	data.Set("storage_id", fmt.Sprintf("%d", storageID))
	data.Set("name", name)
	return c.PostForm("/storage/rpn/rsync/edit", data, nil)
}

// RPN SAN operations

// ListStorageSAN retrieves all RPN SAN storage
func (c *Client) ListStorageSAN() ([]StorageSAN, error) {
	var storage []StorageSAN
	if err := c.Get("/storage/rpn/san", &storage); err != nil {
		return nil, err
	}
	return storage, nil
}

// AddServerToSAN allows a server to access RPN SAN
func (c *Client) AddServerToSAN(sanID, serverID int64) error {
	data := url.Values{}
	data.Set("san_id", fmt.Sprintf("%d", sanID))
	data.Set("server_id", fmt.Sprintf("%d", serverID))
	return c.PostForm("/storage/rpn/san/addServer", data, nil)
}

// RemoveServerFromSAN revokes a server's access to RPN SAN
func (c *Client) RemoveServerFromSAN(sanID, serverID int64) error {
	data := url.Values{}
	data.Set("san_id", fmt.Sprintf("%d", sanID))
	data.Set("server_id", fmt.Sprintf("%d", serverID))
	return c.PostForm("/storage/rpn/san/removeServer", data, nil)
}
