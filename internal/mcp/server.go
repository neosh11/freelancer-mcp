package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	mcpSDK "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/neosh11/freelancer-mcp/internal/config"
	"github.com/neosh11/freelancer-mcp/internal/contract"
	"github.com/neosh11/freelancer-mcp/internal/discovery"
	"github.com/neosh11/freelancer-mcp/internal/user"
)

type toolHandler func(args map[string]any) (map[string]any, error)

var (
	userToolLocks   sync.Map
	sharedToolMutex sync.Mutex
)

var Version = "0.1.0"

var implementedToolHandlers = map[string]toolHandler{
	"get_mcp_capabilities":           getMCPCapabilities,
	"set_user_preferences":           user.SetUserPreferences,
	"get_user_preferences":           user.GetUserPreferences,
	"get_user_readiness":             user.GetUserReadiness,
	"start_project_search":           user.StartProjectSearch,
	"get_project_search_status":      user.GetProjectSearchStatus,
	"get_project_search_results":     user.GetProjectSearchResults,
	"cancel_project_search":          user.CancelProjectSearch,
	"client_create_project":          user.ClientCreateProject,
	"client_list_project_bids":       user.ClientListProjectBids,
	"client_shortlist_bid":           user.ClientShortlistBid,
	"client_award_bid":               user.ClientAwardBid,
	"client_create_message_thread":   user.ClientCreateMessageThread,
	"client_send_thread_message":     user.ClientSendThreadMessage,
	"client_get_thread_messages":     user.ClientGetThreadMessages,
	"client_list_project_milestones": user.ClientListProjectMilestones,
	"client_create_milestone":        user.ClientCreateMilestone,
	"client_release_milestone":       user.ClientReleaseMilestone,
	"client_post_freelancer_review":  user.ClientPostFreelancerReview,
}

func Run(in io.Reader, out io.Writer) error {
	registrar, regErr := discovery.Start(discovery.Options{
		ServerVersion: Version,
		Transport:     "stdio",
	})
	if regErr != nil {
		fmt.Fprintf(os.Stderr, "warning: discovery registration disabled: %v\n", regErr)
	}
	if registrar != nil {
		defer func() {
			_ = registrar.Stop()
		}()
	}

	server, err := newServer()
	if err != nil {
		return err
	}
	err = server.Run(context.Background(), &mcpSDK.IOTransport{
		Reader: asReadCloser(in),
		Writer: asWriteCloser(out),
	})
	if err == nil {
		return nil
	}
	if errors.Is(err, io.EOF) || strings.Contains(err.Error(), "server is closing: EOF") {
		return nil
	}
	return err
}

func newServer() (*mcpSDK.Server, error) {
	caps, err := contract.Capabilities()
	if err != nil {
		return nil, err
	}
	serverName := "freelancer-mcp"
	if value, ok := caps["server"].(string); ok && value != "" {
		serverName = value
	}
	serverVersion := Version
	if value, ok := caps["version"].(string); ok && value != "" {
		serverVersion = value
	}

	server := mcpSDK.NewServer(&mcpSDK.Implementation{
		Name:    serverName,
		Version: serverVersion,
	}, nil)

	tools, err := contract.ToolContracts()
	if err != nil {
		return nil, err
	}
	for _, tc := range tools {
		tool := tc
		handler := resolveToolHandler(tool.Name)
		mcpSDK.AddTool(server, &mcpSDK.Tool{
			Name:        tool.Name,
			Description: tool.Description,
			InputSchema: buildInputSchema(tool),
		}, func(
			_ context.Context,
			_ *mcpSDK.CallToolRequest,
			input map[string]any,
		) (*mcpSDK.CallToolResult, map[string]any, error) {
			if input == nil {
				input = map[string]any{}
			}
			if err := ensureToolAllowed(tool.Name); err != nil {
				return nil, nil, err
			}
			payload, err := withRequestLock(input, func() (map[string]any, error) {
				return handler(input)
			})
			if err != nil {
				return nil, nil, err
			}

			contentText, err := prettyJSON(payload)
			if err != nil {
				contentText = fmt.Sprintf("%v", payload)
			}
			return &mcpSDK.CallToolResult{
				Content: []mcpSDK.Content{
					&mcpSDK.TextContent{Text: contentText},
				},
			}, payload, nil
		})
	}

	return server, nil
}

func resolveToolHandler(name string) toolHandler {
	handler, ok := implementedToolHandlers[name]
	if ok {
		return handler
	}
	return func(_ map[string]any) (map[string]any, error) {
		return nil, fmt.Errorf("tool '%s' is not implemented in Go runtime yet", name)
	}
}

func prettyJSON(value map[string]any) (string, error) {
	content, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func getMCPCapabilities(_ map[string]any) (map[string]any, error) {
	payload, err := contract.Capabilities()
	if err != nil {
		return nil, fmt.Errorf("failed to load capabilities: %w", err)
	}
	payload["version"] = Version
	payload["runtime_config"] = config.DescribeRuntimeConfig()
	payload["shell_integration"] = discovery.DescribeIntegrationContract()

	settingsManifest, err := discovery.BuildSettingsManifest()
	if err != nil {
		payload["settings_manifest_error"] = err.Error()
	} else {
		payload["settings_manifest_version"] = settingsManifest.ManifestVersion
		payload["settings_manifest"] = settingsManifest
	}
	return payload, nil
}

func ensureToolAllowed(toolName string) error {
	blocked, blockedErr := config.IsToolBlocked(toolName)
	if blockedErr != nil {
		return fmt.Errorf("failed to evaluate tool policy: %w", blockedErr)
	}
	if blocked {
		return fmt.Errorf("tool '%s' is blocked by shared server settings", toolName)
	}
	return nil
}

func asReadCloser(in io.Reader) io.ReadCloser {
	if rc, ok := in.(io.ReadCloser); ok {
		return rc
	}
	return io.NopCloser(in)
}

type nopWriteCloser struct {
	io.Writer
}

func (w *nopWriteCloser) Close() error {
	return nil
}

func asWriteCloser(out io.Writer) io.WriteCloser {
	if wc, ok := out.(io.WriteCloser); ok {
		return wc
	}
	return &nopWriteCloser{Writer: out}
}

func withRequestLock(input map[string]any, fn func() (map[string]any, error)) (map[string]any, error) {
	uid := requestUserID(input)
	if uid == "" {
		sharedToolMutex.Lock()
		defer sharedToolMutex.Unlock()
		return fn()
	}
	lock := userLock(uid)
	lock.Lock()
	defer lock.Unlock()
	return fn()
}

func requestUserID(input map[string]any) string {
	if input == nil {
		return ""
	}
	value, ok := input["user_id"]
	if !ok || value == nil {
		return ""
	}
	text := strings.TrimSpace(fmt.Sprint(value))
	if text == "" {
		return ""
	}
	return text
}

func userLock(userID string) *sync.Mutex {
	if existing, ok := userToolLocks.Load(userID); ok {
		if lock, ok := existing.(*sync.Mutex); ok {
			return lock
		}
	}
	fresh := &sync.Mutex{}
	actual, _ := userToolLocks.LoadOrStore(userID, fresh)
	lock, ok := actual.(*sync.Mutex)
	if !ok {
		return fresh
	}
	return lock
}
