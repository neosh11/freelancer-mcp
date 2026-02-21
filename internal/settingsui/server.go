package settingsui

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/gofrs/flock"
	"github.com/pkg/browser"

	"github.com/neosh11/freelancer-mcp/internal/config"
	"github.com/neosh11/freelancer-mcp/internal/contract"
)

type uiState struct {
	Port         int    `json:"port"`
	StartedAtUTC string `json:"started_at_utc"`
}

type pageData struct {
	ConfigDir          string
	SettingsPath       string
	BaseURL            string
	BaseURLLocked      bool
	BlockedTools       map[string]bool
	BlockedToolsLocked bool
	AllTools           []string
	LockedSettings     []string
	TokenConfigured    bool
	Flash              string
}

func Run() error {
	if err := config.EnsureConfigDir(); err != nil {
		return err
	}

	uiLock := flock.New(config.LockPathFor(config.UIStatePath()))
	locked, err := uiLock.TryLock()
	if err != nil {
		return err
	}
	if !locked {
		if url, ok := existingUIURL(); ok {
			_ = browser.OpenURL(url)
			fmt.Printf("settings UI already running: %s\n", url)
			return nil
		}
		if err := uiLock.Lock(); err != nil {
			return err
		}
	}
	defer func() {
		_ = uiLock.Unlock()
	}()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer ln.Close()

	port := ln.Addr().(*net.TCPAddr).Port
	state := uiState{Port: port, StartedAtUTC: time.Now().UTC().Format(time.RFC3339)}
	if err := writeUIState(state); err != nil {
		return err
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/save", handleSave)

	url := fmt.Sprintf("http://127.0.0.1:%d/", port)
	_ = browser.OpenURL(url)
	fmt.Printf("settings UI: %s\n", url)
	return http.Serve(ln, mux)
}

func existingUIURL() (string, bool) {
	raw, err := os.ReadFile(config.UIStatePath())
	if err != nil {
		return "", false
	}
	var state uiState
	if err := json.Unmarshal(raw, &state); err != nil {
		return "", false
	}
	if state.Port < 1 || state.Port > 65535 {
		return "", false
	}
	return fmt.Sprintf("http://127.0.0.1:%d/", state.Port), true
}

func writeUIState(state uiState) error {
	raw, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(config.UIStatePath(), raw, 0o644)
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	settings, err := config.LoadServerSettings()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tools, err := contract.ToolContracts()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	allTools := make([]string, 0, len(tools))
	for _, tc := range tools {
		allTools = append(allTools, tc.Name)
	}
	sort.Strings(allTools)

	blockedSet := map[string]bool{}
	for _, name := range settings.BlockedTools {
		blockedSet[name] = true
	}
	lockedSet := map[string]struct{}{}
	for _, field := range settings.LockedSettings {
		lockedSet[strings.TrimSpace(field)] = struct{}{}
	}

	flash := strings.TrimSpace(r.URL.Query().Get("flash"))
	data := pageData{
		ConfigDir:          config.ConfigDir(),
		SettingsPath:       config.ServerSettingsPath(),
		BaseURL:            settings.BaseURL,
		BaseURLLocked:      hasKey(lockedSet, "base_url"),
		BlockedTools:       blockedSet,
		BlockedToolsLocked: hasKey(lockedSet, "blocked_tools"),
		AllTools:           allTools,
		LockedSettings:     settings.LockedSettings,
		TokenConfigured:    strings.TrimSpace(os.Getenv("FREELANCER_OAUTH_TOKEN")) != "" || strings.TrimSpace(os.Getenv("FLN_OAUTH_TOKEN")) != "",
		Flash:              flash,
	}
	tmpl, err := template.New("settings").Parse(pageTemplate)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func handleSave(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	current, err := config.LoadServerSettings()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	blocked := []string{}
	for key, values := range r.PostForm {
		if !strings.HasPrefix(key, "blocked_tool_") {
			continue
		}
		if len(values) == 0 {
			continue
		}
		name := strings.TrimPrefix(key, "blocked_tool_")
		name = strings.TrimSpace(name)
		if name != "" {
			blocked = append(blocked, name)
		}
	}

	updated := current
	updated.BaseURL = strings.TrimSpace(r.PostFormValue("base_url"))
	updated.BlockedTools = blocked

	if err := config.SaveServerSettings(updated); err != nil {
		http.Redirect(w, r, "/?flash="+urlEscape("Save failed: "+err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/?flash="+urlEscape("Saved shared settings."), http.StatusSeeOther)
}

func urlEscape(value string) string {
	replacer := strings.NewReplacer(
		" ", "%20",
		"#", "%23",
		"%", "%25",
		"&", "%26",
		"+", "%2B",
		"?", "%3F",
	)
	return replacer.Replace(value)
}

func hasKey(set map[string]struct{}, key string) bool {
	_, ok := set[key]
	return ok
}

const pageTemplate = `<!doctype html>
<html>
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width, initial-scale=1" />
<title>freelancer-mcp settings</title>
<style>
body{font-family:-apple-system,BlinkMacSystemFont,Segoe UI,Roboto,Ubuntu,sans-serif;max-width:860px;margin:24px auto;padding:0 16px 120px 16px;color:#111}
.card{border:1px solid #ddd;border-radius:10px;padding:16px 18px;margin-bottom:16px;background:#fff}
label{display:block;font-weight:600;margin:10px 0 6px}
input[type=text]{width:100%;padding:10px;border:1px solid #bbb;border-radius:8px}
button{padding:10px 14px;border:1px solid #333;border-radius:8px;background:#111;color:#fff;cursor:pointer}
.small{color:#555;font-size:13px}
.flash{padding:10px;border-radius:8px;background:#f2f7ff;border:1px solid #9ec5ff;margin-bottom:12px}
.tools{display:grid;grid-template-columns:repeat(auto-fill,minmax(300px,1fr));gap:4px 14px;margin-top:8px}
.muted{color:#666}
.saveBar{position:fixed;right:20px;bottom:20px;padding:10px 12px;border:1px solid #ccc;border-radius:12px;background:#fff;box-shadow:0 8px 24px rgba(0,0,0,.12);z-index:99}
.saveBtn{font-weight:700}
@media (max-width: 700px){.saveBar{right:12px;left:12px;display:flex;justify-content:flex-end}}
</style>
</head>
<body>
<h1>freelancer-mcp shared settings</h1>
{{if .Flash}}<div class="flash">{{.Flash}}</div>{{end}}
<div class="card">
<div><strong>Config directory:</strong> <span class="muted">{{.ConfigDir}}</span></div>
<div><strong>Settings file:</strong> <span class="muted">{{.SettingsPath}}</span></div>
<div><strong>PAT configured:</strong> {{if .TokenConfigured}}yes{{else}}no (set FREELANCER_OAUTH_TOKEN or FLN_OAUTH_TOKEN){{end}}</div>
</div>
<form method="post" action="/save">
<div class="card">
<label for="base_url">API base URL (shared)</label>
<input id="base_url" name="base_url" type="text" value="{{.BaseURL}}" {{if .BaseURLLocked}}disabled{{end}} />
<div class="small">Use sandbox for testing: https://www.freelancer-sandbox.com</div>
</div>
<div class="card">
<label>Blocked tools (shared, enforced server-side)</label>
<div class="small">Blocked tools cannot be executed by any agent instance.</div>
<div class="tools">
{{range .AllTools}}
<label><input type="checkbox" name="blocked_tool_{{.}}" {{if index $.BlockedTools .}}checked{{end}} {{if $.BlockedToolsLocked}}disabled{{end}} /> {{.}}</label>
{{end}}
</div>
</div>
<div class="card">
<div><strong>Locked settings:</strong> {{range $i, $v := .LockedSettings}}{{if $i}}, {{end}}{{$v}}{{end}}</div>
<div class="small">Locked settings cannot be changed from this UI.</div>
</div>
<div class="saveBar">
<button class="saveBtn" type="submit">Save shared settings</button>
</div>
</form>
</body>
</html>`
