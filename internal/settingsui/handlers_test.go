package settingsui

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/neosh11/freelancer-mcp/internal/config"
)

func withTempConfigDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	restore := config.SetConfigDirForTests(dir)
	t.Cleanup(restore)
	return dir
}

func TestSettingsAPIRoundTrip(t *testing.T) {
	configDir := withTempConfigDir(t)
	t.Setenv("FREELANCER_PAT", "pat-token")

	mux, err := newMux()
	if err != nil {
		t.Fatalf("newMux failed: %v", err)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	getRes := httptest.NewRecorder()
	mux.ServeHTTP(getRes, getReq)
	if getRes.Code != http.StatusOK {
		t.Fatalf("expected GET 200, got %d body=%s", getRes.Code, getRes.Body.String())
	}

	var initial settingsResponse
	if err := json.Unmarshal(getRes.Body.Bytes(), &initial); err != nil {
		t.Fatalf("decode initial response failed: %v", err)
	}
	if initial.ConfigDir != configDir {
		t.Fatalf("expected config dir %q, got %q", configDir, initial.ConfigDir)
	}
	if initial.SettingsPath != filepath.Join(configDir, "server_settings.json") {
		t.Fatalf("unexpected settings path: %q", initial.SettingsPath)
	}
	if !initial.Token.Configured {
		t.Fatalf("expected token configured true")
	}
	if len(initial.AvailableTools) == 0 {
		t.Fatalf("expected available tools in response")
	}

	payload := map[string]any{
		"base_url":      "https://www.freelancer-sandbox.com",
		"blocked_tools": []string{initial.AvailableTools[0]},
	}
	raw, _ := json.Marshal(payload)

	putReq := httptest.NewRequest(http.MethodPut, "/api/settings", bytes.NewReader(raw))
	putReq.Header.Set("Content-Type", "application/json")
	putRes := httptest.NewRecorder()
	mux.ServeHTTP(putRes, putReq)
	if putRes.Code != http.StatusOK {
		t.Fatalf("expected PUT 200, got %d body=%s", putRes.Code, putRes.Body.String())
	}

	var updated settingsResponse
	if err := json.Unmarshal(putRes.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode updated response failed: %v", err)
	}
	if updated.Settings.BaseURL != "https://www.freelancer-sandbox.com" {
		t.Fatalf("unexpected updated base_url: %q", updated.Settings.BaseURL)
	}
	if len(updated.Settings.BlockedTools) != 1 || updated.Settings.BlockedTools[0] != initial.AvailableTools[0] {
		t.Fatalf("unexpected updated blocked tools: %#v", updated.Settings.BlockedTools)
	}
}

func TestSettingsUIIndexAndStaticAssets(t *testing.T) {
	withTempConfigDir(t)

	mux, err := newMux()
	if err != nil {
		t.Fatalf("newMux failed: %v", err)
	}

	indexReq := httptest.NewRequest(http.MethodGet, "/", nil)
	indexRes := httptest.NewRecorder()
	mux.ServeHTTP(indexRes, indexReq)
	if indexRes.Code != http.StatusOK {
		t.Fatalf("expected index 200, got %d body=%s", indexRes.Code, indexRes.Body.String())
	}
	if !bytes.Contains(indexRes.Body.Bytes(), []byte(`<div id="root"></div>`)) {
		t.Fatalf("expected React root div in index HTML")
	}

	staticReq := httptest.NewRequest(http.MethodGet, "/static/app.js", nil)
	staticRes := httptest.NewRecorder()
	mux.ServeHTTP(staticRes, staticReq)
	if staticRes.Code != http.StatusOK {
		t.Fatalf("expected static app.js 200, got %d", staticRes.Code)
	}
	if !bytes.Contains(staticRes.Body.Bytes(), []byte("SettingsApp")) {
		t.Fatalf("expected app.js payload to contain SettingsApp symbol")
	}
}
