package api

import (
	"fmt"
	"net/url"
)

// ListDomains retrieves all domains
func (c *Client) ListDomains() ([]Domain, error) {
	var domains []Domain
	if err := c.Get("/domain", &domains); err != nil {
		return nil, err
	}
	return domains, nil
}

// GetDomain retrieves a specific domain
func (c *Client) GetDomain(domainName string) (*Domain, error) {
	var domain Domain
	if err := c.Get(fmt.Sprintf("/domain/%s", domainName), &domain); err != nil {
		return nil, err
	}
	return &domain, nil
}

// ListDomainVersions retrieves all versions of a domain's DNS zone
func (c *Client) ListDomainVersions(domainName string) ([]DomainVersion, error) {
	var versions []DomainVersion
	if err := c.Get(fmt.Sprintf("/domain/%s/version", domainName), &versions); err != nil {
		return nil, err
	}
	return versions, nil
}

// CreateDomainVersion creates a new DNS zone version
func (c *Client) CreateDomainVersion(domainName, name string) (*DomainVersion, error) {
	data := url.Values{}
	data.Set("name", name)
	if err := c.PostForm(fmt.Sprintf("/domain/%s/version", domainName), data, nil); err != nil {
		return nil, err
	}

	// API returns 201 with no body, verify by listing versions
	versions, err := c.ListDomainVersions(domainName)
	if err != nil {
		return nil, fmt.Errorf("version created but failed to verify: %w", err)
	}

	// Find the created version by name
	for i := range versions {
		if versions[i].Name == name {
			return &versions[i], nil
		}
	}

	return nil, fmt.Errorf("version created but not found in listing")
}

// GetDomainVersion retrieves a specific version
func (c *Client) GetDomainVersion(domainName string, versionID string) (*DomainVersion, error) {
	var version DomainVersion
	if err := c.Get(fmt.Sprintf("/domain/%s/version/%s", domainName, versionID), &version); err != nil {
		return nil, err
	}
	return &version, nil
}

// EnableDomainVersion activates a DNS zone version
func (c *Client) EnableDomainVersion(domainName string, versionID string) error {
	return c.Patch(fmt.Sprintf("/domain/%s/version/%s/enable", domainName, versionID), nil, nil)
}

// DeleteDomainVersion deletes a DNS zone version
func (c *Client) DeleteDomainVersion(domainName string, versionID string) error {
	return c.Delete(fmt.Sprintf("/domain/%s/version/%s", domainName, versionID), nil)
}

// GetZoneRecords retrieves DNS records for a specific version
func (c *Client) GetZoneRecords(domainName string, versionID string) ([]DNSRecord, error) {
	var records []DNSRecord
	if err := c.Get(fmt.Sprintf("/domain/%s/version/%s/zone", domainName, versionID), &records); err != nil {
		return nil, err
	}
	return records, nil
}

// GetActiveZoneRecords retrieves DNS records for the active version
func (c *Client) GetActiveZoneRecords(domainName string) ([]DNSRecord, error) {
	var records []DNSRecord
	if err := c.Get(fmt.Sprintf("/domain/%s/zone", domainName), &records); err != nil {
		return nil, err
	}
	return records, nil
}

// CreateZoneRecord adds a new DNS record to a version
func (c *Client) CreateZoneRecord(domainName string, versionID string, record DNSRecord) (*DNSRecord, error) {
	data := url.Values{}
	data.Set("name", record.Name)
	data.Set("type", record.Type)
	data.Set("data", record.Data)
	data.Set("ttl", fmt.Sprintf("%d", record.TTL))
	data.Set("priority", fmt.Sprintf("%d", record.Priority))

	if err := c.PostForm(fmt.Sprintf("/domain/%s/version/%s/zone", domainName, versionID), data, nil); err != nil {
		return nil, err
	}

	// API returns 201 with no body, verify by listing records
	records, err := c.GetZoneRecords(domainName, versionID)
	if err != nil {
		return nil, fmt.Errorf("record created but failed to verify: %w", err)
	}

	// Find the created record by matching name, type, and data
	for i := range records {
		if records[i].Name == record.Name &&
			records[i].Type == record.Type &&
			records[i].Data == record.Data {
			return &records[i], nil
		}
	}

	return nil, fmt.Errorf("record created but not found in zone listing")
}

