package user

import (
	"fmt"
	"sort"
)

func loadPreferencesStore() map[string]any {
	return loadJSONMap(userPreferencesPath(), map[string]any{"users": map[string]any{}})
}

func savePreferencesStore(data map[string]any) error {
	return saveJSONMap(userPreferencesPath(), data)
}

func SetUserPreferences(args map[string]any) (map[string]any, error) {
	userID := getString(args, "user_id")
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}

	jobs, err := getIntSlice(args, "jobs")
	if err != nil {
		return nil, err
	}
	projectTypes := getStringSlice(args, "project_types")
	countries := getStringSlice(args, "countries")
	languages := getStringSlice(args, "languages")

	limit, hasLimit, err := getOptionalInt(args, "limit")
	if err != nil {
		return nil, err
	}
	if hasLimit {
		if limit < 1 {
			return nil, fmt.Errorf("limit must be >= 1")
		}
		if limit > 100 {
			limit = 100
		}
	}

	compact, hasCompact, err := getOptionalBool(args, "compact")
	if err != nil {
		return nil, err
	}
	fullDescription, hasFullDescription, err := getOptionalBool(args, "full_description")
	if err != nil {
		return nil, err
	}
	jobDetails, hasJobDetails, err := getOptionalBool(args, "job_details")
	if err != nil {
		return nil, err
	}
	userDetails, hasUserDetails, err := getOptionalBool(args, "user_details")
	if err != nil {
		return nil, err
	}
	locationDetails, hasLocationDetails, err := getOptionalBool(args, "location_details")
	if err != nil {
		return nil, err
	}

	prefs := map[string]any{
		"user_id":        userID,
		"updated_at_utc": utcNowISO(),
	}
	if _, ok := args["default_query"]; ok {
		prefs["default_query"] = getString(args, "default_query")
	}
	if projectTypes != nil {
		prefs["project_types"] = projectTypes
	}
	if jobs != nil {
		prefs["jobs"] = jobs
	}
	if countries != nil {
		prefs["countries"] = countries
	}
	if languages != nil {
		prefs["languages"] = languages
	}
	if _, ok := args["sort_field"]; ok {
		prefs["sort_field"] = getString(args, "sort_field")
	}
	if hasLimit {
		prefs["limit"] = limit
	}
	if hasCompact {
		prefs["compact"] = compact
	}
	if hasFullDescription {
		prefs["full_description"] = fullDescription
	}
	if hasJobDetails {
		prefs["job_details"] = jobDetails
	}
	if hasUserDetails {
		prefs["user_details"] = userDetails
	}
	if hasLocationDetails {
		prefs["location_details"] = locationDetails
	}

	if err := withJSONStore(userPreferencesPath(), map[string]any{"users": map[string]any{}}, true, func(store map[string]any) error {
		users := ensureUsersMap(store)
		users[userID] = prefs
		return nil
	}); err != nil {
		return nil, err
	}

	return map[string]any{
		"status":           "ok",
		"user_id":          userID,
		"preferences":      prefs,
		"preferences_path": userPreferencesPath(),
	}, nil
}

func GetUserPreferences(args map[string]any) (map[string]any, error) {
	userID := getString(args, "user_id")
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	store := loadPreferencesStore()
	users := getUsersMap(store)
	entry := mapOrNil(users[userID])
	if entry == nil {
		return map[string]any{
			"status":           "ok",
			"user_id":          userID,
			"preferences":      map[string]any{},
			"preferences_path": userPreferencesPath(),
		}, nil
	}

	return map[string]any{
		"status":           "ok",
		"user_id":          userID,
		"preferences":      entry,
		"preferences_path": userPreferencesPath(),
	}, nil
}

func mergedPreferencesWithArgs(userID string, args map[string]any) (map[string]any, error) {
	store := loadPreferencesStore()
	users := getUsersMap(store)
	prefs := cloneOrEmptyMap(mapOrNil(users[userID]))
	if prefs == nil {
		prefs = map[string]any{}
	}

	overrides := map[string]any{}
	for _, key := range []string{
		"query", "default_query", "sort_field", "or_search_query",
		"project_types", "jobs", "countries", "languages",
		"limit", "offset", "compact", "full_description",
		"job_details", "user_details", "location_details",
		"min_price", "max_price", "min_hourly_rate", "max_hourly_rate",
	} {
		if value, ok := args[key]; ok && value != nil {
			overrides[key] = value
		}
	}
	keys := make([]string, 0, len(overrides))
	for key := range overrides {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		prefs[key] = overrides[key]
	}

	if value, ok := prefs["default_query"]; ok {
		if _, hasQuery := prefs["query"]; !hasQuery && stringFromAny(value) != "" {
			prefs["query"] = value
		}
	}
	return prefs, nil
}
