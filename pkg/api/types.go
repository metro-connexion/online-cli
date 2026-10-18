package api

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// User represents user account information
type User struct {
	ID        int64  `json:"id"`
	Login     string `json:"login"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Company   string `json:"company,omitempty"`
}

// Server represents a server
type Server struct {
	ID                  int64    `json:"id"`
	Hostname            string   `json:"hostname"`
	Offer               string   `json:"offer"`
	OS                  ServerOS `json:"os"`
	Power               string   `json:"power"` // ON, OFF
	BootMode            string   `json:"boot_mode"`
	LastReboot          string   `json:"last_reboot,omitempty"`
	InstallStatus       string   `json:"install_status"`
	AntiDDoS            bool     `json:"anti_ddos"`
	HardwareWatch       bool     `json:"hardware_watch"`
	ProactiveMonitoring bool     `json:"proactive_monitoring"`
	Support             string   `json:"support,omitempty"`
	Abuse               string   `json:"abuse,omitempty"`
	IP                  []IP     `json:"ip,omitempty"`
	Contacts            Contacts `json:"contacts,omitempty"`
	Disks               []Ref    `json:"disks,omitempty"`
	Location            Location `json:"location,omitempty"`
}

// ServerOS represents the installed operating system
type ServerOS struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// Ref is an API reference to another resource (e.g. a disk)
type Ref struct {
	Ref string `json:"$ref"`
}

// ServerLink represents a link to a server in list responses
type ServerLink struct {
	ID   int64  `json:"id"`
	Link string `json:"link"`
}

// UnmarshalJSON accepts either a bare URI string ("/api/v1/server/4242"),
// which is what the API actually returns, or an object with id/link fields.
func (s *ServerLink) UnmarshalJSON(b []byte) error {
	var uri string
	if err := json.Unmarshal(b, &uri); err == nil {
		s.Link = uri
		id, err := strconv.ParseInt(uri[strings.LastIndex(uri, "/")+1:], 10, 64)
		if err != nil {
			return err
		}
		s.ID = id
		return nil
	}
	type plain ServerLink
	return json.Unmarshal(b, (*plain)(s))
}

// IP represents an IP address
type IP struct {
	Address     string `json:"address"`
	Type        string `json:"type"` // public, private, failover
	Reverse     string `json:"reverse,omitempty"`
	MAC         string `json:"mac,omitempty"`
	Switch      string `json:"switch,omitempty"`
	SwitchPort  string `json:"switch_port_state,omitempty"`
	Destination string `json:"destination,omitempty"`
}

// Contacts represents server contacts
type Contacts struct {
	Owner string `json:"owner"`
	Tech  string `json:"tech"`
}

// Disk represents a disk
type Disk struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Capacity int64  `json:"capacity"`
	Type     string `json:"type"`
}

// Location represents server physical location
type Location struct {
	Datacenter string `json:"datacenter"`
	Room       string `json:"room"`
	Rack       string `json:"rack"`
	Block      string `json:"block"`
	Position   int    `json:"position"`
}

// FailoverIP represents a failover IP address
type FailoverIP struct {
	Address      string   `json:"address"`
	Type         string   `json:"type"`
	Reverse      string   `json:"reverse,omitempty"`
	MAC          string   `json:"mac,omitempty"`
	Destination  string   `json:"destination,omitempty"`
	ServerID     int64    `json:"server_id,omitempty"`
	ServerName   string   `json:"server_name,omitempty"`
	Status       string   `json:"status,omitempty"`
	Datacenter   string   `json:"datacenter,omitempty"`
	Destinations []string `json:"destinations,omitempty"` // Available destinations
}

// FailoverEditRequest represents a request to edit failover IP routing
type FailoverEditRequest struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
}

// MACGenerateRequest represents a request to generate a virtual MAC
type MACGenerateRequest struct {
	Address string `json:"address"`
	Type    string `json:"type"` // vmware, xen, kvm
}

// Domain represents a domain
type Domain struct {
	Name           string    `json:"name"`
	DNSSec         bool      `json:"dnssec"`
	Status         string    `json:"status"`
	ActiveVersion  int64     `json:"active_version,omitempty"`
	CreatedAt      time.Time `json:"created_at,omitempty"`
	ExpirationDate time.Time `json:"expiration_date,omitempty"`
}

// DomainVersion represents a DNS zone version
type DomainVersion struct {
	UUIDRef      string    `json:"uuid_ref"`
	Name         string    `json:"name"`
	Active       bool      `json:"active"`
	CreationDate time.Time `json:"creation_date,omitempty"`
}

// DNSRecord represents a DNS resource record
type DNSRecord struct {
	ID       int64  `json:"id,omitempty"`
	Name     string `json:"name"`               // subdomain or @ for root
	Type     string `json:"type"`               // A, AAAA, CNAME, MX, TXT, NS, SRV, etc.
	TTL      int    `json:"ttl"`                // Time to live in seconds
	Data     string `json:"data"`               // Record value
	Priority int    `json:"priority,omitempty"` // For MX and SRV records
	Aux      int    `json:"aux,omitempty"`      // Additional data (e.g., MX priority)
}

// RecordChangeType represents the type of change for a DNS record operation
type RecordChangeType string

const (
	// RecordChangeAdd adds a new record
	RecordChangeAdd RecordChangeType = "ADD"
	// RecordChangeReplace replaces an existing record
	RecordChangeReplace RecordChangeType = "REPLACE"
	// RecordChangeDelete deletes an existing record
	RecordChangeDelete RecordChangeType = "DELETE"
)

// DNSRecordData represents the actual record data within an operation
type DNSRecordData struct {
	ID       int64  `json:"id,omitempty"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	TTL      int    `json:"ttl"`
	Data     string `json:"data"`
	Priority int    `json:"priority,omitempty"`
}

