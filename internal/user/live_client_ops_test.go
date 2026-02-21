//go:build integration

package user

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSandboxClientLifecycleSmoke(t *testing.T) {
	if strings.TrimSpace(getConfiguredToken()) == "" {
		t.Skip("set FREELANCER_OAUTH_TOKEN (or FLN_OAUTH_TOKEN) to run live client smoke test")
	}
	if strings.TrimSpace(os.Getenv("FREELANCER_BASE_URL")) == "" {
		t.Setenv("FREELANCER_BASE_URL", "https://www.freelancer-sandbox.com")
	}

	tmp := t.TempDir()
	t.Setenv("FREELANCER_USER_PREFS_PATH", filepath.Join(tmp, "prefs.json"))
	t.Setenv("FREELANCER_SEARCH_RUNS_PATH", filepath.Join(tmp, "search_runs.json"))
	t.Setenv("FREELANCER_CLIENT_OPS_PATH", filepath.Join(tmp, "client_ops.json"))

	userID := strings.TrimSpace(os.Getenv("FREELANCER_E2E_USER_ID"))
	if userID == "" {
		userID = "sandbox-client-e2e"
	}

	hiremeBidderID := 25832245
	if parsed, has, err := getOptionalInt(map[string]any{"v": os.Getenv("FREELANCER_E2E_HIREME_BIDDER_ID")}, "v"); err == nil && has && parsed > 0 {
		hiremeBidderID = parsed
	}

	createArgs := map[string]any{
		"user_id":           userID,
		"title":             "MCP Sandbox Client Ops Smoke",
		"description":       "Sandbox smoke test project for client workflow.",
		"jobs":              []any{3},
		"currency_id":       3,
		"budget_minimum":    20,
		"budget_maximum":    30,
		"hireme":            true,
		"hireme_bidder_id":  hiremeBidderID,
		"hireme_bid_amount": 25,
		"hireme_bid_period": 1,
		"compact":           true,
	}
	createResp, err := ClientCreateProject(createArgs)
	if err != nil {
		t.Fatalf("ClientCreateProject failed: %v", err)
	}
	if got := getString(createResp, "status"); got != "success" {
		t.Logf("hireme create returned status=%s; retrying without hireme fields", got)
		delete(createArgs, "hireme")
		delete(createArgs, "hireme_bidder_id")
		delete(createArgs, "hireme_bid_amount")
		delete(createArgs, "hireme_bid_period")
		createResp, err = ClientCreateProject(createArgs)
		if err != nil {
			t.Fatalf("ClientCreateProject fallback failed: %v", err)
		}
		if gotFallback := getString(createResp, "status"); gotFallback != "success" {
			t.Fatalf("expected fallback create success, got=%q payload=%#v", gotFallback, createResp)
		}
	}
	projectID := intFromAnyDefault(createResp["project_id"], 0)
	if projectID < 1 {
		t.Fatalf("expected project_id in create response: %#v", createResp)
	}

	listResp, err := ClientListProjectBids(map[string]any{
		"user_id":    userID,
		"project_id": projectID,
		"limit":      20,
	})
	if err != nil {
		t.Fatalf("ClientListProjectBids failed: %v", err)
	}
	if got := getString(listResp, "status"); got != "success" {
		t.Fatalf("expected list bids success, got=%q payload=%#v", got, listResp)
	}

	awardGateResp, err := ClientAwardBid(map[string]any{
		"user_id":    userID,
		"project_id": projectID,
		"bid_id":     1,
	})
	if err != nil {
		t.Fatalf("ClientAwardBid gate check failed: %v", err)
	}
	if got := getString(awardGateResp, "status"); got != "recommendation_blocked" {
		t.Fatalf("expected recommendation_blocked for early award, got=%q payload=%#v", got, awardGateResp)
	}

	bidID := 0
	if hiremeBid := mapOrNil(createResp["hireme_initial_bid"]); hiremeBid != nil {
		bidID = intFromAnyDefault(hiremeBid["bid_id"], 0)
	}
	if bidID > 0 {
		shortlistResp, shortlistErr := ClientShortlistBid(map[string]any{
			"user_id":    userID,
			"project_id": projectID,
			"bid_id":     bidID,
		})
		if shortlistErr != nil {
			t.Fatalf("ClientShortlistBid failed unexpectedly: %v", shortlistErr)
		}
		t.Logf("shortlist status=%s", getString(shortlistResp, "status"))

		awardResp, awardErr := ClientAwardBid(map[string]any{
			"user_id":                         userID,
			"project_id":                      projectID,
			"bid_id":                          bidID,
			"acknowledge_wait_recommendation": true,
		})
		if awardErr != nil {
			t.Fatalf("ClientAwardBid (acknowledged) failed unexpectedly: %v", awardErr)
		}
		t.Logf("award status=%s", getString(awardResp, "status"))

		threadResp, threadErr := ClientCreateMessageThread(map[string]any{
			"user_id":    userID,
			"project_id": projectID,
			"members":    []any{hiremeBidderID},
		})
		if threadErr != nil {
			t.Fatalf("ClientCreateMessageThread failed unexpectedly: %v", threadErr)
		}
		t.Logf("thread status=%s", getString(threadResp, "status"))
		threadID := intFromAnyDefault(threadResp["thread_id"], 0)
		if threadID > 0 {
			sendResp, sendErr := ClientSendThreadMessage(map[string]any{
				"user_id":   userID,
				"thread_id": threadID,
				"message":   "Hi! This is an MCP sandbox smoke test message.",
			})
			if sendErr != nil {
				t.Fatalf("ClientSendThreadMessage failed unexpectedly: %v", sendErr)
			}
			t.Logf("send message status=%s", getString(sendResp, "status"))

			msgResp, msgErr := ClientGetThreadMessages(map[string]any{
				"user_id":   userID,
				"thread_id": threadID,
				"limit":     20,
			})
			if msgErr != nil {
				t.Fatalf("ClientGetThreadMessages failed unexpectedly: %v", msgErr)
			}
			t.Logf("get messages status=%s", getString(msgResp, "status"))
		}

		milestoneResp, milestoneErr := ClientCreateMilestone(map[string]any{
			"user_id":     userID,
			"project_id":  projectID,
			"bidder_id":   hiremeBidderID,
			"amount":      10,
			"description": "Initial milestone for sandbox test",
		})
		if milestoneErr != nil {
			t.Fatalf("ClientCreateMilestone failed unexpectedly: %v", milestoneErr)
		}
		t.Logf("create milestone status=%s", getString(milestoneResp, "status"))

		milestoneID := intFromAnyDefault(milestoneResp["milestone_id"], 0)
		if milestoneID == 0 {
			milestoneListResp, milestoneListErr := ClientListProjectMilestones(map[string]any{
				"user_id":    userID,
				"project_id": projectID,
				"limit":      50,
			})
			if milestoneListErr != nil {
				t.Fatalf("ClientListProjectMilestones failed unexpectedly: %v", milestoneListErr)
			}
			t.Logf("list milestones status=%s", getString(milestoneListResp, "status"))
			milestones := listOrEmpty(milestoneListResp["milestones"])
			if len(milestones) > 0 {
				first := mapOrNil(milestones[0])
				milestoneID = intFromAnyDefault(first["milestone_id"], 0)
			}
		}
		if milestoneID > 0 {
			releaseResp, releaseErr := ClientReleaseMilestone(map[string]any{
				"user_id":      userID,
				"milestone_id": milestoneID,
				"amount":       10,
			})
			if releaseErr != nil {
				t.Fatalf("ClientReleaseMilestone failed unexpectedly: %v", releaseErr)
			}
			t.Logf("release milestone status=%s", getString(releaseResp, "status"))
		}

		reviewResp, reviewErr := ClientPostFreelancerReview(map[string]any{
			"user_id":      userID,
			"project_id":   projectID,
			"to_user_id":   hiremeBidderID,
			"comment":      "Sandbox smoke test review.",
			"project_type": "fixed",
		})
		if reviewErr != nil {
			t.Fatalf("ClientPostFreelancerReview failed unexpectedly: %v", reviewErr)
		}
		t.Logf("post review status=%s", getString(reviewResp, "status"))
	}
}
