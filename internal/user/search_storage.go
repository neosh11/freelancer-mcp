package user

import (
	"fmt"
	"sync"
)

var searchRunStoreMu sync.Mutex

func loadSearchRuns() map[string]any {
	return loadJSONMap(searchRunsPath(), map[string]any{"runs": map[string]any{}})
}

func saveSearchRuns(data map[string]any) error {
	return saveJSONMap(searchRunsPath(), data)
}

func withSearchRunStore(write bool, fn func(store map[string]any) error) error {
	searchRunStoreMu.Lock()
	defer searchRunStoreMu.Unlock()

	store := loadSearchRuns()
	if err := fn(store); err != nil {
		return err
	}
	if write {
		if err := saveSearchRuns(store); err != nil {
			return err
		}
	}
	return nil
}

func appendRunEvent(run map[string]any, phase, detail string, pct float64, payload map[string]any) {
	next := intFromAnyDefault(run["next_event_id"], 0)
	event := map[string]any{
		"id":           next,
		"at_utc":       utcNowISO(),
		"phase":        phase,
		"detail":       detail,
		"progress_pct": pct,
		"payload":      payload,
	}
	events := listOrEmpty(run["events"])
	events = append(events, event)
	run["events"] = events
	run["next_event_id"] = next + 1
	run["updated_at_utc"] = utcNowISO()
}

func intFromAnyDefault(value any, fallback int) int {
	parsed, ok := intFromAny(value)
	if !ok {
		return fallback
	}
	return parsed
}

func loadRunByID(runID string) (map[string]any, error) {
	var out map[string]any
	err := withSearchRunStore(false, func(store map[string]any) error {
		runs := mapOrNil(store["runs"])
		if runs == nil {
			return fmt.Errorf("unknown run_id '%s'", runID)
		}
		raw := mapOrNil(runs[runID])
		if raw == nil {
			return fmt.Errorf("unknown run_id '%s'", runID)
		}
		out = cloneOrEmptyMap(raw)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func loadRunForUser(runID, userID string) (map[string]any, error) {
	run, err := loadRunByID(runID)
	if err != nil {
		return nil, err
	}
	query := mapOrNil(run["query"])
	if query == nil || getString(query, "user_id") != userID {
		return nil, fmt.Errorf("run_id does not belong to this user_id")
	}
	return run, nil
}

func updateRun(runID string, fn func(run map[string]any) error) error {
	return withSearchRunStore(true, func(store map[string]any) error {
		runs := mapOrNil(store["runs"])
		if runs == nil {
			return fmt.Errorf("unknown run_id '%s'", runID)
		}
		run := mapOrNil(runs[runID])
		if run == nil {
			return fmt.Errorf("unknown run_id '%s'", runID)
		}
		if err := fn(run); err != nil {
			return err
		}
		run["updated_at_utc"] = utcNowISO()
		runs[runID] = run
		store["runs"] = runs
		return nil
	})
}

func runCancelled(runID string) bool {
	cancelRequested := false
	_ = withSearchRunStore(false, func(store map[string]any) error {
		runs := mapOrNil(store["runs"])
		run := mapOrNil(runs[runID])
		if run != nil {
			cancelRequested, _ = boolFromAny(run["cancel_requested"])
		}
		return nil
	})
	return cancelRequested
}
