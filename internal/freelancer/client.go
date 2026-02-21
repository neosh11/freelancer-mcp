package freelancer

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	resty "github.com/go-resty/resty/v2"
)

type Client struct {
	BaseURL               string
	Token                 string
	HTTP                  *resty.Client
	InitialBackoffSeconds int
	MaxBackoffSeconds     int
	MaxRetries            int
}

type ResponseMeta struct {
	HTTPStatus         int            `json:"http_status"`
	RequestID          string         `json:"request_id"`
	RateLimitHeaders   map[string]any `json:"rate_limit_headers"`
	ResponseHeaders    map[string]any `json:"response_headers"`
	AttemptCount       int            `json:"attempt_count"`
	RetriedRateLimited bool           `json:"retried_rate_limited"`
}

type APIError struct {
	HTTPStatus int
	Message    string
	ErrorCode  string
	RequestID  string
	Body       map[string]any
}

func (e *APIError) Error() string {
	parts := []string{fmt.Sprintf("freelancer api status=%d", e.HTTPStatus)}
	if e.ErrorCode != "" {
		parts = append(parts, "error_code="+e.ErrorCode)
	}
	if e.Message != "" {
		parts = append(parts, "message="+e.Message)
	}
	if e.RequestID != "" {
		parts = append(parts, "request_id="+e.RequestID)
	}
	return strings.Join(parts, " ")
}

func NewClient(baseURL, token string) *Client {
	cleanBase := strings.TrimSpace(baseURL)
	if cleanBase == "" {
		cleanBase = "https://www.freelancer.com"
	}
	httpClient := resty.New().
		SetBaseURL(strings.TrimRight(cleanBase, "/")).
		SetTimeout(40 * time.Second)

	return &Client{
		BaseURL:               strings.TrimRight(cleanBase, "/"),
		Token:                 strings.TrimSpace(token),
		HTTP:                  httpClient,
		InitialBackoffSeconds: 2,
		MaxBackoffSeconds:     20,
		MaxRetries:            3,
	}
}

func (c *Client) GetSelf(ctx context.Context) (map[string]any, ResponseMeta, error) {
	return c.doJSON(ctx, http.MethodGet, "/api/users/0.1/self/", nil, nil, nil)
}

func (c *Client) SearchActiveProjects(ctx context.Context, params url.Values) (map[string]any, ResponseMeta, error) {
	return c.doJSON(ctx, http.MethodGet, "/api/projects/0.1/projects/active/", params, nil, nil)
}

func (c *Client) CreateProject(ctx context.Context, body map[string]any, compact bool) (map[string]any, ResponseMeta, error) {
	query := url.Values{}
	if compact {
		query.Set("compact", "true")
	}
	return c.doJSON(ctx, http.MethodPost, "/api/projects/0.1/projects/", query, body, nil)
}

func (c *Client) ListProjectBids(ctx context.Context, projectID int, query url.Values) (map[string]any, ResponseMeta, error) {
	path := fmt.Sprintf("/api/projects/0.1/projects/%d/bids/", projectID)
	return c.doJSON(ctx, http.MethodGet, path, query, nil, nil)
}

func (c *Client) ListProjectMilestones(ctx context.Context, projectID int, query url.Values) (map[string]any, ResponseMeta, error) {
	path := fmt.Sprintf("/api/projects/0.1/projects/%d/milestones/", projectID)
	return c.doJSON(ctx, http.MethodGet, path, query, nil, nil)
}

func (c *Client) BidAction(ctx context.Context, bidID int, action string, formValues url.Values) (map[string]any, ResponseMeta, error) {
	form := url.Values{}
	form.Set("action", strings.TrimSpace(action))
	for key, values := range formValues {
		for _, value := range values {
			form.Add(key, value)
		}
	}
	path := fmt.Sprintf("/api/projects/0.1/bids/%d/", bidID)
	return c.doJSON(ctx, http.MethodPut, path, nil, nil, form)
}

func (c *Client) CreateMilestone(ctx context.Context, body map[string]any) (map[string]any, ResponseMeta, error) {
	return c.doJSON(ctx, http.MethodPost, "/api/projects/0.1/milestones/", nil, body, nil)
}

func (c *Client) MilestoneAction(ctx context.Context, milestoneID int, body map[string]any) (map[string]any, ResponseMeta, error) {
	path := fmt.Sprintf("/api/projects/0.1/milestones/%d/", milestoneID)
	return c.doJSON(ctx, http.MethodPut, path, nil, body, nil)
}

func (c *Client) CreateMessageThread(ctx context.Context, form url.Values) (map[string]any, ResponseMeta, error) {
	return c.doJSON(ctx, http.MethodPost, "/api/messages/0.1/threads/", nil, nil, form)
}

func (c *Client) SendThreadMessage(ctx context.Context, threadID int, message string) (map[string]any, ResponseMeta, error) {
	path := fmt.Sprintf("/api/messages/0.1/threads/%d/messages/", threadID)
	form := url.Values{}
	form.Set("message", strings.TrimSpace(message))
	return c.doJSON(ctx, http.MethodPost, path, nil, nil, form)
}

func (c *Client) GetMessagesByThread(ctx context.Context, threadID int, params url.Values) (map[string]any, ResponseMeta, error) {
	query := url.Values{}
	query.Add("threads[]", strconv.Itoa(threadID))
	for key, values := range params {
		for _, value := range values {
			query.Add(key, value)
		}
	}
	return c.doJSON(ctx, http.MethodGet, "/api/messages/0.1/messages/", query, nil, nil)
}

