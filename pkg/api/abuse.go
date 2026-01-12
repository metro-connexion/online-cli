package api

import (
	"fmt"
	"net/url"
)

// ListAbuseReports retrieves all abuse reports
func (c *Client) ListAbuseReports() ([]AbuseReport, error) {
	var reports []AbuseReport
	if err := c.Get("/abuse", &reports); err != nil {
		return nil, err
	}
	return reports, nil
}

// GetAbuseReport retrieves a specific abuse report
func (c *Client) GetAbuseReport(alertID int64) (*AbuseReport, error) {
	var report AbuseReport
	if err := c.Get(fmt.Sprintf("/abuse/info/%d", alertID), &report); err != nil {
		return nil, err
	}
	return &report, nil
}

// ReplyToAbuse submits a response to an abuse report
func (c *Client) ReplyToAbuse(alertID int64, message string) error {
	data := url.Values{}
	data.Set("alert_id", fmt.Sprintf("%d", alertID))
	data.Set("message", message)
	return c.PostForm("/abuse/reply", data, nil)
}
