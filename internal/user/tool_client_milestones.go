package user

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"time"
)

func ClientListProjectMilestones(args map[string]any) (map[string]any, error) {
	userID := getString(args, "user_id")
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	projectID, err := getRequiredInt(args, "project_id")
	if err != nil {
		return nil, err
	}
	query := mapToQuery(args, []string{"limit", "offset"})

	client, baseURL, err := configuredFreelancerClient()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()

	payload, meta, err := client.ListProjectMilestones(ctx, projectID, query)
	if err != nil {
		return map[string]any{
			"status":      "error",
			"tool":        "client_list_project_milestones",
			"base_url":    baseURL,
			"project_id":  projectID,
			"http_status": meta.HTTPStatus,
			"request_id":  meta.RequestID,
			"error":       err.Error(),
			"raw":         payload,
		}, nil
	}

	result := mapOrNil(payload["result"])
	rawMilestones := normalizeMilestoneRows(result)
	milestones := make([]map[string]any, 0, len(rawMilestones))
	for _, raw := range rawMilestones {
		row := raw
		milestoneID := intFromAnyDefault(row["id"], intFromAnyDefault(row["transaction_id"], 0))
		milestones = append(milestones, map[string]any{
			"milestone_id":    milestoneID,
			"project_id":      intFromAnyDefault(row["project_id"], 0),
			"bid_id":          intFromAnyDefault(row["bid_id"], 0),
			"bidder_id":       intFromAnyDefault(row["bidder_id"], 0),
			"status":          getString(row, "status"),
			"amount":          row["amount"],
			"time_created":    row["time_created"],
			"time_released":   row["time_released"],
			"transaction_id":  row["transaction_id"],
			"is_from_prepaid": boolFromAnyDefault(row["is_from_prepaid"], false),
		})
	}

	return map[string]any{
		"status":          "success",
		"tool":            "client_list_project_milestones",
		"base_url":        baseURL,
		"project_id":      projectID,
		"request_id":      meta.RequestID,
		"http_status":     meta.HTTPStatus,
		"milestones":      milestones,
		"milestone_count": len(milestones),
	}, nil
}

func ClientCreateMilestone(args map[string]any) (map[string]any, error) {
	userID := getString(args, "user_id")
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	projectID, err := getRequiredInt(args, "project_id")
	if err != nil {
		return nil, err
	}
	bidderID, err := getRequiredInt(args, "bidder_id")
	if err != nil {
		return nil, err
	}
	amount, hasAmount, err := getOptionalFloat(args, "amount")
	if err != nil {
		return nil, err
	}
	if !hasAmount || amount <= 0 {
		return nil, fmt.Errorf("amount must be provided and > 0")
	}
	description := getString(args, "description")
	if description == "" {
		return nil, fmt.Errorf("description is required")
	}

	body := map[string]any{
		"project_id":  projectID,
		"bidder_id":   bidderID,
		"amount":      amount,
		"description": description,
	}
	if milestoneRequestID, has, err := getOptionalIntAtLeast(args, "milestone_request_id", 1); err != nil {
		return nil, err
	} else if has {
		body["milestone_request_id"] = milestoneRequestID
	}

	client, baseURL, err := configuredFreelancerClient()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()

	payload, meta, err := client.CreateMilestone(ctx, body)
	if err != nil {
		return map[string]any{
			"status":      "error",
			"tool":        "client_create_milestone",
			"base_url":    baseURL,
			"http_status": meta.HTTPStatus,
			"request_id":  meta.RequestID,
			"project_id":  projectID,
			"bidder_id":   bidderID,
			"error":       err.Error(),
			"raw":         payload,
		}, nil
	}

	result := mapOrNil(payload["result"])
	milestoneID := intFromAnyDefault(result["id"], intFromAnyDefault(result["transaction_id"], 0))
	if milestoneID == 0 {
		listPayload, _, listErr := client.ListProjectMilestones(ctx, projectID, nil)
		if listErr == nil {
			rows := normalizeMilestoneRows(mapOrNil(listPayload["result"]))
			if inferredID := selectLikelyMilestoneID(rows, bidderID, amount); inferredID > 0 {
				milestoneID = inferredID
			}
		}
	}
	return map[string]any{
		"status":       "success",
		"tool":         "client_create_milestone",
		"base_url":     baseURL,
		"request_id":   meta.RequestID,
		"http_status":  meta.HTTPStatus,
		"project_id":   projectID,
		"bidder_id":    bidderID,
		"milestone_id": milestoneID,
		"guidance": []any{
			"If milestone_id is 0, call client_list_project_milestones to retrieve created milestone IDs before release.",
		},
		"result": result,
	}, nil
}

