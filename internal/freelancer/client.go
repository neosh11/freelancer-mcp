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
	return c.getJSON(ctx, "/api/users/0.1/self/", nil)
}

func (c *Client) SearchActiveProjects(ctx context.Context, params url.Values) (map[string]any, ResponseMeta, error) {
	return c.getJSON(ctx, "/api/projects/0.1/projects/active/", params)
}

func (c *Client) getJSON(ctx context.Context, path string, params url.Values) (map[string]any, ResponseMeta, error) {
	meta := ResponseMeta{}
	if c.Token == "" {
		return nil, meta, fmt.Errorf("missing freelancer token")
	}
	if c.HTTP == nil {
		c.HTTP = resty.New().SetBaseURL(c.BaseURL).SetTimeout(40 * time.Second)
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
	if params != nil {
		req.SetQueryParamsFromValues(params)
	}

	resp, err := req.Get(path)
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
