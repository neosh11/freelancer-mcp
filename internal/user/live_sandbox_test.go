//go:build integration

package user

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSandboxProjectSearchLifecycle(t *testing.T) {
	if strings.TrimSpace(getConfiguredToken()) == "" {
		t.Skip("set FREELANCER_OAUTH_TOKEN (or FLN_OAUTH_TOKEN) to run live sandbox test")
	}
	if strings.TrimSpace(os.Getenv("FREELANCER_BASE_URL")) == "" {
		t.Setenv("FREELANCER_BASE_URL", "https://www.freelancer-sandbox.com")
	}

	tmp := t.TempDir()
	t.Setenv("FREELANCER_USER_PREFS_PATH", filepath.Join(tmp, "prefs.json"))
	t.Setenv("FREELANCER_SEARCH_RUNS_PATH", filepath.Join(tmp, "search_runs.json"))

	userID := strings.TrimSpace(os.Getenv("FREELANCER_E2E_USER_ID"))
	if userID == "" {
		userID = "sandbox-e2e-user"
	}
	query := strings.TrimSpace(os.Getenv("FREELANCER_E2E_QUERY"))
	if query == "" {
		query = "golang developer"
	}

	readiness, err := GetUserReadiness(map[string]any{"user_id": userID})
	if err != nil {
		t.Fatalf("GetUserReadiness failed: %v", err)
	}
	if ready, _ := readiness["ready"].(bool); !ready {
		t.Fatalf("expected readiness true, got payload: %#v", readiness)
	}

	start, err := StartProjectSearch(map[string]any{
		"user_id": userID,
		"query":   query,
		"limit":   5,
		"compact": true,
	})
	if err != nil {
		t.Fatalf("StartProjectSearch failed: %v", err)
	}
	runID := getString(start, "run_id")
	if runID == "" {
		t.Fatalf("expected run_id in start response, payload=%#v", start)
	}

	deadline := time.Now().Add(90 * time.Second)
	cursor := 0
	status := ""
	for time.Now().Before(deadline) {
		poll, err := GetProjectSearchStatus(map[string]any{
			"user_id": userID,
			"run_id":  runID,
			"cursor":  cursor,
		})
		if err != nil {
			t.Fatalf("GetProjectSearchStatus failed: %v", err)
		}
		status = getString(poll, "status")
		cursor = intFromAnyDefault(poll["next_cursor"], cursor)
		if searchRunIsTerminal(status) {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if !searchRunIsTerminal(status) {
		t.Fatalf("run did not reach terminal state in time; last status=%q", status)
	}

	results, err := GetProjectSearchResults(map[string]any{
		"user_id": userID,
		"run_id":  runID,
	})
	if err != nil {
		t.Fatalf("GetProjectSearchResults failed: %v", err)
	}
	finalStatus := getString(results, "status")
	if !searchRunIsTerminal(finalStatus) {
		t.Fatalf("expected terminal status in results, got %q payload=%#v", finalStatus, results)
	}
	if finalStatus == "failed" {
		t.Fatalf("search failed: %s", getString(results, "error"))
	}
	if finalStatus == "completed" && mapOrNil(results["stats"]) == nil {
		t.Fatalf("expected stats for completed run, payload=%#v", results)
	}
}
