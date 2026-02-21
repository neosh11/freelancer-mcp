package user

import (
	"path/filepath"
	"testing"
)

func TestWaitRecommendationRequiresDelayForFreshProject(t *testing.T) {
	t.Setenv("FREELANCER_CLIENT_OPS_PATH", filepath.Join(t.TempDir(), "client_ops.json"))
	if err := rememberClientProject("u-1", 101, "Test Project", "fixed"); err != nil {
		t.Fatalf("rememberClientProject failed: %v", err)
	}

	record, found, err := loadClientProject(101)
	if err != nil {
		t.Fatalf("loadClientProject failed: %v", err)
	}
	if !found {
		t.Fatal("expected project record")
	}
	remaining, shouldWait, _ := waitRecommendation(record)
	if !shouldWait {
		t.Fatalf("expected shouldWait=true, remaining=%v", remaining)
	}
	if remaining <= 0 {
		t.Fatalf("expected positive remaining wait, got %v", remaining)
	}
}

func TestClientAwardBidBlocksWithoutAcknowledgement(t *testing.T) {
	t.Setenv("FREELANCER_CLIENT_OPS_PATH", filepath.Join(t.TempDir(), "client_ops.json"))
	if err := rememberClientProject("u-2", 202, "Another Project", "fixed"); err != nil {
		t.Fatalf("rememberClientProject failed: %v", err)
	}

	resp, err := ClientAwardBid(map[string]any{
		"user_id":    "u-2",
		"project_id": 202,
		"bid_id":     303,
	})
	if err != nil {
		t.Fatalf("ClientAwardBid returned error: %v", err)
	}
	if got := getString(resp, "status"); got != "recommendation_blocked" {
		t.Fatalf("expected recommendation_blocked, got %q payload=%#v", got, resp)
	}
}
