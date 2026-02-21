package user

import (
	"fmt"
	"strconv"
	"sync"
	"time"
)

const recommendedBidWait = 6 * time.Hour

var clientOpsStoreMu sync.Mutex

func loadClientOpsStore() map[string]any {
	return loadJSONMap(clientOpsPath(), map[string]any{
		"projects": map[string]any{},
		"threads":  map[string]any{},
	})
}

func saveClientOpsStore(data map[string]any) error {
	return saveJSONMap(clientOpsPath(), data)
}

func withClientOpsStore(write bool, fn func(store map[string]any) error) error {
	clientOpsStoreMu.Lock()
	defer clientOpsStoreMu.Unlock()

	store := loadClientOpsStore()
	if err := fn(store); err != nil {
		return err
	}
	if write {
		if err := saveClientOpsStore(store); err != nil {
			return err
		}
	}
	return nil
}

func rememberClientProject(userID string, projectID int, title string, projectType string) error {
	if projectID < 1 {
		return fmt.Errorf("invalid project id")
	}
	return withClientOpsStore(true, func(store map[string]any) error {
		projects := mapOrNil(store["projects"])
		if projects == nil {
			projects = map[string]any{}
		}
		projects[strconv.Itoa(projectID)] = map[string]any{
			"project_id":       projectID,
			"user_id":          userID,
			"title":            title,
			"project_type":     projectType,
			"created_at_utc":   utcNowISO(),
			"updated_at_utc":   utcNowISO(),
			"recommended_wait": int(recommendedBidWait.Seconds()),
		}
		store["projects"] = projects
		return nil
	})
}

func loadClientProject(projectID int) (map[string]any, bool, error) {
	if projectID < 1 {
		return nil, false, fmt.Errorf("invalid project id")
	}
	var out map[string]any
	err := withClientOpsStore(false, func(store map[string]any) error {
		projects := mapOrNil(store["projects"])
		if projects == nil {
			return nil
		}
		record := mapOrNil(projects[strconv.Itoa(projectID)])
		if record == nil {
			return nil
		}
		out = cloneOrEmptyMap(record)
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	if out == nil {
		return nil, false, nil
	}
	return out, true, nil
}

func recommendedAwardAt(record map[string]any) (time.Time, bool) {
	if record == nil {
		return time.Time{}, false
	}
	createdText := getString(record, "created_at_utc")
	if createdText == "" {
		return time.Time{}, false
	}
	createdAt, err := time.Parse(time.RFC3339, createdText)
	if err != nil {
		return time.Time{}, false
	}
	return createdAt.Add(recommendedBidWait), true
}

func waitRecommendation(record map[string]any) (remaining time.Duration, required bool, recommendedAt string) {
	target, ok := recommendedAwardAt(record)
	if !ok {
		return 0, false, ""
	}
	now := time.Now().UTC()
	if now.After(target) || now.Equal(target) {
		return 0, false, target.Format(time.RFC3339)
	}
	return target.Sub(now), true, target.Format(time.RFC3339)
}

func rememberProjectThread(userID string, projectID int, threadID int, members []int) error {
	if projectID < 1 || threadID < 1 {
		return fmt.Errorf("invalid project or thread id")
	}
	return withClientOpsStore(true, func(store map[string]any) error {
		threads := mapOrNil(store["threads"])
		if threads == nil {
			threads = map[string]any{}
		}
		threadMembers := make([]any, 0, len(members))
		for _, member := range members {
			threadMembers = append(threadMembers, member)
		}
		threads[strconv.Itoa(projectID)] = map[string]any{
			"project_id":     projectID,
			"thread_id":      threadID,
			"members":        threadMembers,
			"user_id":        userID,
			"updated_at_utc": utcNowISO(),
		}
		store["threads"] = threads
		return nil
	})
}
