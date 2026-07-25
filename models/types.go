package models

import "time"

type Report struct {
	ScanTime  time.Time   `json:"scan_time"`
	Hostname  string      `json:"hostname"`
	Platform  string      `json:"platform"`
	Agents    []Agent     `json:"agents"`
	Summary   ScanSummary `json:"summary"`
}

type Agent struct {
	Name       string       `json:"name"`
	Type       string       `json:"type"`
	Version    string       `json:"version,omitempty"`
	Configs    []ConfigFile `json:"configs"`
	MCPServers []MCPServer  `json:"mcp_servers"`
	Secrets    []Secret     `json:"secrets,omitempty"`
}

type ConfigFile struct {
	Path              string `json:"path"`
	Format            string `json:"format"`
	Scope             string `json:"scope"`
	Exists            bool   `json:"exists"`
	Size              int64  `json:"size,omitempty"`
	ModTime           string `json:"mod_time,omitempty"`
	Mode              uint32 `json:"mode"`
	WorldReadable     bool   `json:"world_readable"`
	GroupReadable     bool   `json:"group_readable"`
	PermissionWarning string `json:"permission_warning,omitempty"`
}

type MCPServer struct {
	Name      string            `json:"name"`
	Transport string            `json:"transport"`
	Command   string            `json:"command,omitempty"`
	Args      []string          `json:"args,omitempty"`
	URL       string            `json:"url,omitempty"`
	EnvVars   map[string]string `json:"env_vars,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
	Enabled   bool              `json:"enabled"`
	Source    string            `json:"source"`
}

type Secret struct {
	Type        string `json:"type"`
	Service     string `json:"service"`
	Location    string `json:"location"`
	Line        int    `json:"line,omitempty"`
	Column      int    `json:"column,omitempty"`
	Severity    string `json:"severity"`
	MaskedValue string `json:"masked_value,omitempty"`
	Context     string `json:"context,omitempty"`
}

type ScanSummary struct {
	TotalAgents       int `json:"total_agents"`
	TotalConfigs      int `json:"total_configs"`
	TotalMCPServers   int `json:"total_mcp_servers"`
	TotalSecrets      int `json:"total_secrets"`
	CriticalSecrets   int `json:"critical_secrets"`
	HighSecrets       int `json:"high_secrets"`
	MediumSecrets     int `json:"medium_secrets"`
	ExposedSecrets    int `json:"exposed_secrets"`
	WorldReadableFiles int `json:"world_readable_files"`
}

type ScanRow struct {
	ID                int64  `json:"id"`
	ScanTime          string `json:"scan_time"`
	Hostname          string `json:"hostname"`
	Platform          string `json:"platform"`
	TotalAgents       int    `json:"total_agents"`
	TotalConfigs      int    `json:"total_configs"`
	TotalMCPServers   int    `json:"total_mcp_servers"`
	TotalSecrets      int    `json:"total_secrets"`
	CriticalSecrets   int    `json:"critical_secrets"`
	HighSecrets       int    `json:"high_secrets"`
	MediumSecrets     int    `json:"medium_secrets"`
	ExposedSecrets    int    `json:"exposed_secrets"`
	WorldReadableFiles int    `json:"world_readable_files"`
	CreatedAt         string `json:"created_at"`
}

type SecretRow struct {
	ID          int64  `json:"id"`
	ScanID      int64  `json:"scan_id"`
	Type        string `json:"type"`
	Service     string `json:"service"`
	Severity    string `json:"severity"`
	Location    string `json:"location"`
	MaskedValue string `json:"masked_value"`
	Context     string `json:"context"`
	AgentName   string `json:"agent_name"`
	Line        int    `json:"line"`
	CreatedAt   string `json:"created_at"`
}

type Stats struct {
	TotalScans        int `json:"total_scans"`
	TotalSecrets      int `json:"total_secrets"`
	CriticalSecrets   int `json:"critical_secrets"`
	HighSecrets       int `json:"high_secrets"`
	MediumSecrets     int `json:"medium_secrets"`
	ExposedSecrets    int `json:"exposed_secrets"`
	WorldReadableFiles int `json:"world_readable_files"`
	TotalAgents       int `json:"total_agents"`
	TotalMCPServers   int `json:"total_mcp_servers"`
}

type HistoryPoint struct {
	ScanTime    string `json:"scan_time"`
	Hostname    string `json:"hostname"`
	TotalSecrets int   `json:"total_secrets"`
	Critical    int    `json:"critical"`
	Exposed     int    `json:"exposed"`
	High        int    `json:"high"`
}
