package user

import "fmt"

func GetProjectSearchStatus(args map[string]any) (map[string]any, error) {
	userID := getString(args, "user_id")
	runID := getString(args, "run_id")
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	if runID == "" {
		return nil, fmt.Errorf("run_id is required")
	}

	cursor := 0
	if parsed, has, err := getOptionalInt(args, "cursor"); has {
		if err != nil {
			return nil, fmt.Errorf("cursor must be an integer when provided")
		}
		if parsed < 0 {
			return nil, fmt.Errorf("cursor must be >= 0")
		}
		cursor = parsed
	}

	run, err := loadRunForUser(runID, userID)
	if err != nil {
		return nil, err
	}
	events := listOrEmpty(run["events"])
	safeCursor := cursor
	if safeCursor > len(events) {
		safeCursor = len(events)
	}
	status := getString(run, "status")

	return map[string]any{
		"run_id":           runID,
		"user_id":          userID,
		"status":           status,
		"is_terminal":      searchRunIsTerminal(status),
		"cancel_requested": boolFromAnyDefault(run["cancel_requested"], false),
		"created_at_utc":   run["created_at_utc"],
		"updated_at_utc":   run["updated_at_utc"],
		"completed_at_utc": valueOrNil(run["completed_at_utc"]),
		"expires_at_utc":   run["expires_at_utc"],
		"events":           events[safeCursor:],
		"next_cursor":      len(events),
		"error":            getString(run, "error"),
		"latest_stats":     mapOrNil(run["latest_stats"]),
	}, nil
}

func GetProjectSearchResults(args map[string]any) (map[string]any, error) {
	userID := getString(args, "user_id")
	runID := getString(args, "run_id")
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	if runID == "" {
		return nil, fmt.Errorf("run_id is required")
	}

	run, err := loadRunForUser(runID, userID)
	if err != nil {
		return nil, err
	}
	response := mapOrNil(run["latest_response"])
	if response == nil {
		response = map[string]any{}
	}

	return map[string]any{
		"run_id":           runID,
		"user_id":          userID,
		"status":           getString(run, "status"),
		"error":            getString(run, "error"),
		"created_at_utc":   run["created_at_utc"],
		"updated_at_utc":   run["updated_at_utc"],
		"completed_at_utc": valueOrNil(run["completed_at_utc"]),
		"results":          response,
		"stats":            mapOrNil(run["latest_stats"]),
	}, nil
}

func searchRunIsTerminal(status string) bool {
	s := getString(map[string]any{"status": status}, "status")
	return s == "completed" || s == "failed" || s == "cancelled"
}

func valueOrNil(value any) any {
	if text := stringFromAny(value); text != "" {
		return text
	}
	return nil
}
