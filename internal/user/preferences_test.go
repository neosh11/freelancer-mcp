package user

import (
	"path/filepath"
	"testing"
)

func TestSetUserPreferencesDoesNotForceBoolDefaults(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("FREELANCER_USER_PREFS_PATH", filepath.Join(tmp, "prefs.json"))

	resp, err := SetUserPreferences(map[string]any{
		"user_id":       "u-1",
		"default_query": "golang",
	})
	if err != nil {
		t.Fatalf("SetUserPreferences failed: %v", err)
	}
	prefs := mapOrNil(resp["preferences"])
	if prefs == nil {
		t.Fatal("expected preferences payload")
	}
	if _, ok := prefs["compact"]; ok {
		t.Fatalf("compact should not be persisted when omitted, got: %#v", prefs["compact"])
	}
	if _, ok := prefs["full_description"]; ok {
		t.Fatalf("full_description should not be persisted when omitted, got: %#v", prefs["full_description"])
	}
}

func TestMergedPreferencesUsesDefaultQueryFallback(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("FREELANCER_USER_PREFS_PATH", filepath.Join(tmp, "prefs.json"))

	_, err := SetUserPreferences(map[string]any{
		"user_id":       "u-2",
		"default_query": "python scraping",
	})
	if err != nil {
		t.Fatalf("SetUserPreferences failed: %v", err)
	}

	merged, err := mergedPreferencesWithArgs("u-2", map[string]any{})
	if err != nil {
		t.Fatalf("mergedPreferencesWithArgs failed: %v", err)
	}
	if got := getString(merged, "query"); got != "python scraping" {
		t.Fatalf("expected query fallback from default_query, got %q", got)
	}
}
