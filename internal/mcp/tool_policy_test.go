package mcp

import (
	"testing"

	"github.com/neosh11/freelancer-mcp/internal/config"
)

func TestEnsureToolAllowedRespectsBlockedTools(t *testing.T) {
	restore := config.SetConfigDirForTests(t.TempDir())
	defer restore()

	if err := config.SaveServerSettings(config.ServerSettings{
		BaseURL:      "https://www.freelancer.com",
		BlockedTools: []string{"client_award_bid"},
		LockedSettings: []string{
			"pat_token_value",
		},
	}); err != nil {
		t.Fatalf("SaveServerSettings failed: %v", err)
	}

	if err := ensureToolAllowed("client_award_bid"); err == nil {
		t.Fatal("expected blocked tool to return error")
	}
	if err := ensureToolAllowed("get_mcp_capabilities"); err != nil {
		t.Fatalf("unexpected error for allowed tool: %v", err)
	}
}
