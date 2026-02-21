package user

import "fmt"

func StartProjectSearch(args map[string]any) (map[string]any, error) {
	userID := getString(args, "user_id")
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}

	merged, err := mergedPreferencesWithArgs(userID, args)
	if err != nil {
		return nil, err
	}
	query := getString(merged, "query")
	if query == "" {
		return nil, fmt.Errorf("query is required")
	}

	limit := intFromAnyDefault(merged["limit"], 20)
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset := intFromAnyDefault(merged["offset"], 0)
	if offset < 0 {
		offset = 0
	}

	runID := newRunID()
	createdAt := utcNowISO()
	expiresAt := futureISO(searchRunTTLSeconds())
	runQuery := map[string]any{
		"user_id":          userID,
		"query":            query,
		"project_types":    toAnySliceString(getStringSliceMap(merged, "project_types")),
		"jobs":             toAnySliceInt(getIntSliceMap(merged, "jobs")),
		"countries":        toAnySliceString(getStringSliceMap(merged, "countries")),
		"languages":        toAnySliceString(getStringSliceMap(merged, "languages")),
		"sort_field":       getString(merged, "sort_field"),
		"or_search_query":  getString(merged, "or_search_query"),
		"limit":            limit,
		"offset":           offset,
		"compact":          boolFromAnyDefault(merged["compact"], true),
		"full_description": boolFromAnyDefault(merged["full_description"], false),
		"job_details":      boolFromAnyDefault(merged["job_details"], true),
		"user_details":     boolFromAnyDefault(merged["user_details"], true),
		"location_details": boolFromAnyDefault(merged["location_details"], true),
		"min_price":        merged["min_price"],
		"max_price":        merged["max_price"],
		"min_hourly_rate":  merged["min_hourly_rate"],
		"max_hourly_rate":  merged["max_hourly_rate"],
	}

	run := map[string]any{
		"run_id":           runID,
		"status":           "pending",
		"created_at_utc":   createdAt,
		"updated_at_utc":   createdAt,
		"completed_at_utc": "",
		"expires_at_utc":   expiresAt,
		"cancel_requested": false,
		"error":            "",
		"next_event_id":    0,
		"events":           []any{},
		"query":            runQuery,
		"latest_response":  map[string]any{},
		"latest_stats":     map[string]any{},
	}
	appendRunEvent(run, "started", "Background project search started.", 0, nil)

	if err := withSearchRunStore(true, func(store map[string]any) error {
		runs := mapOrNil(store["runs"])
		if runs == nil {
			runs = map[string]any{}
		}
		runs[runID] = run
		store["runs"] = runs
		return nil
	}); err != nil {
		return nil, err
	}

	go executeSearchRun(runID)
	return map[string]any{
		"run_id":           runID,
		"status":           "pending",
		"user_id":          userID,
		"created_at_utc":   createdAt,
		"expires_at_utc":   expiresAt,
		"next_cursor":      intFromAnyDefault(run["next_event_id"], 0),
		"search_runs_path": searchRunsPath(),
		"poll_tool":        "get_project_search_status",
		"results_tool":     "get_project_search_results",
		"cancel_tool":      "cancel_project_search",
	}, nil
}
