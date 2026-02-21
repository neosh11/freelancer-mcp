package user

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/neosh11/freelancer-mcp/internal/freelancer"
)

func configuredFreelancerClient() (*freelancer.Client, string, error) {
	baseURL := getConfiguredBaseURL()
	token := getConfiguredToken()
	if token == "" {
		return nil, baseURL, fmt.Errorf("missing freelancer token: set FREELANCER_OAUTH_TOKEN or FLN_OAUTH_TOKEN")
	}
	return freelancer.NewClient(baseURL, token), baseURL, nil
}

func getRequiredInt(args map[string]any, key string) (int, error) {
	parsed, has, err := getOptionalInt(args, key)
	if err != nil {
		return 0, err
	}
	if !has {
		return 0, fmt.Errorf("%s is required", key)
	}
	if parsed < 1 {
		return 0, fmt.Errorf("%s must be >= 1", key)
	}
	return parsed, nil
}

func getOptionalIntAtLeast(args map[string]any, key string, min int) (int, bool, error) {
	parsed, has, err := getOptionalInt(args, key)
	if err != nil {
		return 0, true, err
	}
	if !has {
		return 0, false, nil
	}
	if parsed < min {
		return 0, true, fmt.Errorf("%s must be >= %d", key, min)
	}
	return parsed, true, nil
}

func getIntSliceRequired(args map[string]any, key string) ([]int, error) {
	values, err := getIntSlice(args, key)
	if err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return nil, fmt.Errorf("%s must include at least 1 item", key)
	}
	return values, nil
}

func toProjectJobObjects(jobIDs []int) []map[string]int {
	jobs := make([]map[string]int, 0, len(jobIDs))
	for _, id := range jobIDs {
		if id < 1 {
			continue
		}
		jobs = append(jobs, map[string]int{"id": id})
	}
	return jobs
}

func idsToAny(values []int) []any {
	out := make([]any, 0, len(values))
	for _, value := range values {
		out = append(out, value)
	}
	return out
}

func normalizeProjectType(value string) string {
	trimmed := strings.ToLower(strings.TrimSpace(value))
	if trimmed == "hourly" {
		return "hourly"
	}
	if trimmed == "fixed" {
		return "fixed"
	}
	return "fixed"
}

func parseRating(args map[string]any, key string, fallback int) (int, error) {
	parsed, has, err := getOptionalInt(args, key)
	if err != nil {
		return 0, err
	}
	if !has {
		return fallback, nil
	}
	if parsed < 1 || parsed > 5 {
		return 0, fmt.Errorf("%s must be between 1 and 5", key)
	}
	return parsed, nil
}

func formWithMembers(members []int) url.Values {
	form := url.Values{}
	for _, member := range members {
		if member < 1 {
			continue
		}
		form.Add("members[]", strconv.Itoa(member))
	}
	return form
}

func mapToQuery(args map[string]any, keys []string) url.Values {
	query := url.Values{}
	for _, key := range keys {
		value, ok := args[key]
		if !ok || value == nil {
			continue
		}
		switch key {
		case "limit", "offset", "cursor", "project_id", "thread_id", "milestone_id", "bid_id":
			if parsed, ok := intFromAny(value); ok {
				query.Set(key, strconv.Itoa(parsed))
			}
		default:
			text := strings.TrimSpace(fmt.Sprint(value))
			if text != "" {
				query.Set(key, text)
			}
		}
	}
	return query
}

func setQueryBool(query url.Values, key string, value bool) {
	if value {
		query.Set(key, "true")
		return
	}
	query.Set(key, "false")
}