// DNSRecordOperation represents a single DNS record operation for batch updates
type DNSRecordOperation struct {
	ChangeType RecordChangeType `json:"changeType"`
	Name       string           `json:"name"`    // RR name (e.g., "api", "@", "*")
	Type       string           `json:"type"`    // Record type (A, AAAA, CNAME, etc.)
	Records    []DNSRecordData  `json:"records"` // The actual record data
}

// DNSZone represents a full DNS zone
type DNSZone struct {
	Domain  string      `json:"domain"`
	Version int64       `json:"version"`
	Records []DNSRecord `json:"records"`
}

// SSHKey represents an SSH public key
type SSHKey struct {
	ID          int64  `json:"id"`
	Description string `json:"description"`
	Fingerprint string `json:"fingerprint"`
	Content     string `json:"content,omitempty"`
}

// BackupInfo represents FTP backup information
type BackupInfo struct {
	Login    string `json:"login"`
	Password string `json:"password,omitempty"`
	Server   string `json:"server"`
	ACL      []ACL  `json:"acl,omitempty"`
	Quota    int64  `json:"quota"`
	Usage    int64  `json:"usage"`
}

// ACL represents an access control entry
type ACL struct {
	IP   string `json:"ip"`
	Type string `json:"type"`
}

// BMCSession represents a BMC/IPMI session
type BMCSession struct {
	Status     string `json:"status,omitempty"`
	URL        string `json:"url"`
	Login      string `json:"login"`
	Password   string `json:"password"`
	Expiration string `json:"expiration,omitempty"`
}

// RescueImage represents a rescue boot image
type RescueImage struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// UnmarshalJSON accepts either a bare image identifier string, which is what
// the API actually returns, or an object with id/name fields.
func (r *RescueImage) UnmarshalJSON(b []byte) error {
	var id string
	if err := json.Unmarshal(b, &id); err == nil {
		r.ID, r.Name = id, id
		return nil
	}
	type plain RescueImage
	return json.Unmarshal(b, (*plain)(r))
}

// OperatingSystem represents an available OS for installation
type OperatingSystem struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Family  string `json:"family"`
	Version string `json:"version"`
	Arch    string `json:"arch"`
}

// Installation represents an installation request
type Installation struct {
	OSID     int64  `json:"os_id"`
	Hostname string `json:"hostname"`
	SSHKeyID int64  `json:"ssh_key_id,omitempty"`
}

