package user

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func ClientShortlistBid(args map[string]any) (map[string]any, error) {
	userID := getString(args, "user_id")
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	bidID, err := getRequiredInt(args, "bid_id")
	if err != nil {
		return nil, err
	}
	projectID, _, err := getOptionalIntAtLeast(args, "project_id", 1)
	if err != nil {
		return nil, err
	}

	client, baseURL, err := configuredFreelancerClient()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()

	payload, meta, err := client.BidAction(ctx, bidID, "shortlist", nil)
	if err != nil {
		return map[string]any{
			"status":      "error",
			"tool":        "client_shortlist_bid",
			"base_url":    baseURL,
			"bid_id":      bidID,
			"project_id":  projectID,
			"http_status": meta.HTTPStatus,
			"request_id":  meta.RequestID,
			"error":       err.Error(),
			"raw":         payload,
		}, nil
	}

	response := map[string]any{
		"status":         "success",
		"tool":           "client_shortlist_bid",
		"base_url":       baseURL,
		"bid_id":         bidID,
		"project_id":     projectID,
		"request_id":     meta.RequestID,
		"http_status":    meta.HTTPStatus,
		"recommendation": "Shortlist now; if practical, wait around 6 hours from project creation before awarding.",
		"raw":            payload,
	}
	if projectID > 0 {
		response["wait_policy"] = buildAwardRecommendation(projectID)
	}
	return response, nil
}

func ClientAwardBid(args map[string]any) (map[string]any, error) {
	userID := getString(args, "user_id")
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	bidID, err := getRequiredInt(args, "bid_id")
	if err != nil {
		return nil, err
	}
	projectID, err := getRequiredInt(args, "project_id")
	if err != nil {
		return nil, err
	}

	acknowledge, hasAcknowledge, err := getOptionalBool(args, "acknowledge_wait_recommendation")
	if err != nil {
		return nil, err
	}

	record, found, err := loadClientProject(projectID)
	if err != nil {
		return nil, err
	}
	remaining, shouldWait, recommendedAt := waitRecommendation(record)
	if !found {
		if !hasAcknowledge || !acknowledge {
			return map[string]any{
				"status":     "recommendation_blocked",
				"tool":       "client_award_bid",
				"project_id": projectID,
				"bid_id":     bidID,
				"message":    "Project age is unknown locally. Best practice is to wait about 6 hours before awarding. Re-run with acknowledge_wait_recommendation=true to proceed now.",
			}, nil
		}
	}
	if shouldWait && (!hasAcknowledge || !acknowledge) {
		return map[string]any{
			"status":                "recommendation_blocked",
			"tool":                  "client_award_bid",
			"project_id":            projectID,
			"bid_id":                bidID,
			"recommended_after_utc": recommendedAt,
			"remaining_minutes":     int(remaining.Minutes()),
			"message":               "Recommendation policy: wait ~6 hours before awarding. Re-run with acknowledge_wait_recommendation=true to proceed sooner.",
		}, nil
	}

	form := url.Values{}
	if workLimit, has, err := getOptionalIntAtLeast(args, "work_limit", 1); err != nil {
		return nil, err
	} else if has {
		form.Set("work_limit", strconv.Itoa(workLimit))
	}
	billingCycle := strings.ToUpper(strings.TrimSpace(getString(args, "billing_cycle")))
	if billingCycle != "" {
		if billingCycle != "WEEKLY" && billingCycle != "MONTHLY" {
			return nil, fmt.Errorf("billing_cycle must be WEEKLY or MONTHLY")
		}
		form.Set("billing_cycle", billingCycle)
	}
	if skipHourlyContract, has, err := getOptionalBool(args, "skip_hourly_contract"); err != nil {
		return nil, err
	} else if has {
		if skipHourlyContract {
			form.Set("skip_hourly_contract", "true")
		} else {
			form.Set("skip_hourly_contract", "false")
		}
	}

	client, baseURL, err := configuredFreelancerClient()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()

	payload, meta, err := client.BidAction(ctx, bidID, "award", form)
	if err != nil {
		return map[string]any{
			"status":      "error",
			"tool":        "client_award_bid",
			"base_url":    baseURL,
			"bid_id":      bidID,
			"project_id":  projectID,
			"http_status": meta.HTTPStatus,
			"request_id":  meta.RequestID,
			"error":       err.Error(),
			"raw":         payload,
		}, nil
	}

	return map[string]any{
		"status":          "success",
		"tool":            "client_award_bid",
		"base_url":        baseURL,
		"bid_id":          bidID,
		"project_id":      projectID,
		"request_id":      meta.RequestID,
		"http_status":     meta.HTTPStatus,
		"wait_policy_ack": true,
		"raw":             payload,
	}, nil
}
