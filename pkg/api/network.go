package api

import "fmt"

// ListDDoSAlerts retrieves all DDoS alerts
func (c *Client) ListDDoSAlerts() ([]DDoSAlert, error) {
	var alerts []DDoSAlert
	if err := c.Get("/network/ddos", &alerts); err != nil {
		return nil, err
	}
	return alerts, nil
}

// GetDDoSAlert retrieves a specific DDoS alert
func (c *Client) GetDDoSAlert(alertID int64) (*DDoSAlert, error) {
	var alert DDoSAlert
	if err := c.Get(fmt.Sprintf("/network/ddos/info/%d", alertID), &alert); err != nil {
		return nil, err
	}
	return &alert, nil
}