// PatchActiveZone applies a batch of record operations to the active zone
// Note: The API returns 201 with no body on success
func (c *Client) PatchActiveZone(domainName string, operations []DNSRecordOperation) error {
	return c.Patch(fmt.Sprintf("/domain/%s/version/active", domainName), operations, nil)
}

// CreateActiveZoneRecord adds a new DNS record to the active zone
func (c *Client) CreateActiveZoneRecord(domainName string, record DNSRecord) (*DNSRecord, error) {
	op := DNSRecordOperation{
		ChangeType: RecordChangeAdd,
		Name:       record.Name,
		Type:       record.Type,
		Records: []DNSRecordData{
			{
				Name:     record.Name,
				Type:     record.Type,
				TTL:      record.TTL,
				Data:     record.Data,
				Priority: record.Priority,
			},
		},
	}

	if err := c.PatchActiveZone(domainName, []DNSRecordOperation{op}); err != nil {
		return nil, err
	}

	// Verify creation by listing records and finding the new one
	records, err := c.GetActiveZoneRecords(domainName)
	if err != nil {
		return nil, fmt.Errorf("record created but failed to verify: %w", err)
	}

	// Find the created record by matching name, type, and data
	for i := range records {
		if records[i].Name == record.Name &&
			records[i].Type == record.Type &&
			records[i].Data == record.Data {
			return &records[i], nil
		}
	}

	return nil, fmt.Errorf("record created but not found in zone listing")
}

// UpdateZoneRecord updates an existing DNS record in the active zone
func (c *Client) UpdateZoneRecord(domainName string, recordID int64, record DNSRecord) (*DNSRecord, error) {
	// First, fetch the existing record to get its name and type
	records, err := c.GetActiveZoneRecords(domainName)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch records: %w", err)
	}

	var existing *DNSRecord
	for i := range records {
		if records[i].ID == recordID {
			existing = &records[i]
			break
		}
	}
	if existing == nil {
		return nil, fmt.Errorf("record %d not found", recordID)
	}

	op := DNSRecordOperation{
		ChangeType: RecordChangeReplace,
		Name:       existing.Name,
		Type:       existing.Type,
		Records: []DNSRecordData{
			{
				ID:       recordID,
				Name:     record.Name,
				Type:     record.Type,
				TTL:      record.TTL,
				Data:     record.Data,
				Priority: record.Priority,
			},
		},
	}

	if err := c.PatchActiveZone(domainName, []DNSRecordOperation{op}); err != nil {
		return nil, err
	}

	// Verify update by fetching the record again
	records, err = c.GetActiveZoneRecords(domainName)
	if err != nil {
		return nil, fmt.Errorf("record updated but failed to verify: %w", err)
	}

	for i := range records {
		if records[i].ID == recordID {
			return &records[i], nil
		}
	}

	return nil, fmt.Errorf("record updated but not found in zone listing")
}

// DeleteZoneRecord deletes a DNS record from the active zone
func (c *Client) DeleteZoneRecord(domainName string, recordID int64) error {
	// First, fetch the record to get its name and type (required by the API)
	records, err := c.GetActiveZoneRecords(domainName)
	if err != nil {
		return fmt.Errorf("failed to fetch records: %w", err)
	}

	var record *DNSRecord
	for i := range records {
		if records[i].ID == recordID {
			record = &records[i]
			break
		}
	}
	if record == nil {
		return fmt.Errorf("record %d not found", recordID)
	}

	op := DNSRecordOperation{
		ChangeType: RecordChangeDelete,
		Name:       record.Name,
		Type:       record.Type,
		Records: []DNSRecordData{
			{
				ID: recordID,
			},
		},
	}

	if err := c.PatchActiveZone(domainName, []DNSRecordOperation{op}); err != nil {
		return err
	}

	// Verify deletion by checking the record is gone
	records, err = c.GetActiveZoneRecords(domainName)
	if err != nil {
		return fmt.Errorf("delete sent but failed to verify: %w", err)
	}

	for i := range records {
		if records[i].ID == recordID {
			return fmt.Errorf("record %d still exists after deletion", recordID)
		}
	}

	return nil
}

