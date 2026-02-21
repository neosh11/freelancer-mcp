package user

import (
	"context"
	"fmt"
	"time"

	"github.com/neosh11/freelancer-mcp/internal/freelancer"
)

func GetUserReadiness(args map[string]any) (map[string]any, error) {
	userID := getString(args, "user_id")
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}

	baseURL := getConfiguredBaseURL()
	token := getConfiguredToken()
	if token == "" {
		return map[string]any{
			"user_id": userID,
			"ready":   false,
			"checks": map[string]any{
				"token_configured": false,
				"base_url":         baseURL,
			},
			"guidance": []any{
				"Set FREELANCER_OAUTH_TOKEN (or FLN_OAUTH_TOKEN).",
				"For sandbox PATs, use FREELANCER_BASE_URL=https://www.freelancer-sandbox.com.",
			},
		}, nil
	}

	client := freelancer.NewClient(baseURL, token)
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	payload, meta, err := client.GetSelf(ctx)
	if err != nil {
		return map[string]any{
			"user_id": userID,
			"ready":   false,
			"checks": map[string]any{
				"token_configured": true,
				"auth_valid":       false,
				"base_url":         baseURL,
				"http_status":      meta.HTTPStatus,
				"request_id":       meta.RequestID,
			},
			"error": err.Error(),
		}, nil
	}

	result := mapOrNil(payload["result"])
	return map[string]any{
		"user_id": userID,
		"ready":   true,
		"checks": map[string]any{
			"token_configured": true,
			"auth_valid":       true,
			"base_url":         baseURL,
			"http_status":      meta.HTTPStatus,
			"request_id":       meta.RequestID,
		},
		"self": map[string]any{
			"id":       intFromAnyDefault(result["id"], 0),
			"username": getString(result, "username"),
		},
	}, nil
}
