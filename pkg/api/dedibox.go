package api

import (
	"fmt"
	"net/url"
)

// ListDediboxPlans retrieves available server plans
func (c *Client) ListDediboxPlans() ([]DediboxPlan, error) {
	var plans []DediboxPlan
	if err := c.Get("/dedibox/plans", &plans); err != nil {
		return nil, err
	}
	return plans, nil
}

// GetDediboxAvailability retrieves datacenter availability for a plan
func (c *Client) GetDediboxAvailability(planID string) ([]DediboxAvailability, error) {
	var availability []DediboxAvailability
	if err := c.Get(fmt.Sprintf("/dedibox/availability/%s", planID), &availability); err != nil {
		return nil, err
	}
	return availability, nil
}

// GetDediboxOptions retrieves available options for a plan
func (c *Client) GetDediboxOptions(planID string) ([]DediboxOption, error) {
	var options []DediboxOption
	if err := c.Get(fmt.Sprintf("/dedibox/options/%s", planID), &options); err != nil {
		return nil, err
	}
	return options, nil
}

// OrderDedibox places an order for a new server
func (c *Client) OrderDedibox(order DediboxOrder) (*OrderStatus, error) {
	data := url.Values{}
	data.Set("plan_id", order.PlanID)
	data.Set("datacenter", order.Datacenter)
	if order.Hostname != "" {
		data.Set("hostname", order.Hostname)
	}
	if order.SSHKeyID > 0 {
		data.Set("ssh_key_id", fmt.Sprintf("%d", order.SSHKeyID))
	}
	for _, opt := range order.Options {
		data.Add("options", opt)
	}

	var status OrderStatus
	if err := c.PostForm("/dedibox/", data, &status); err != nil {
		return nil, err
	}
	return &status, nil
}

// GetDediboxOrderStatus retrieves the status of an order
func (c *Client) GetDediboxOrderStatus(orderID int64) (*OrderStatus, error) {
	var status OrderStatus
	if err := c.Get(fmt.Sprintf("/dedibox/status/%d", orderID), &status); err != nil {
		return nil, err
	}
	return &status, nil
}
