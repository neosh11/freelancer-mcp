package user

import "fmt"

func CancelProjectSearch(args map[string]any) (map[string]any, error) {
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
	status := getString(run, "status")
	if searchRunIsTerminal(status) {
		return map[string]any{
			"run_id":  runID,
			"user_id": userID,
			"status":  status,
			"message": "Run is already terminal.",
		}, nil
	}

	if err := updateRun(runID, func(run map[string]any) error {
		run["cancel_requested"] = true
		run["status"] = "cancelled"
		run["completed_at_utc"] = utcNowISO()
		appendRunEvent(run, "cancelled", "Cancellation requested by user.", 100, nil)
		return nil
	}); err != nil {
		return nil, err
	}

	return map[string]any{
		"run_id":  runID,
		"user_id": userID,
		"status":  "cancelled",
	}, nil
}
