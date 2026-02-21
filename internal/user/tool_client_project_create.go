package user

import (
	"context"
	"fmt"
	"strings"
	"time"
)

func ClientCreateProject(args map[string]any) (map[string]any, error) {
	userID := getString(args, "user_id")
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	title := strings.TrimSpace(getString(args, "title"))
	description := strings.TrimSpace(getString(args, "description"))
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}
	if description == "" {
		return nil, fmt.Errorf("description is required")
	}

	jobs, err := getIntSliceRequired(args, "jobs")
	if err != nil {
		return nil, err
	}

	currencyID, hasCurrency, err := getOptionalIntAtLeast(args, "currency_id", 1)
	if err != nil {
		return nil, err
	}
	if !hasCurrency {
		currencyID = 1
	}

	budgetMin, hasBudgetMin, err := getOptionalFloat(args, "budget_minimum")
	if err != nil {
		return nil, err
	}
	budgetMax, hasBudgetMax, err := getOptionalFloat(args, "budget_maximum")
	if err != nil {
		return nil, err
	}
	if !hasBudgetMin || !hasBudgetMax {
		return nil, fmt.Errorf("budget_minimum and budget_maximum are required")
	}
	if budgetMin <= 0 || budgetMax <= 0 {
		return nil, fmt.Errorf("budget_minimum and budget_maximum must be > 0")
	}
	if budgetMax < budgetMin {
		return nil, fmt.Errorf("budget_maximum must be >= budget_minimum")
	}

	projectType := normalizeProjectType(getString(args, "project_type"))
	hireme, _ := boolFromAny(args["hireme"])

	body := map[string]any{
		"title":       title,
		"description": description,
		"currency": map[string]any{
			"id": currencyID,
		},
		"budget": map[string]any{
			"minimum": budgetMin,
			"maximum": budgetMax,
		},
		"jobs": toProjectJobObjects(jobs),
	}

	if projectType == "hourly" {
		body["type"] = "HOURLY"
		hours, hasHours, err := getOptionalIntAtLeast(args, "hourly_commitment_hours", 1)
		if err != nil {
			return nil, err
		}
		interval := strings.ToUpper(strings.TrimSpace(getString(args, "hourly_commitment_interval")))
		if interval == "" {
			interval = "WEEK"
		}
		if interval != "WEEK" && interval != "MONTH" {
			return nil, fmt.Errorf("hourly_commitment_interval must be WEEK or MONTH")
		}
		if hasHours {
			body["hourly_project_info"] = map[string]any{
				"commitment": map[string]any{
					"hours":    hours,
					"interval": interval,
				},
			}
		}
	}

	if hireme {
		bidderID, err := getRequiredInt(args, "hireme_bidder_id")
		if err != nil {
			return nil, err
		}
		amount, hasAmount, err := getOptionalFloat(args, "hireme_bid_amount")
		if err != nil {
			return nil, err
		}
		if !hasAmount || amount <= 0 {
			return nil, fmt.Errorf("hireme_bid_amount must be provided and > 0 when hireme=true")
		}
		period, hasPeriod, err := getOptionalIntAtLeast(args, "hireme_bid_period", 1)
		if err != nil {
			return nil, err
		}
		if !hasPeriod {
			period = 1
		}
		body["hireme"] = true
		body["hireme_initial_bid"] = map[string]any{
			"bidder_id": bidderID,
			"amount":    amount,
			"period":    period,
		}
	}

	compact := true
	if parsed, has, err := getOptionalBool(args, "compact"); err != nil {
		return nil, err
	} else if has {
		compact = parsed
	}

	client, baseURL, err := configuredFreelancerClient()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	payload, meta, err := client.CreateProject(ctx, body, compact)
	if err != nil {
		return map[string]any{
			"status":      "error",
			"tool":        "client_create_project",
			"base_url":    baseURL,
			"http_status": meta.HTTPStatus,
			"request_id":  meta.RequestID,
			"error":       err.Error(),
			"raw":         payload,
		}, nil
	}

	result := mapOrNil(payload["result"])
	projectID := intFromAnyDefault(result["id"], 0)
	_ = rememberClientProject(userID, projectID, getString(result, "title"), getString(result, "type"))

	nextSteps := []any{
		"List bids with client_list_project_bids.",
		"Shortlist promising bids with client_shortlist_bid.",
		"Wait ~6 hours when possible before awarding, then call client_award_bid.",
	}

	response := map[string]any{
		"status":             "success",
		"tool":               "client_create_project",
		"base_url":           baseURL,
		"request_id":         meta.RequestID,
		"http_status":        meta.HTTPStatus,
		"project_id":         projectID,
		"project_title":      getString(result, "title"),
		"project_type":       strings.ToLower(getString(result, "type")),
		"owner_id":           intFromAnyDefault(result["owner_id"], 0),
		"hireme":             boolFromAnyDefault(result["hireme"], false),
		"next_steps":         nextSteps,
		"recommendation_utc": futureISO(int(recommendedBidWait.Seconds())),
		"roles": map[string]any{
			"client":     "creates projects, shortlists/awards bids, manages milestones, reviews freelancers",
			"freelancer": "bids on projects, delivers work, requests milestones, receives reviews",
		},
		"result": result,
	}

	if hiremeBid := mapOrNil(result["hireme_initial_bid"]); hiremeBid != nil {
		response["hireme_initial_bid"] = map[string]any{
			"bid_id":    intFromAnyDefault(hiremeBid["id"], 0),
			"bidder_id": intFromAnyDefault(hiremeBid["bidder_id"], 0),
			"amount":    hiremeBid["amount"],
			"period":    intFromAnyDefault(hiremeBid["period"], 0),
		}
	}

	return response, nil
}