// EditActiveZone edits the entire active zone (legacy - use PatchActiveZone for granular control)
func (c *Client) EditActiveZone(domainName string, records []DNSRecord) error {
	return c.Patch(fmt.Sprintf("/domain/%s/version/active", domainName), records, nil)
}

// ListSecondaryDNS lists all secondary DNS entries
func (c *Client) ListSecondaryDNS() ([]SecondaryDNS, error) {
	var entries []SecondaryDNS
	if err := c.Get("/network/secondaryDns", &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

// AddSecondaryDNS adds a secondary DNS entry
func (c *Client) AddSecondaryDNS(domain, ip string) (*SecondaryDNS, error) {
	data := url.Values{}
	data.Set("domain", domain)
	data.Set("ip", ip)

	var entry SecondaryDNS
	if err := c.PostForm("/network/secondaryDns", data, &entry); err != nil {
		return nil, err
	}
	return &entry, nil
}

// DeleteSecondaryDNS removes a secondary DNS entry
func (c *Client) DeleteSecondaryDNS(domain string) error {
	return c.Delete(fmt.Sprintf("/network/secondaryDns/%s", domain), nil)
}

// GetActiveZone retrieves the active zone for a domain
func (c *Client) GetActiveZone(domainName string) ([]DNSRecord, error) {
	var records []DNSRecord
	if err := c.Get(fmt.Sprintf("/domain/%s/zone", domainName), &records); err != nil {
		return nil, err
	}
	return records, nil
}

// EditVersionMetadata edits a zone version's metadata
func (c *Client) EditVersionMetadata(domainName string, versionID string, name string) error {
	data := url.Values{}
	data.Set("name", name)
	return c.PatchForm(fmt.Sprintf("/domain/%s/version/%s", domainName, versionID), data, nil)
}

// GetZoneRecord retrieves a specific DNS record from a version
func (c *Client) GetZoneRecord(domainName string, versionID string, recordID int64) (*DNSRecord, error) {
	var record DNSRecord
	if err := c.Get(fmt.Sprintf("/domain/%s/version/%s/zone/%d", domainName, versionID, recordID), &record); err != nil {
		return nil, err
	}
	return &record, nil
}

// EditZoneRecord edits a DNS record in a specific version
func (c *Client) EditZoneRecord(domainName string, versionID string, recordID int64, record DNSRecord) (*DNSRecord, error) {
	data := url.Values{}
	data.Set("name", record.Name)
	data.Set("type", record.Type)
	data.Set("data", record.Data)
	data.Set("ttl", fmt.Sprintf("%d", record.TTL))
	data.Set("priority", fmt.Sprintf("%d", record.Priority))

	if err := c.PatchForm(fmt.Sprintf("/domain/%s/version/%s/zone/%d", domainName, versionID, recordID), data, nil); err != nil {
		return nil, err
	}

	// API returns 201 with no body, verify by fetching the record
	return c.GetZoneRecord(domainName, versionID, recordID)
}

// DeleteZoneRecordFromVersion deletes a DNS record from a specific version
func (c *Client) DeleteZoneRecordFromVersion(domainName string, versionID string, recordID int64) error {
	return c.Delete(fmt.Sprintf("/domain/%s/version/%s/zone/%d", domainName, versionID, recordID), nil)
}

// ImportBindZone imports a BIND zone file to a version
func (c *Client) ImportBindZone(domainName string, versionID string, zoneContent string) error {
	body := map[string]string{"zone": zoneContent}
	return c.Put(fmt.Sprintf("/domain/%s/version/%s/zone_from_bind", domainName, versionID), body, nil)
}

// ReplaceActiveVersion replaces the entire active zone
func (c *Client) ReplaceActiveVersion(domainName string, records []DNSRecord) error {
	return c.Put(fmt.Sprintf("/domain/%s/version/active", domainName), records, nil)
}

// ResetActiveVersion resets the active zone to default
func (c *Client) ResetActiveVersion(domainName string) error {
	return c.Delete(fmt.Sprintf("/domain/%s/version/active", domainName), nil)
}
