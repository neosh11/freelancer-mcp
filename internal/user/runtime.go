package user

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultUserPrefsPath  = "data/config/user_preferences.json"
	defaultSearchRunsPath = "data/config/search_runs.json"
	defaultClientOpsPath  = "data/config/client_ops.json"
)

func envOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func utcNowISO() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func futureISO(seconds int) string {
	if seconds < 1 {
		seconds = 1
	}
	return time.Now().UTC().Add(time.Duration(seconds) * time.Second).Format(time.RFC3339)
}

func searchRunTTLSeconds() int {
	return intFromEnvWithDefault("FREELANCER_SEARCH_RUN_TTL_SECONDS", 21600, 60)
}

func intFromEnvWithDefault(key string, fallback int, min int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	if parsed < min {
		return min
	}
	return parsed
}

func newRunID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return hex.EncodeToString([]byte(utcNowISO()))
	}
	return hex.EncodeToString(bytes)
}

func getConfiguredBaseURL() string {
	base := envOrDefault("FREELANCER_BASE_URL", "https://www.freelancer.com")
	return strings.TrimRight(base, "/")
}

func getConfiguredToken() string {
	if value := strings.TrimSpace(os.Getenv("FREELANCER_OAUTH_TOKEN")); value != "" {
		return value
	}
	if value := strings.TrimSpace(os.Getenv("FLN_OAUTH_TOKEN")); value != "" {
		return value
	}
	return ""
}
