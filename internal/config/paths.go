package config

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const appFolderName = "freelancer-mcp"

var (
	configDirMu       sync.RWMutex
	configDirOverride string
)

func SetConfigDirForTests(path string) func() {
	configDirMu.Lock()
	prev := configDirOverride
	configDirOverride = strings.TrimSpace(path)
	configDirMu.Unlock()
	return func() {
		configDirMu.Lock()
		configDirOverride = prev
		configDirMu.Unlock()
	}
}

func ConfigDir() string {
	configDirMu.RLock()
	override := strings.TrimSpace(configDirOverride)
	configDirMu.RUnlock()
	if override != "" {
		return override
	}

	if fromEnv := strings.TrimSpace(os.Getenv("FREELANCER_CONFIG_DIR")); fromEnv != "" {
		return fromEnv
	}

	return filepath.Join(userConfigRoot(), appFolderName)
}

func EnsureConfigDir() error {
	return os.MkdirAll(ConfigDir(), 0o755)
}

func UserPreferencesPath() string {
	return filepath.Join(ConfigDir(), "user_preferences.json")
}

func SearchRunsPath() string {
	return filepath.Join(ConfigDir(), "search_runs.json")
}

func ClientOpsPath() string {
	return filepath.Join(ConfigDir(), "client_ops.json")
}

func ServerSettingsPath() string {
	return filepath.Join(ConfigDir(), "server_settings.json")
}

func UIStatePath() string {
	return filepath.Join(ConfigDir(), "ui_state.json")
}

func LockPathFor(path string) string {
	return path + ".lock"
}

func userConfigRoot() string {
	userConfigDir, err := os.UserConfigDir()
	if err == nil && strings.TrimSpace(userConfigDir) != "" {
		return userConfigDir
	}
	cwd, cwdErr := os.Getwd()
	if cwdErr == nil && strings.TrimSpace(cwd) != "" {
		return filepath.Join(cwd, ".config")
	}
	return "."
}
