package user

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gofrs/flock"

	"github.com/neosh11/freelancer-mcp/internal/config"
)

func userPreferencesPath() string {
	if override := strings.TrimSpace(os.Getenv("FREELANCER_USER_PREFS_PATH")); override != "" {
		return override
	}
	return config.UserPreferencesPath()
}

func searchRunsPath() string {
	if override := strings.TrimSpace(os.Getenv("FREELANCER_SEARCH_RUNS_PATH")); override != "" {
		return override
	}
	return config.SearchRunsPath()
}

func clientOpsPath() string {
	if override := strings.TrimSpace(os.Getenv("FREELANCER_CLIENT_OPS_PATH")); override != "" {
		return override
	}
	return config.ClientOpsPath()
}

func withStoreFileLock(path string, fn func() error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	lock := flock.New(config.LockPathFor(path))
	locked, err := lock.TryLock()
	if err != nil {
		return err
	}
	if !locked {
		if err := lock.Lock(); err != nil {
			return err
		}
	}
	defer func() {
		_ = lock.Unlock()
	}()
	return fn()
}

func loadJSONMap(path string, fallback map[string]any) map[string]any {
	out := cloneOrEmptyMap(fallback)
	_ = withStoreFileLock(path, func() error {
		raw, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				out = cloneOrEmptyMap(fallback)
				return nil
			}
			out = cloneOrEmptyMap(fallback)
			return nil
		}
		var parsed map[string]any
		if err := json.Unmarshal(raw, &parsed); err != nil {
			out = cloneOrEmptyMap(fallback)
			return nil
		}
		if parsed == nil {
			out = cloneOrEmptyMap(fallback)
			return nil
		}
		out = parsed
		return nil
	})
	return out
}

func saveJSONMap(path string, data map[string]any) error {
	return withStoreFileLock(path, func() error {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		raw, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			return err
		}
		return os.WriteFile(path, raw, 0o644)
	})
}

func withJSONStore(path string, fallback map[string]any, write bool, fn func(store map[string]any) error) error {
	return withStoreFileLock(path, func() error {
		store := cloneOrEmptyMap(fallback)
		raw, err := os.ReadFile(path)
		if err == nil {
			var parsed map[string]any
			if unmarshalErr := json.Unmarshal(raw, &parsed); unmarshalErr == nil && parsed != nil {
				store = parsed
			}
		} else if !os.IsNotExist(err) {
			return err
		}

		if err := fn(store); err != nil {
			return err
		}
		if !write {
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		encoded, err := json.MarshalIndent(store, "", "  ")
		if err != nil {
			return err
		}
		return os.WriteFile(path, encoded, 0o644)
	})
}

func cloneOrEmptyMap(value map[string]any) map[string]any {
	if value == nil {
		return map[string]any{}
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return map[string]any{}
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return map[string]any{}
	}
	if out == nil {
		return map[string]any{}
	}
	return out
}

func mapOrNil(value any) map[string]any {
	if typed, ok := value.(map[string]any); ok {
		return typed
	}
	return nil
}

func listOrEmpty(value any) []any {
	switch typed := value.(type) {
	case []any:
		return typed
	case []map[string]any:
		out := make([]any, 0, len(typed))
		for _, item := range typed {
			out = append(out, item)
		}
		return out
	case []string:
		out := make([]any, 0, len(typed))
		for _, item := range typed {
			out = append(out, item)
		}
		return out
	}
	return []any{}
}

func stringFromAny(value any) string {
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	default:
		return strings.TrimSpace(fmt.Sprint(typed))
	}
}

func intFromAny(value any) (int, bool) {
	switch typed := value.(type) {
	case int:
		return typed, true
	case int64:
		return int(typed), true
	case float64:
		return int(typed), true
	case json.Number:
		n, err := typed.Int64()
		if err != nil {
			return 0, false
		}
		return int(n), true
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(typed))
		if err != nil {
			return 0, false
		}
		return parsed, true
	default:
		return 0, false
	}
}

func boolFromAny(value any) (bool, bool) {
	switch typed := value.(type) {
	case bool:
		return typed, true
	case string:
		parsed, err := strconv.ParseBool(strings.TrimSpace(typed))
		if err != nil {
			return false, false
		}
		return parsed, true
	default:
		return false, false
	}
}

func getOptionalInt(args map[string]any, key string) (int, bool, error) {
	value, ok := args[key]
	if !ok || value == nil {
		return 0, false, nil
	}
	parsed, ok := intFromAny(value)
	if !ok {
		return 0, true, fmt.Errorf("%s must be an integer", key)
	}
	return parsed, true, nil
}

func getOptionalFloat(args map[string]any, key string) (float64, bool, error) {
	value, ok := args[key]
	if !ok || value == nil {
		return 0, false, nil
	}
	switch typed := value.(type) {
	case float64:
		return typed, true, nil
	case int:
		return float64(typed), true, nil
	case int64:
		return float64(typed), true, nil
	case json.Number:
		f, err := typed.Float64()
		if err != nil {
			return 0, true, fmt.Errorf("%s must be numeric", key)
		}
		return f, true, nil
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(typed), 64)
		if err != nil {
			return 0, true, fmt.Errorf("%s must be numeric", key)
		}
		return f, true, nil
	default:
		return 0, true, fmt.Errorf("%s must be numeric", key)
	}
}

func getOptionalBool(args map[string]any, key string) (bool, bool, error) {
	value, ok := args[key]
	if !ok || value == nil {
		return false, false, nil
	}
	parsed, ok := boolFromAny(value)
	if !ok {
		return false, true, fmt.Errorf("%s must be a boolean", key)
	}
	return parsed, true, nil
}

func getString(args map[string]any, key string) string {
	value, ok := args[key]
	if !ok || value == nil {
		return ""
	}
	return stringFromAny(value)
}

func getStringSlice(args map[string]any, key string) []string {
	value, ok := args[key]
	if !ok || value == nil {
		return nil
	}
	arr, ok := value.([]any)
	if !ok {
		if arrStr, ok := value.([]string); ok {
			out := make([]string, 0, len(arrStr))
			for _, item := range arrStr {
				trim := strings.TrimSpace(item)
				if trim != "" {
					out = append(out, trim)
				}
			}
			return out
		}
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		text := strings.TrimSpace(fmt.Sprint(item))
		if text != "" {
			out = append(out, text)
		}
	}
	return out
}

func getIntSlice(args map[string]any, key string) ([]int, error) {
	value, ok := args[key]
	if !ok || value == nil {
		return nil, nil
	}
	switch typed := value.(type) {
	case []int:
		out := make([]int, 0, len(typed))
		for _, item := range typed {
			out = append(out, item)
		}
		return out, nil
	case []any:
		out := make([]int, 0, len(typed))
		for _, item := range typed {
			parsed, ok := intFromAny(item)
			if !ok {
				return nil, fmt.Errorf("%s must be an array of integers", key)
			}
			out = append(out, parsed)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("%s must be an array of integers", key)
	}
}

func optionalBoolValue(args map[string]any, key string, fallback bool) (bool, error) {
	parsed, has, err := getOptionalBool(args, key)
	if err != nil {
		return false, err
	}
	if !has {
		return fallback, nil
	}
	return parsed, nil
}

func ensureUsersMap(data map[string]any) map[string]any {
	users := mapOrNil(data["users"])
	if users == nil {
		users = map[string]any{}
		data["users"] = users
	}
	return users
}

func getUsersMap(data map[string]any) map[string]any {
	users := mapOrNil(data["users"])
	if users == nil {
		return map[string]any{}
	}
	return users
}
