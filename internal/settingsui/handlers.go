package settingsui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"

	"github.com/neosh11/freelancer-mcp/internal/config"
	"github.com/neosh11/freelancer-mcp/internal/contract"
)

type settingsResponse struct {
	ConfigDir      string                `json:"config_dir"`
	SettingsPath   string                `json:"settings_path"`
	Token          tokenResponse         `json:"token"`
	Settings       config.ServerSettings `json:"settings"`
	AvailableTools []string              `json:"available_tools"`
	Locks          lockResponse          `json:"locks"`
}

type tokenResponse struct {
	Configured bool `json:"configured"`
}

type lockResponse struct {
	BaseURL      bool `json:"base_url"`
	BlockedTools bool `json:"blocked_tools"`
}

type settingsUpdateRequest struct {
	BaseURL      *string   `json:"base_url"`
	BlockedTools *[]string `json:"blocked_tools"`
}

func newMux() (*http.ServeMux, error) {
	tools, err := availableToolNames()
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticAssetsFS))))
	mux.HandleFunc("/api/settings", func(w http.ResponseWriter, r *http.Request) {
		handleAPISettings(w, r, tools)
	})
	mux.HandleFunc("/", handleIndex)
	return mux, nil
}

func availableToolNames() ([]string, error) {
	contracts, err := contract.ToolContracts()
	if err != nil {
		return nil, err
	}
	tools := make([]string, 0, len(contracts))
	for _, tc := range contracts {
		tools = append(tools, tc.Name)
	}
	sort.Strings(tools)
	return tools, nil
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if err := writeIndexHTML(w); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func handleAPISettings(w http.ResponseWriter, r *http.Request, tools []string) {
	switch r.Method {
	case http.MethodGet:
		payload, err := currentSettingsPayload(tools)
		if err != nil {
			writeErrorJSON(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, payload)
	case http.MethodPut:
		var req settingsUpdateRequest
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&req); err != nil {
			writeErrorJSON(w, http.StatusBadRequest, fmt.Errorf("invalid request body: %w", err))
			return
		}

		current, err := config.LoadServerSettings()
		if err != nil {
			writeErrorJSON(w, http.StatusInternalServerError, err)
			return
		}

		updated := current
		if req.BaseURL != nil {
			updated.BaseURL = strings.TrimSpace(*req.BaseURL)
		}
		if req.BlockedTools != nil {
			updated.BlockedTools = normalizeTools(*req.BlockedTools)
		}

		if err := config.SaveServerSettings(updated); err != nil {
			writeErrorJSON(w, http.StatusBadRequest, err)
			return
		}

		payload, err := currentSettingsPayload(tools)
		if err != nil {
			writeErrorJSON(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, payload)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func normalizeTools(input []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(input))
	for _, tool := range input {
		name := strings.TrimSpace(tool)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func currentSettingsPayload(tools []string) (settingsResponse, error) {
	settings, err := config.LoadServerSettings()
	if err != nil {
		return settingsResponse{}, err
	}

	locked := map[string]struct{}{}
	for _, name := range settings.LockedSettings {
		locked[strings.TrimSpace(name)] = struct{}{}
	}

	return settingsResponse{
		ConfigDir:      config.ConfigDir(),
		SettingsPath:   config.ServerSettingsPath(),
		Token:          tokenResponse{Configured: tokenConfiguredFromEnv()},
		Settings:       settings,
		AvailableTools: tools,
		Locks: lockResponse{
			BaseURL:      hasLockedField(locked, "base_url"),
			BlockedTools: hasLockedField(locked, "blocked_tools"),
		},
	}, nil
}

func hasLockedField(locked map[string]struct{}, key string) bool {
	_, ok := locked[key]
	return ok
}

func tokenConfiguredFromEnv() bool {
	candidates := []string{"FREELANCER_PAT", "FLN_PAT", "FREELANCER_OAUTH_TOKEN", "FLN_OAUTH_TOKEN"}
	for _, env := range candidates {
		if strings.TrimSpace(os.Getenv(env)) != "" {
			return true
		}
	}
	return false
}

func writeJSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func writeErrorJSON(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, map[string]any{
		"error": err.Error(),
	})
}
