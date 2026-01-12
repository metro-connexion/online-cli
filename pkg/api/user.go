package api

import "fmt"

// GetUser retrieves current user information
func (c *Client) GetUser() (*User, error) {
	var user User
	if err := c.Get("/user", &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// ListSSHKeys retrieves all SSH keys
func (c *Client) ListSSHKeys() ([]SSHKey, error) {
	var keys []SSHKey
	if err := c.Get("/user/key/ssh", &keys); err != nil {
		return nil, err
	}
	return keys, nil
}

// AddSSHKey adds a new SSH key
func (c *Client) AddSSHKey(description, content string) (*SSHKey, error) {
	body := map[string]string{
		"description": description,
		"content":     content,
	}
	var key SSHKey
	if err := c.Post("/user/key/ssh", body, &key); err != nil {
		return nil, err
	}
	return &key, nil
}

// GetSSHKey retrieves a specific SSH key
func (c *Client) GetSSHKey(keyID int64) (*SSHKey, error) {
	var key SSHKey
	if err := c.Get(fmt.Sprintf("/user/key/ssh/%d", keyID), &key); err != nil {
		return nil, err
	}
	return &key, nil
}

// DeleteSSHKey removes an SSH key
func (c *Client) DeleteSSHKey(keyID int64) error {
	return c.Delete(fmt.Sprintf("/user/key/ssh/%d", keyID), nil)
}
