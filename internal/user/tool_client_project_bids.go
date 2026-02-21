package user

import (
	"context"
	"fmt"
	"time"
)

func ClientListProjectBids(args map[string]any) (map[string]any, error) {
	userID := getString(args, "user_id")
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	projectID, err := getRequiredInt(args, "project_id")
	if err != nil {
		return nil, err
	}

	query := mapToQuery(args, []string{"limit", "offset"})
	if shortlisted, has, err := getOptionalBool(args, "is_shortlisted"); err != nil {
		return nil, err
	} else if has {
		setQueryBool(query, "is_shortlisted", shortlisted)
	}

	client, baseURL, err := configuredFreelancerClient()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	payload, meta, err := client.ListProjectBids(ctx, projectID, query)
	if err != nil {
		return map[string]any{
			"status":      "error",
			"tool":        "client_list_project_bids",
			"base_url":    baseURL,
			"project_id":  projectID,
			"http_status": meta.HTTPStatus,
			"request_id":  meta.RequestID,
			"error":       err.Error(),
			"raw":         payload,
		}, nil
	}

	result := mapOrNil(payload["result"])
	rawBids := listOrEmpty(result["bids"])
	bids := make([]map[string]any, 0, len(rawBids))
	for _, raw := range rawBids {
		bid := mapOrNil(raw)
		if bid == nil {
			continue
		}
		bids = append(bids, map[string]any{
			"bid_id":          intFromAnyDefault(bid["id"], 0),
			"project_id":      intFromAnyDefault(bid["project_id"], 0),
			"bidder_id":       intFromAnyDefault(bid["bidder_id"], 0),
			"amount":          bid["amount"],
			"period":          intFromAnyDefault(bid["period"], 0),
			"award_status":    getString(bid, "award_status"),
			"frontend_status": getString(bid, "frontend_bid_status"),
			"shortlisted":     boolFromAnyDefault(bid["shortlisted"], false),
			"sponsored":       boolFromAnyDefault(bid["sponsored"], false),
			"time_submitted":  bid["time_submitted"],
			"description":     getString(bid, "description"),
		})
	}

	recommendation := buildAwardRecommendation(projectID)

	return map[string]any{
		"status":           "success",
		"tool":             "client_list_project_bids",
		"base_url":         baseURL,
		"request_id":       meta.RequestID,
		"http_status":      meta.HTTPStatus,
		"project_id":       projectID,
		"bids":             bids,
		"bid_count":        len(bids),
		"users":            result["users"],
		"shortlisted_bids": result["shortlisted_bids"],
		"recommendation":   recommendation,
	}, nil
}

func buildAwardRecommendation(projectID int) map[string]any {
	record, found, err := loadClientProject(projectID)
	if err != nil {
		return map[string]any{
			"message": fmt.Sprintf("could not evaluate wait recommendation: %v", err),
		}
	}
	if !found {
		return map[string]any{
			"message":           "Project creation timestamp not found locally. As a best practice, wait around 6 hours before awarding unless urgent.",
			"wait_window_hours": 6,
		}
	}
	remaining, required, recommendedAt := waitRecommendation(record)
	if !required {
		return map[string]any{
			"message":               "6-hour recommendation window has passed; awarding is now aligned with policy.",
			"recommended_after_utc": recommendedAt,
			"wait_window_hours":     6,
		}
	}
	return map[string]any{
		"message":               "Recommendation: shortlist now, but wait before awarding to capture more bid quality and pricing signal.",
		"recommended_after_utc": recommendedAt,
		"remaining_minutes":     int(remaining.Minutes()),
		"wait_window_hours":     6,
	}
}
