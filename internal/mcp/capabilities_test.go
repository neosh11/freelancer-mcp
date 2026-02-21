package mcp

import (
	"testing"

	"github.com/neosh11/freelancer-mcp/internal/config"
)

func TestGetMCPCapabilitiesIncludesShellIntegrationAndSettingsManifest(t *testing.T) {
	restoreConfigDir := config.SetConfigDirForTests(t.TempDir())
	defer restoreConfigDir()
	restoreShellDir := config.SetShellConfigDirForTests(t.TempDir())
	defer restoreShellDir()

	payload, err := getMCPCapabilities(nil)
	if err != nil {
		t.Fatalf("getMCPCapabilities failed: %v", err)
	}
	if payload["runtime_config"] == nil {
		t.Fatal("expected runtime_config in capabilities payload")
	}
	if payload["shell_integration"] == nil {
		t.Fatal("expected shell_integration in capabilities payload")
	}
	if payload["settings_manifest_version"] == nil {
		t.Fatal("expected settings_manifest_version in capabilities payload")
	}
	if payload["settings_manifest"] == nil {
		t.Fatal("expected settings_manifest in capabilities payload")
	}
}
