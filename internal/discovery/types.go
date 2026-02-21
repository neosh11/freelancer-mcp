package discovery

const (
	MCPID                          = "freelancer-mcp"
	DescriptorVersion              = "1.0.0"
	ExtensionManifestVersion       = "1.0.0"
	SettingsManifestVersion        = "1.0.0"
	RequiredHostAPIVersion         = "1.0.0"
	defaultDataNamespace           = "mcp_freelancer_mcp"
	defaultTransport               = "stdio"
	defaultHeartbeatSeconds        = 10
	minHeartbeatMillis             = 250
	discoveryDisableEnv            = "FREELANCER_DISCOVERY_DISABLED"
	discoveryDisableEnvCompatAlias = "FREELANCER_DISABLE_SHELL_DISCOVERY"
)

type InstanceDescriptor struct {
	DescriptorVersion string `json:"descriptor_version"`
	MCPID             string `json:"mcp_id"`
	InstanceID        string `json:"instance_id"`
	Version           string `json:"version"`
	PID               int    `json:"pid"`
	StartedAtUTC      string `json:"started_at"`
	LastHeartbeatUTC  string `json:"last_heartbeat_at"`
	Transport         string `json:"transport"`
	Health            string `json:"health"`
	ManifestRef       string `json:"manifest_ref"`
	DataNamespace     string `json:"data_namespace"`
}

type ExtensionManifest struct {
	ManifestVersion       string         `json:"manifest_version"`
	MCPID                 string         `json:"mcp_id"`
	DisplayName           string         `json:"display_name"`
	MCPVersion            string         `json:"mcp_version"`
	FrontendEntry         string         `json:"frontend_entry"`
	SettingsSchemaVersion string         `json:"settings_schema_version"`
	RequiredHostAPI       string         `json:"required_host_api"`
	GeneratedAtUTC        string         `json:"generated_at_utc"`
	Capabilities          map[string]any `json:"capabilities"`
}

type SettingsManifest struct {
	ManifestVersion string         `json:"manifest_version"`
	MCPID           string         `json:"mcp_id"`
	DisplayName     string         `json:"display_name"`
	Scope           string         `json:"scope"`
	StoragePath     string         `json:"storage_path"`
	Fields          []SettingField `json:"fields"`
}

type SettingField struct {
	Key         string   `json:"key"`
	Type        string   `json:"type"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Editable    bool     `json:"editable"`
	Value       any      `json:"value,omitempty"`
	Options     []string `json:"options,omitempty"`
	ValueSource string   `json:"value_source,omitempty"`
}
