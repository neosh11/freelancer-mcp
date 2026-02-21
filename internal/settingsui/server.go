package settingsui

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/gofrs/flock"
	"github.com/pkg/browser"

	"github.com/neosh11/freelancer-mcp/internal/config"
)

type uiState struct {
	Port         int    `json:"port"`
	StartedAtUTC string `json:"started_at_utc"`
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
	state := uiState{
		Port:         port,
		StartedAtUTC: time.Now().UTC().Format(time.RFC3339),
	}
	if err := writeUIState(state); err != nil {
		return err
	}
	defer func() {
		_ = os.Remove(config.UIStatePath())
	}()

	mux, err := newMux()
	if err != nil {
		return err
	}

	url := uiURL(port)
	_ = browser.OpenURL(url)
	fmt.Printf("settings UI: %s\n", url)
	return http.Serve(ln, mux)
}

func uiURL(port int) string {
	return fmt.Sprintf("http://127.0.0.1:%d/", port)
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

	address := fmt.Sprintf("127.0.0.1:%d", state.Port)
	conn, err := net.DialTimeout("tcp", address, 250*time.Millisecond)
	if err != nil {
		_ = os.Remove(config.UIStatePath())
		return "", false
	}
	_ = conn.Close()
	return uiURL(state.Port), true
}

func writeUIState(state uiState) error {
	raw, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(config.UIStatePath(), raw, 0o644)
}
