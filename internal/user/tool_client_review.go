package user

import (
	"context"
	"fmt"
	"strings"
	"time"
)

func ClientPostFreelancerReview(args map[string]any) (map[string]any, error) {
	userID := getString(args, "user_id")
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	projectID, err := getRequiredInt(args, "project_id")
	if err != nil {
		return nil, err
	}
	toUserID, err := getRequiredInt(args, "to_user_id")
	if err != nil {
		return nil, err
	}
	comment := strings.TrimSpace(getString(args, "comment"))
	if comment == "" {
		return nil, fmt.Errorf("comment is required")
	}

	projectType := strings.ToLower(strings.TrimSpace(getString(args, "project_type")))
	if projectType == "" {
		projectType = "fixed"
	}
	if projectType != "fixed" && projectType != "hourly" {
		return nil, fmt.Errorf("project_type must be fixed or hourly")
	}

	communication, err := parseRating(args, "rating_communication", 5)
	if err != nil {
		return nil, err
	}
	quality, err := parseRating(args, "rating_quality", 5)
	if err != nil {
		return nil, err
	}
	expertise, err := parseRating(args, "rating_expertise", 5)
	if err != nil {
		return nil, err
	}
	hireAgain, err := parseRating(args, "rating_hire_again", 5)
	if err != nil {
		return nil, err
	}
	professionalism, err := parseRating(args, "rating_professionalism", 5)
	if err != nil {
		return nil, err
	}
	onTime, err := parseRating(args, "rating_on_time", 5)
	if err != nil {
		return nil, err
	}
	onBudget, err := parseRating(args, "rating_on_budget", 5)
	if err != nil {
		return nil, err
	}

	body := map[string]any{
		"review_type":              "project",
		"project_type":             projectType,
		"role":                     "freelancer",
		"project_id":               projectID,
		"to_user_id":               toUserID,
		"comment":                  comment,
		"internal_private_message": getString(args, "internal_private_message"),
		"reputation_data": map[string]any{
			"category_ratings": map[string]any{
				"communication":   communication,
				"quality":         quality,
				"expertise":       expertise,
				"hire_again":      hireAgain,
				"professionalism": professionalism,
			},
			"on_time":   onTime,
			"on_budget": onBudget,
		},
	}

	client, baseURL, err := configuredFreelancerClient()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()

	payload, meta, err := client.CreateReview(ctx, body)
	if err != nil {
		return map[string]any{
			"status":      "error",
			"tool":        "client_post_freelancer_review",
			"base_url":    baseURL,
			"project_id":  projectID,
			"to_user_id":  toUserID,
			"http_status": meta.HTTPStatus,
			"request_id":  meta.RequestID,
			"error":       err.Error(),
			"raw":         payload,
		}, nil
	}

	return map[string]any{
		"status":      "success",
		"tool":        "client_post_freelancer_review",
		"base_url":    baseURL,
		"project_id":  projectID,
		"to_user_id":  toUserID,
		"request_id":  meta.RequestID,
		"http_status": meta.HTTPStatus,
		"result":      payload["result"],
	}, nil
}