// DDoSAlert represents a DDoS alert
type DDoSAlert struct {
	ID        int64     `json:"id"`
	StartedAt time.Time `json:"started_at"`
	EndedAt   time.Time `json:"ended_at,omitempty"`
	Target    string    `json:"target"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
}

// AbuseReport represents an abuse report
type AbuseReport struct {
	ID       int64     `json:"id"`
	Date     time.Time `json:"date"`
	Sender   string    `json:"sender"`
	Subject  string    `json:"subject"`
	Status   string    `json:"status"`
	Service  string    `json:"service"`
	ServerID int64     `json:"server_id,omitempty"`
}

// RPNGroup represents an RPN group
type RPNGroup struct {
	ID      int64   `json:"id"`
	Name    string  `json:"name"`
	Type    string  `json:"type"` // v1 or v2
	Members []int64 `json:"members,omitempty"`
}

// SecondaryDNS represents a secondary DNS entry
type SecondaryDNS struct {
	Domain string `json:"domain"`
	IP     string `json:"ip"`
	Status string `json:"status"`
}

// OrderStatus represents the status of a server order
type OrderStatus struct {
	ID          int64     `json:"id"`
	Status      string    `json:"status"`
	Progress    int       `json:"progress"`
	ServerID    int64     `json:"server_id,omitempty"`
	OrderedAt   time.Time `json:"ordered_at"`
	DeliveredAt time.Time `json:"delivered_at,omitempty"`
}

// ServerPlan represents an available server plan
type ServerPlan struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CPU         string `json:"cpu"`
	RAM         string `json:"ram"`
	Storage     string `json:"storage"`
	Bandwidth   string `json:"bandwidth"`
	Price       Price  `json:"price"`
}

// Price represents pricing information
type Price struct {
	Monthly  float64 `json:"monthly"`
	Setup    float64 `json:"setup"`
	Currency string  `json:"currency"`
}

// ServerProduct represents server product information
type ServerProduct struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// DiskInfo represents detailed disk information
type DiskInfo struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Capacity int64  `json:"capacity"`
	Type     string `json:"type"`
	Model    string `json:"model,omitempty"`
	Serial   string `json:"serial,omitempty"`
	Firmware string `json:"firmware,omitempty"`
	Smart    string `json:"smart,omitempty"`
	ServerID int64  `json:"server_id,omitempty"`
}

// RAIDController represents RAID controller information
type RAIDController struct {
	ID       int64  `json:"id"`
	Model    string `json:"model"`
	Firmware string `json:"firmware,omitempty"`
	ServerID int64  `json:"server_id,omitempty"`
}

// RPNv2Group represents an RPN v2 group
type RPNv2Group struct {
	ID            int64         `json:"id"`
	Name          string        `json:"name"`
	Description   string        `json:"description,omitempty"`
	Members       []RPNv2Member `json:"members,omitempty"`
	Compatibility bool          `json:"compatibility,omitempty"`
}

// RPNv2Member represents a member of an RPN v2 group
type RPNv2Member struct {
	ID       int64  `json:"id"`
	ServerID int64  `json:"server_id"`
	VlanID   int    `json:"vlan_id,omitempty"`
	Speed    int    `json:"speed,omitempty"`
	Status   string `json:"status,omitempty"`
}

// StorageRsync represents RPN rsync backup storage
type StorageRsync struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Server string `json:"server"`
	Login  string `json:"login"`
	Quota  int64  `json:"quota"`
	Usage  int64  `json:"usage"`
	Status string `json:"status"`
}

// StorageSAN represents RPN SAN storage
type StorageSAN struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Datacenter string  `json:"datacenter"`
	Capacity   int64   `json:"capacity"`
	Usage      int64   `json:"usage"`
	Servers    []int64 `json:"servers,omitempty"`
	Status     string  `json:"status"`
}

// Hosting represents a web hosting service
type Hosting struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Offer     string    `json:"offer"`
	Status    string    `json:"status"`
	Quota     int64     `json:"quota"`
	Usage     int64     `json:"usage"`
	Domains   []string  `json:"domains,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

// HostingFTP represents an FTP account on a hosting
type HostingFTP struct {
	ID     int64  `json:"id"`
	Login  string `json:"login"`
	Path   string `json:"path"`
	Status string `json:"status"`
}

// HostingDatabase represents a database on a hosting
type HostingDatabase struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Type   string `json:"type"` // mysql, postgresql
	Server string `json:"server"`
	User   string `json:"user"`
	Status string `json:"status"`
}

// HostingEmail represents an email account on a hosting
type HostingEmail struct {
	ID      int64  `json:"id"`
	Address string `json:"address"`
	Quota   int64  `json:"quota"`
	Usage   int64  `json:"usage"`
	Status  string `json:"status"`
}

// HostingEmailForward represents an email forward
type HostingEmailForward struct {
	ID          int64  `json:"id"`
	Source      string `json:"source"`
	Destination string `json:"destination"`
}

// HostingDomain represents a domain linked to a hosting
type HostingDomain struct {
	ID     int64  `json:"id"`
	Domain string `json:"domain"`
	Path   string `json:"path"`
	SSL    bool   `json:"ssl"`
	Status string `json:"status"`
}

// HostingSubdomain represents a subdomain on a hosting
type HostingSubdomain struct {
	ID        int64  `json:"id"`
	Subdomain string `json:"subdomain"`
	Path      string `json:"path"`
	Status    string `json:"status"`
}

// HostingTask represents a scheduled task (cron) on a hosting
type HostingTask struct {
	ID       int64  `json:"id"`
	Command  string `json:"command"`
	Schedule string `json:"schedule"`
	Status   string `json:"status"`
}

// DediboxPlan represents an available dedicated server plan
type DediboxPlan struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	CPU         string   `json:"cpu"`
	RAM         string   `json:"ram"`
	Disks       string   `json:"disks"`
	Bandwidth   string   `json:"bandwidth"`
	Price       float64  `json:"price"`
	Datacenters []string `json:"datacenters,omitempty"`
}

// DediboxAvailability represents datacenter availability for a plan
type DediboxAvailability struct {
	Datacenter string `json:"datacenter"`
	Available  int    `json:"available"`
}

// DediboxOption represents an option for server ordering
type DediboxOption struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
}

// DediboxOrder represents a server order request
type DediboxOrder struct {
	PlanID     string   `json:"plan_id"`
	Datacenter string   `json:"datacenter"`
	Hostname   string   `json:"hostname,omitempty"`
	SSHKeyID   int64    `json:"ssh_key_id,omitempty"`
	Options    []string `json:"options,omitempty"`
}
