package api

import (
	"fmt"
	"net/url"
)

// RPN v1 operations

// ListRPNGroups retrieves all RPN v1 groups
func (c *Client) ListRPNGroups() ([]RPNGroup, error) {
	var groups []RPNGroup
	if err := c.Get("/rpn/group", &groups); err != nil {
		return nil, err
	}
	return groups, nil
}

// CreateRPNGroup creates a new RPN v1 group
func (c *Client) CreateRPNGroup(name string, serverIDs []int64) (*RPNGroup, error) {
	data := url.Values{}
	data.Set("name", name)
	for _, id := range serverIDs {
		data.Add("server_ids", fmt.Sprintf("%d", id))
	}
	var group RPNGroup
	if err := c.PostForm("/rpn/group", data, &group); err != nil {
		return nil, err
	}
	return &group, nil
}

// GetRPNGroup retrieves a specific RPN v1 group
func (c *Client) GetRPNGroup(groupID int64) (*RPNGroup, error) {
	var group RPNGroup
	if err := c.Get(fmt.Sprintf("/rpn/group/%d", groupID), &group); err != nil {
		return nil, err
	}
	return &group, nil
}

// AddServersToRPNGroup adds servers to an RPN v1 group
func (c *Client) AddServersToRPNGroup(groupID int64, serverIDs []int64) error {
	data := url.Values{}
	data.Set("group_id", fmt.Sprintf("%d", groupID))
	for _, id := range serverIDs {
		data.Add("server_ids", fmt.Sprintf("%d", id))
	}
	return c.PostForm("/rpn/group/addServers", data, nil)
}

// RemoveServersFromRPNGroup removes servers from an RPN v1 group
func (c *Client) RemoveServersFromRPNGroup(groupID int64, serverIDs []int64) error {
	data := url.Values{}
	data.Set("group_id", fmt.Sprintf("%d", groupID))
	for _, id := range serverIDs {
		data.Add("server_ids", fmt.Sprintf("%d", id))
	}
	return c.PostForm("/rpn/group/removeServers", data, nil)
}

// RPN v2 operations

// ListRPNv2Groups retrieves all RPN v2 groups
func (c *Client) ListRPNv2Groups() ([]RPNv2Group, error) {
	var groups []RPNv2Group
	if err := c.Get("/rpn/v2", &groups); err != nil {
		return nil, err
	}
	return groups, nil
}

// CreateRPNv2Group creates a new RPN v2 group
func (c *Client) CreateRPNv2Group(name, description string) (*RPNv2Group, error) {
	body := map[string]string{
		"name":        name,
		"description": description,
	}
	var group RPNv2Group
	if err := c.Post("/rpn/v2", body, &group); err != nil {
		return nil, err
	}
	return &group, nil
}

// GetRPNv2Group retrieves a specific RPN v2 group
func (c *Client) GetRPNv2Group(groupID int64) (*RPNv2Group, error) {
	var group RPNv2Group
	if err := c.Get(fmt.Sprintf("/rpn/v2/%d", groupID), &group); err != nil {
		return nil, err
	}
	return &group, nil
}

// DeleteRPNv2Group deletes an RPN v2 group
func (c *Client) DeleteRPNv2Group(groupID int64) error {
	return c.Delete(fmt.Sprintf("/rpn/v2/%d", groupID), nil)
}

// AddRPNv2Member adds a server to an RPN v2 group
func (c *Client) AddRPNv2Member(groupID, serverID int64, vlanID int) (*RPNv2Member, error) {
	body := map[string]interface{}{
		"server_id": serverID,
		"vlan_id":   vlanID,
	}
	var member RPNv2Member
	if err := c.Post(fmt.Sprintf("/rpn/v2/%d/addMember", groupID), body, &member); err != nil {
		return nil, err
	}
	return &member, nil
}

// RemoveRPNv2Member removes a server from an RPN v2 group
func (c *Client) RemoveRPNv2Member(groupID, memberID int64) error {
	return c.Delete(fmt.Sprintf("/rpn/v2/%d/removeMember", groupID), map[string]int64{"member_id": memberID})
}

// EnableRPNv2Compatibility enables v1/v2 compatibility mode
func (c *Client) EnableRPNv2Compatibility(groupID int64) error {
	return c.Post(fmt.Sprintf("/rpn/v2/%d/compatiblity", groupID), nil, nil)
}

// DisableRPNv2Compatibility disables v1/v2 compatibility mode
func (c *Client) DisableRPNv2Compatibility(groupID int64) error {
	return c.Delete(fmt.Sprintf("/rpn/v2/%d/compatiblity", groupID), nil)
}

// EditRPNv2MemberVlan modifies the VLAN ID for a member
func (c *Client) EditRPNv2MemberVlan(groupID, memberID int64, vlanID int) error {
	body := map[string]int{"vlan_id": vlanID}
	return c.Patch(fmt.Sprintf("/rpn/v2/%d/editVlanMember/%d", groupID, memberID), body, nil)
}