func normalizeMilestoneRows(result map[string]any) []map[string]any {
	if result == nil {
		return nil
	}
	switch typed := result["milestones"].(type) {
	case []any:
		rows := make([]map[string]any, 0, len(typed))
		for _, raw := range typed {
			row := mapOrNil(raw)
			if row == nil {
				continue
			}
			rows = append(rows, row)
		}
		return rows
	case map[string]any:
		rows := make([]map[string]any, 0, len(typed))
		ids := listOrEmpty(result["milestones_list"])
		if len(ids) > 0 {
			for _, rawID := range ids {
				if row := mapOrNil(rawID); row != nil {
					rows = append(rows, row)
					continue
				}
				key := milestoneKey(rawID)
				if key == "" {
					continue
				}
				row := mapOrNil(typed[key])
				if row == nil {
					continue
				}
				rows = append(rows, row)
			}
			return rows
		}
		for _, raw := range typed {
			row := mapOrNil(raw)
			if row == nil {
				continue
			}
			rows = append(rows, row)
		}
		sort.SliceStable(rows, func(i, j int) bool {
			return intFromAnyDefault(rows[i]["time_created"], 0) > intFromAnyDefault(rows[j]["time_created"], 0)
		})
		return rows
	default:
		return nil
	}
}

func milestoneKey(value any) string {
	if text := getString(map[string]any{"id": value}, "id"); text != "" {
		return text
	}
	if parsed, ok := intFromAny(value); ok && parsed > 0 {
		return strconv.Itoa(parsed)
	}
	return ""
}

func selectLikelyMilestoneID(rows []map[string]any, bidderID int, amount float64) int {
	if len(rows) == 0 {
		return 0
	}
	best := 0
	bestCreated := 0
	for _, row := range rows {
		id := intFromAnyDefault(row["id"], intFromAnyDefault(row["transaction_id"], 0))
		if id < 1 {
			continue
		}
		created := intFromAnyDefault(row["time_created"], 0)
		if created > bestCreated {
			bestCreated = created
			best = id
		}

		if bidderID > 0 && intFromAnyDefault(row["bidder_id"], 0) != bidderID {
			continue
		}
		if actualAmount, ok := floatFromAny(row["amount"]); ok && actualAmount == amount {
			return id
		}
	}
	return best
}

func floatFromAny(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case string:
		parsed, err := strconv.ParseFloat(typed, 64)
		if err != nil {
			return 0, false
		}
		return parsed, true
	default:
		return 0, false
	}
}

func ClientReleaseMilestone(args map[string]any) (map[string]any, error) {
	userID := getString(args, "user_id")
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	milestoneID, err := getRequiredInt(args, "milestone_id")
	if err != nil {
		return nil, err
	}
	amount, hasAmount, err := getOptionalFloat(args, "amount")
	if err != nil {
		return nil, err
	}
	if !hasAmount || amount <= 0 {
		return nil, fmt.Errorf("amount must be provided and > 0")
	}

	body := map[string]any{
		"action": "release",
		"amount": amount,
	}

	client, baseURL, err := configuredFreelancerClient()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()

	payload, meta, err := client.MilestoneAction(ctx, milestoneID, body)
	if err != nil {
		return map[string]any{
			"status":       "error",
			"tool":         "client_release_milestone",
			"base_url":     baseURL,
			"milestone_id": milestoneID,
			"http_status":  meta.HTTPStatus,
			"request_id":   meta.RequestID,
			"error":        err.Error(),
			"raw":          payload,
		}, nil
	}

	return map[string]any{
		"status":       "success",
		"tool":         "client_release_milestone",
		"base_url":     baseURL,
		"milestone_id": milestoneID,
		"request_id":   meta.RequestID,
		"http_status":  meta.HTTPStatus,
		"result":       payload["result"],
	}, nil
}
