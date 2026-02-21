package discovery

import (
	"testing"

	"github.com/neosh11/freelancer-mcp/internal/config"
)

func TestBuildSettingsManifest(t *testing.T) {
	restoreConfigDir := config.SetConfigDirForTests(t.TempDir())
	defer restoreConfigDir()

	if err := config.SaveServerSettings(config.ServerSettings{
		BaseURL:      "https://www.freelancer-sandbox.com",
		BlockedTools: []string{"client_award_bid"},
		LockedSettings: []string{
			"pat_token_value",
			"base_url",
		},
	}); err != nil {
		t.Fatalf("SaveServerSettings failed: %v", err)
	}

	manifest, err := BuildSettingsManifest()
	if err != nil {
		t.Fatalf("BuildSettingsManifest failed: %v", err)
	}
	if manifest.ManifestVersion != SettingsManifestVersion {
		t.Fatalf("unexpected manifest version: %q", manifest.ManifestVersion)
	}
	if manifest.MCPID != MCPID {
		t.Fatalf("unexpected mcp id: %q", manifest.MCPID)
	}
	if len(manifest.Fields) < 3 {
		t.Fatalf("expected at least 3 settings fields, got %d", len(manifest.Fields))
	}
	if manifest.Fields[0].Key != "base_url" {
		t.Fatalf("expected first field to be base_url, got %q", manifest.Fields[0].Key)
	}
	if manifest.Fields[0].Editable {
		t.Fatalf("expected base_url to be locked")
	}
}

func TestBuildExtensionManifest(t *testing.T) {
	restoreConfigDir := config.SetConfigDirForTests(t.TempDir())
	defer restoreConfigDir()

	manifest, err := BuildExtensionManifest("0.2.1-test")
	if err != nil {
		t.Fatalf("BuildExtensionManifest failed: %v", err)
	}
	if manifest.ManifestVersion != ExtensionManifestVersion {
		t.Fatalf("unexpected manifest version: %q", manifest.ManifestVersion)
	}
	if manifest.RequiredHostAPI != RequiredHostAPIVersion {
		t.Fatalf("unexpected host api version: %q", manifest.RequiredHostAPI)
	}
	if manifest.MCPVersion != "0.2.1-test" {
		t.Fatalf("unexpected mcp version: %q", manifest.MCPVersion)
	}
}
