package user

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/neosh11/freelancer-mcp/internal/freelancer"
)

func executeSearchRun(runID string) {
	_ = updateRun(runID, func(run map[string]any) error {
		run["status"] = "running"
		appendRunEvent(run, "running", "Background search is running.", 5, nil)
		return nil
	})

	run, err := loadRunByID(runID)
	if err != nil {
		_ = updateRun(runID, func(record map[string]any) error {
			record["status"] = "failed"
			record["error"] = err.Error()
			record["completed_at_utc"] = utcNowISO()
			appendRunEvent(record, "failed", err.Error(), 100, nil)
			return nil
		})
		return
	}

	if runCancelled(runID) {
		_ = updateRun(runID, func(record map[string]any) error {
			record["status"] = "cancelled"
			record["error"] = ""
			record["completed_at_utc"] = utcNowISO()
			appendRunEvent(record, "cancelled", "Search run cancelled before execution.", 100, nil)
			return nil
		})
		return
	}

	query := mapOrNil(run["query"])
	if query == nil {
		_ = updateRun(runID, func(record map[string]any) error {
			record["status"] = "failed"
			record["error"] = "missing query payload"
			record["completed_at_utc"] = utcNowISO()
			appendRunEvent(record, "failed", "Missing query payload.", 100, nil)
			return nil
		})
		return
	}

	params := buildSearchParams(query)
	_ = updateRun(runID, func(record map[string]any) error {
		appendRunEvent(record, "requesting", "Submitting search request to Freelancer API.", 30, map[string]any{
			"query_params": paramsToMap(params),
		})
		return nil
	})

	baseURL := getConfiguredBaseURL()
	token := getConfiguredToken()
	client := freelancer.NewClient(baseURL, token)
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()

	payload, meta, err := client.SearchActiveProjects(ctx, params)
	if err != nil {
		_ = updateRun(runID, func(record map[string]any) error {
			record["status"] = "failed"
			record["error"] = err.Error()
			record["completed_at_utc"] = utcNowISO()
			appendRunEvent(record, "failed", err.Error(), 100, map[string]any{
				"http_status": meta.HTTPStatus,
				"request_id":  meta.RequestID,
			})
			return nil
		})
		return
	}
	if runCancelled(runID) {
		_ = updateRun(runID, func(record map[string]any) error {
			record["status"] = "cancelled"
			record["error"] = ""
			record["completed_at_utc"] = utcNowISO()
			appendRunEvent(record, "cancelled", "Search run cancelled after API response.", 100, map[string]any{
				"http_status": meta.HTTPStatus,
			})
			return nil
		})
		return
	}

	result := mapOrNil(payload["result"])
	projects := []any{}
	totalCount := 0
	if result != nil {
		projects = listOrEmpty(result["projects"])
		totalCount = intFromAnyDefault(result["total_count"], len(projects))
	}
	entries := normalizeProjects(projects)

	response := map[string]any{
		"status":         stringFromAny(payload["status"]),
		"request_id":     stringFromAny(payload["request_id"]),
		"projects":       entries,
		"total_count":    totalCount,
		"returned_count": len(entries),
		"meta": map[string]any{
			"http_status":        meta.HTTPStatus,
			"rate_limit_headers": meta.RateLimitHeaders,
			"attempt_count":      meta.AttemptCount,
			"base_url":           baseURL,
		},
	}

	_ = updateRun(runID, func(record map[string]any) error {
		if boolFromAnyDefault(record["cancel_requested"], false) {
			record["status"] = "cancelled"
			record["error"] = ""
			record["completed_at_utc"] = utcNowISO()
			appendRunEvent(record, "cancelled", "Search run cancelled before persisting results.", 100, nil)
			return nil
		}
		record["status"] = "completed"
		record["error"] = ""
		record["completed_at_utc"] = utcNowISO()
		record["latest_response"] = response
		record["latest_stats"] = map[string]any{
			"total_count":    totalCount,
			"returned_count": len(entries),
		}
		appendRunEvent(record, "completed", fmt.Sprintf("Search completed with %d projects returned.", len(entries)), 100, map[string]any{
			"total_count":    totalCount,
			"returned_count": len(entries),
			"request_id":     response["request_id"],
		})
		return nil
	})
}

func buildSearchParams(query map[string]any) url.Values {
	params := url.Values{}
	setScalarStringParam(params, "query", getString(query, "query"))
	setScalarStringParam(params, "sort_field", getString(query, "sort_field"))
	setScalarStringParam(params, "or_search_query", getString(query, "or_search_query"))
	addStringSliceParam(params, "project_types[]", getStringSliceMap(query, "project_types"))
	addIntSliceParam(params, "jobs[]", getIntSliceMap(query, "jobs"))
	addStringSliceParam(params, "countries[]", getStringSliceMap(query, "countries"))
	addStringSliceParam(params, "languages[]", getStringSliceMap(query, "languages"))
	setIntScalarParam(params, "limit", intFromAnyDefault(query["limit"], 20))
	setIntScalarParam(params, "offset", intFromAnyDefault(query["offset"], 0))
	setBoolFlagParam(params, "compact", boolFromAnyDefault(query["compact"], true))
	setBoolFlagParam(params, "full_description", boolFromAnyDefault(query["full_description"], false))
	setBoolFlagParam(params, "job_details", boolFromAnyDefault(query["job_details"], true))
	setBoolFlagParam(params, "user_details", boolFromAnyDefault(query["user_details"], true))
	setBoolFlagParam(params, "location_details", boolFromAnyDefault(query["location_details"], true))
	setDecimalParam(params, "min_price", query["min_price"])
	setDecimalParam(params, "max_price", query["max_price"])
	setDecimalParam(params, "min_hourly_rate", query["min_hourly_rate"])
	setDecimalParam(params, "max_hourly_rate", query["max_hourly_rate"])
	return params
}

