package config

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/gofrs/flock"
)

type ServerSettings struct {
	BaseURL        string   `json:"base_url"`
	BlockedTools   []string `json:"blocked_tools"`
	LockedSettings []string `json:"locked_settings"`
	UpdatedAtUTC   string   `json:"updated_at_utc"`
}

func defaultServerSettings() ServerSettings {
	return ServerSettings{
		BaseURL:      "https://www.freelancer.com",
		BlockedTools: []string{},
		LockedSettings: []string{
			"pat_token_value",
		},
		UpdatedAtUTC: time.Now().UTC().Format(time.RFC3339),
	}
}

func normalizeBaseURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "https://www.freelancer.com"
	}
	trimmed = strings.TrimRight(trimmed, "/")
	if !strings.HasPrefix(strings.ToLower(trimmed), "http://") && !strings.HasPrefix(strings.ToLower(trimmed), "https://") {
		trimmed = "https://" + trimmed
	}
	return trimmed
}

func normalizeStringSet(values []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		normalized := strings.TrimSpace(value)
		if normalized == "" {
			continue
		}
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		out = append(out, normalized)
	}
	sort.Strings(out)
	return out
}

func normalizeServerSettings(input ServerSettings) ServerSettings {
	out := input
	out.BaseURL = normalizeBaseURL(out.BaseURL)
	out.BlockedTools = normalizeStringSet(out.BlockedTools)
	out.LockedSettings = normalizeStringSet(out.LockedSettings)
	if strings.TrimSpace(out.UpdatedAtUTC) == "" {
		out.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
	}
	return out
}

func withSettingsLock(fn func() error) error {
	if err := EnsureConfigDir(); err != nil {
		return err
	}
	lock := flock.New(LockPathFor(ServerSettingsPath()))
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

func loadServerSettingsUnlocked() (ServerSettings, error) {
	fallback := defaultServerSettings()
	raw, err := os.ReadFile(ServerSettingsPath())
	if err != nil {
		if os.IsNotExist(err) {
			return fallback, nil
		}
		return fallback, err
	}
	var parsed ServerSettings
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return fallback, err
	}
	return normalizeServerSettings(parsed), nil
}

func saveServerSettingsUnlocked(settings ServerSettings) error {
	if err := EnsureConfigDir(); err != nil {
		return err
	}
	settings.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
	settings = normalizeServerSettings(settings)
	raw, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(ServerSettingsPath(), raw, 0o644)
}

func LoadServerSettings() (ServerSettings, error) {
	var out ServerSettings
	err := withSettingsLock(func() error {
		settings, err := loadServerSettingsUnlocked()
		if err != nil {
			return err
		}
		out = settings
		return nil
	})
	if err != nil {
		return defaultServerSettings(), err
	}
	return out, nil
}

func SaveServerSettings(settings ServerSettings) error {
	return withSettingsLock(func() error {
		current, err := loadServerSettingsUnlocked()
		if err != nil {
			return err
		}

		lockedFields := map[string]struct{}{}
		for _, field := range current.LockedSettings {
			lockedFields[strings.TrimSpace(field)] = struct{}{}
		}
		if _, locked := lockedFields["base_url"]; locked {
			settings.BaseURL = current.BaseURL
		}
		if _, locked := lockedFields["blocked_tools"]; locked {
			settings.BlockedTools = current.BlockedTools
		}
		if _, locked := lockedFields["locked_settings"]; locked {
			settings.LockedSettings = current.LockedSettings
		}
		if len(settings.LockedSettings) == 0 {
			settings.LockedSettings = current.LockedSettings
		}

		settings = normalizeServerSettings(settings)
		if settings.BaseURL == "" {
			return fmt.Errorf("base_url must not be empty")
		}
		return saveServerSettingsUnlocked(settings)
	})
}

func IsToolBlocked(tool string) (bool, error) {
	settings, err := LoadServerSettings()
	if err != nil {
		return false, err
	}
	needle := strings.TrimSpace(tool)
	if needle == "" {
		return false, nil
	}
	for _, blocked := range settings.BlockedTools {
		if blocked == needle {
			return true, nil
		}
	}
	return false, nil
}

func DescribeRuntimeConfig() map[string]any {
	settings, err := LoadServerSettings()
	if err != nil {
		settings = defaultServerSettings()
	}
	return map[string]any{
		"config_dir":           ConfigDir(),
		"server_settings_path": ServerSettingsPath(),
		"base_url":             settings.BaseURL,
		"blocked_tools":        settings.BlockedTools,
		"locked_settings":      settings.LockedSettings,
	}
}
