package config

import "testing"

func TestLoadServerSettingsDefaults(t *testing.T) {
	restore := SetConfigDirForTests(t.TempDir())
	defer restore()

	settings, err := LoadServerSettings()
	if err != nil {
		t.Fatalf("LoadServerSettings failed: %v", err)
	}
	if settings.BaseURL == "" {
		t.Fatal("expected default base URL")
	}
	if settings.BaseURL != "https://www.freelancer.com" {
		t.Fatalf("unexpected default base URL: %q", settings.BaseURL)
	}
}

func TestSaveSettingsAndBlockTool(t *testing.T) {
	restore := SetConfigDirForTests(t.TempDir())
	defer restore()

	err := SaveServerSettings(ServerSettings{
		BaseURL:      "https://www.freelancer-sandbox.com",
		BlockedTools: []string{"client_award_bid"},
		LockedSettings: []string{
			"pat_token_value",
		},
	})
	if err != nil {
		t.Fatalf("SaveServerSettings failed: %v", err)
	}

	blocked, err := IsToolBlocked("client_award_bid")
	if err != nil {
		t.Fatalf("IsToolBlocked returned error: %v", err)
	}
	if !blocked {
		t.Fatal("expected client_award_bid to be blocked")
	}

	notBlocked, err := IsToolBlocked("get_user_readiness")
	if err != nil {
		t.Fatalf("IsToolBlocked returned error: %v", err)
	}
	if notBlocked {
		t.Fatal("expected get_user_readiness not blocked")
	}
}