func paramsToMap(values url.Values) map[string]any {
	out := map[string]any{}
	for key, rows := range values {
		if len(rows) == 1 {
			out[key] = rows[0]
			continue
		}
		items := make([]any, 0, len(rows))
		for _, row := range rows {
			items = append(items, row)
		}
		out[key] = items
	}
	return out
}

func normalizeProjects(items []any) []map[string]any {
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		obj := mapOrNil(item)
		if obj == nil {
			continue
		}
		project := map[string]any{
			"id":                  intFromAnyDefault(obj["id"], 0),
			"title":               getString(obj, "title"),
			"owner_id":            intFromAnyDefault(obj["owner_id"], 0),
			"seo_url":             getString(obj, "seo_url"),
			"preview_description": getString(obj, "preview_description"),
			"description":         getString(obj, "description"),
			"status":              getString(obj, "status"),
			"deleted":             boolFromAnyDefault(obj["deleted"], false),
			"type":                getString(obj, "type"),
			"bid_count":           intFromAnyDefault(obj["bid_count"], 0),
		}
		if currency := mapOrNil(obj["currency"]); currency != nil {
			project["currency"] = map[string]any{
				"id":   intFromAnyDefault(currency["id"], 0),
				"code": getString(currency, "code"),
				"sign": getString(currency, "sign"),
			}
		}
		if budget := mapOrNil(obj["budget"]); budget != nil {
			project["budget"] = map[string]any{
				"minimum": budget["minimum"],
				"maximum": budget["maximum"],
			}
		}
		jobs := listOrEmpty(obj["jobs"])
		slimJobs := make([]map[string]any, 0, len(jobs))
		for _, rawJob := range jobs {
			job := mapOrNil(rawJob)
			if job == nil {
				continue
			}
			slimJobs = append(slimJobs, map[string]any{
				"id":   intFromAnyDefault(job["id"], 0),
				"name": getString(job, "name"),
			})
		}
		if len(slimJobs) > 0 {
			project["jobs"] = slimJobs
		}
		out = append(out, project)
	}

	sort.SliceStable(out, func(i, j int) bool {
		left := strings.ToLower(strings.TrimSpace(getString(out[i], "title")))
		right := strings.ToLower(strings.TrimSpace(getString(out[j], "title")))
		if left == right {
			return intFromAnyDefault(out[i]["id"], 0) < intFromAnyDefault(out[j]["id"], 0)
		}
		return left < right
	})
	return out
}

func getStringSliceMap(m map[string]any, key string) []string {
	if m == nil {
		return nil
	}
	value, ok := m[key]
	if !ok || value == nil {
		return nil
	}
	switch typed := value.(type) {
	case []string:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			if trimmed := strings.TrimSpace(item); trimmed != "" {
				out = append(out, trimmed)
			}
		}
		return out
	case []any:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			if trimmed := strings.TrimSpace(fmt.Sprint(item)); trimmed != "" {
				out = append(out, trimmed)
			}
		}
		return out
	default:
		return nil
	}
}

func getIntSliceMap(m map[string]any, key string) []int {
	if m == nil {
		return nil
	}
	value, ok := m[key]
	if !ok || value == nil {
		return nil
	}
	switch typed := value.(type) {
	case []int:
		return typed
	case []any:
		out := make([]int, 0, len(typed))
		for _, item := range typed {
			if parsed, ok := intFromAny(item); ok {
				out = append(out, parsed)
			}
		}
		return out
	default:
		return nil
	}
}

func toAnySliceString(values []string) []any {
	out := make([]any, 0, len(values))
	for _, value := range values {
		out = append(out, value)
	}
	return out
}

func toAnySliceInt(values []int) []any {
	out := make([]any, 0, len(values))
	for _, value := range values {
		out = append(out, value)
	}
	return out
}

func boolFromAnyDefault(value any, fallback bool) bool {
	parsed, ok := boolFromAny(value)
	if !ok {
		return fallback
	}
	return parsed
}

func setScalarStringParam(values url.Values, key, value string) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return
	}
	values.Set(key, trimmed)
}

func addStringSliceParam(values url.Values, key string, items []string) {
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			values.Add(key, trimmed)
		}
	}
}

func addIntSliceParam(values url.Values, key string, items []int) {
	for _, item := range items {
		values.Add(key, strconv.Itoa(item))
	}
}

func setIntScalarParam(values url.Values, key string, value int) {
	if value < 0 {
		return
	}
	values.Set(key, strconv.Itoa(value))
}

func setBoolFlagParam(values url.Values, key string, on bool) {
	if on {
		values.Set(key, "true")
	}
}

func setDecimalParam(values url.Values, key string, value any) {
	switch typed := value.(type) {
	case float64:
		values.Set(key, strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.4f", typed), "0"), "."))
	case int:
		values.Set(key, strconv.Itoa(typed))
	case int64:
		values.Set(key, strconv.FormatInt(typed, 10))
	case string:
		trimmed := strings.TrimSpace(typed)
		if trimmed != "" {
			values.Set(key, trimmed)
		}
	}
}