func (c *Client) CreateReview(ctx context.Context, body map[string]any) (map[string]any, ResponseMeta, error) {
	return c.doJSON(ctx, http.MethodPost, "/api/projects/0.1/reviews/", nil, body, nil)
}

func (c *Client) doJSON(
	ctx context.Context,
	method string,
	path string,
	query url.Values,
	jsonBody any,
	formBody url.Values,
) (map[string]any, ResponseMeta, error) {
	meta := ResponseMeta{}
	if c.Token == "" {
		return nil, meta, fmt.Errorf("missing freelancer token")
	}
	if jsonBody != nil && len(formBody) > 0 {
		return nil, meta, fmt.Errorf("request cannot send both json and form body")
	}
	if c.HTTP == nil {
		base := strings.TrimSpace(c.BaseURL)
		if base == "" {
			base = "https://www.freelancer.com"
		}
		c.HTTP = resty.New().SetBaseURL(strings.TrimRight(base, "/")).SetTimeout(40 * time.Second)
	}

	maxRetries := c.MaxRetries
	if maxRetries < 0 {
		maxRetries = 0
	}
	initialBackoff := c.InitialBackoffSeconds
	if initialBackoff < 1 {
		initialBackoff = 2
	}
	maxBackoff := c.MaxBackoffSeconds
	if maxBackoff < initialBackoff {
		maxBackoff = initialBackoff
	}

	attemptCount := 0
	retriedRateLimited := false
	client := c.HTTP.Clone()
	client.SetRetryCount(maxRetries)
	client.SetRetryWaitTime(time.Duration(initialBackoff) * time.Second)
	client.SetRetryMaxWaitTime(time.Duration(maxBackoff) * time.Second)
	client.AddRetryCondition(func(r *resty.Response, err error) bool {
		if err != nil {
			return true
		}
		if r == nil {
			return false
		}
		if r.StatusCode() == http.StatusTooManyRequests {
			retriedRateLimited = true
			return true
		}
		return r.StatusCode() >= 500 && r.StatusCode() != http.StatusNotImplemented
	})
	client.AddRetryHook(func(_ *resty.Response, _ error) {
		attemptCount++
	})

	req := client.R().
		SetContext(ctx).
		SetHeader("Freelancer-OAuth-V1", c.Token).
		SetHeader("Accept", "application/json")
	if query != nil {
		req.SetQueryParamsFromValues(query)
	}
	if jsonBody != nil {
		req.SetHeader("Content-Type", "application/json")
		req.SetBody(jsonBody)
	}
	if len(formBody) > 0 {
		req.SetHeader("Content-Type", "application/x-www-form-urlencoded")
		req.SetFormDataFromValues(formBody)
	}

	httpMethod := strings.ToUpper(strings.TrimSpace(method))
	if httpMethod == "" {
		httpMethod = http.MethodGet
	}
	resp, err := req.Execute(httpMethod, path)
	if err != nil {
		return nil, meta, err
	}

	payload := map[string]any{}
	raw := resp.Body()
	if len(raw) > 0 {
		if decodeErr := json.Unmarshal(raw, &payload); decodeErr != nil {
			payload = map[string]any{
				"status":  "error",
				"message": string(raw),
			}
		}
	}

	meta = ResponseMeta{
		HTTPStatus:         resp.StatusCode(),
		RequestID:          stringFromAny(payload["request_id"]),
		RateLimitHeaders:   rateLimitHeaders(resp.Header()),
		ResponseHeaders:    importantHeaders(resp.Header()),
		AttemptCount:       attemptCount + 1,
		RetriedRateLimited: retriedRateLimited,
	}

	if resp.StatusCode() >= 400 {
		apiErr := &APIError{
			HTTPStatus: resp.StatusCode(),
			Message:    stringFromAny(payload["message"]),
			ErrorCode:  stringFromAny(payload["error_code"]),
			RequestID:  stringFromAny(payload["request_id"]),
			Body:       payload,
		}
		if apiErr.RequestID == "" {
			apiErr.RequestID = meta.RequestID
		}
		return payload, meta, apiErr
	}

	return payload, meta, nil
}

func rateLimitHeaders(h http.Header) map[string]any {
	out := map[string]any{}
	if v := strings.TrimSpace(h.Get("RateLimit-Limit")); v != "" {
		out["RateLimit-Limit"] = v
	}
	if v := strings.TrimSpace(h.Get("RateLimit-Remaining")); v != "" {
		out["RateLimit-Remaining"] = v
	}
	if v := strings.TrimSpace(h.Get("Retry-After")); v != "" {
		if asInt, err := strconv.Atoi(v); err == nil {
			out["Retry-After"] = asInt
		} else {
			out["Retry-After"] = v
		}
	}
	return out
}

func importantHeaders(h http.Header) map[string]any {
	out := map[string]any{}
	for _, key := range []string{"Content-Type", "Date", "RateLimit-Limit", "RateLimit-Remaining", "Retry-After"} {
		if value := strings.TrimSpace(h.Get(key)); value != "" {
			out[key] = value
		}
	}
	return out
}

func stringFromAny(value any) string {
	s, _ := value.(string)
	return strings.TrimSpace(s)
}
