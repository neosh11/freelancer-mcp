package discovery

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/neosh11/freelancer-mcp/internal/config"
	"github.com/neosh11/freelancer-mcp/internal/contract"
)

func BuildExtensionManifest(serverVersion string) (ExtensionManifest, error) {
	tools, err := availableToolNames()
	if err != nil {
		return ExtensionManifest{}, err
	}
	settingsManifest, err := BuildSettingsManifest()
	if err != nil {
		return ExtensionManifest{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	version := strings.TrimSpace(serverVersion)
	if version == "" {
		version = "0.0.0-dev"
	}

	return ExtensionManifest{
		ManifestVersion:       ExtensionManifestVersion,
		MCPID:                 MCPID,
		DisplayName:           "Freelancer MCP",
		MCPVersion:            version,
		FrontendEntry:         "builtin://freelancer-mcp/settings-ui",
		SettingsSchemaVersion: settingsManifest.ManifestVersion,
		RequiredHostAPI:       RequiredHostAPIVersion,
		GeneratedAtUTC:        now,
		Capabilities: map[string]any{
			"roles":                []string{"client", "freelancer"},
			"tool_names":           tools,
			"settings_manifest":    settingsManifest,
			"supports_async_saves": true,
		},
	}, nil
}

func BuildSettingsManifest() (SettingsManifest, error) {
	settings, err := config.LoadServerSettings()
	if err != nil {
		return SettingsManifest{}, err
	}
	tools, err := availableToolNames()
	if err != nil {
		return SettingsManifest{}, err
	}

	locked := map[string]struct{}{}
	for _, field := range settings.LockedSettings {
		name := strings.TrimSpace(field)
		if name == "" {
			continue
		}
		locked[name] = struct{}{}
	}

	return SettingsManifest{
		ManifestVersion: SettingsManifestVersion,
		MCPID:           MCPID,
		DisplayName:     "Freelancer MCP",
		Scope:           "shared_per_user",
		StoragePath:     config.ServerSettingsPath(),
		Fields: []SettingField{
			{
				Key:         "base_url",
				Type:        "string",
				Label:       "API base URL",
				Description: "Freelancer API base URL shared by all local freelancer-mcp instances.",
				Editable:    !isLockedField(locked, "base_url"),
				Value:       settings.BaseURL,
			},
			{
				Key:         "blocked_tools",
				Type:        "string_array",
				Label:       "Blocked tools",
				Description: "Server-enforced tool blocklist shared by all local instances.",
				Editable:    !isLockedField(locked, "blocked_tools"),
				Value:       settings.BlockedTools,
				Options:     tools,
			},
			{
				Key:         "pat_token_value",
				Type:        "secret_reference",
				Label:       "PAT token",
				Description: "Configure through environment variables: FREELANCER_PAT or FLN_PAT.",
				Editable:    false,
				ValueSource: "env:FREELANCER_PAT|FLN_PAT",
			},
		},
	}, nil
}

func DescribeIntegrationContract() map[string]any {
	return map[string]any{
		"mcp_id":                          MCPID,
		"descriptor_version":              DescriptorVersion,
		"extension_manifest_version":      ExtensionManifestVersion,
		"settings_manifest_version":       SettingsManifestVersion,
		"required_host_api":               RequiredHostAPIVersion,
		"shared_shell_config_dir":         config.SharedShellConfigDir(),
		"instance_descriptor_glob":        config.FreelancerInstanceDescriptorGlob(),
		"extension_manifest_path_default": config.FreelancerShellManifestPath(),
	}
}

func availableToolNames() ([]string, error) {
	toolContracts, err := contract.ToolContracts()
	if err != nil {
		return nil, fmt.Errorf("load tool contracts: %w", err)
	}
	tools := make([]string, 0, len(toolContracts))
	for _, tc := range toolContracts {
		name := strings.TrimSpace(tc.Name)
		if name == "" {
			continue
		}
		tools = append(tools, name)
	}
	sort.Strings(tools)
	return tools, nil
}

func isLockedField(locked map[string]struct{}, key string) bool {
	_, ok := locked[key]
	return ok
}
