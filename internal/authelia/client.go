package authelia

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"sync"
	"time"
)

const (
	defaultHTTPTimeout = 10 * time.Second
	maxResponseBytes   = 4 << 20 // 4 MiB safety cap
)

// Client communicates with a live Authelia HTTP portal (and optional
// segregated admin listener). Credentials, session cookies, and CSRF tokens
// are never logged.
type Client struct {
	mu         sync.RWMutex
	baseURL    string
	adminURL   string
	csrfToken  string
	httpClient *http.Client
}

// NewClient validates baseURL (and optional adminURL) and returns a configured
// [Client] with cookie jar support and bounded timeouts.
func NewClient(baseURL, adminURL string) (*Client, error) {
	if err := ValidateURL(baseURL); err != nil {
		return nil, fmt.Errorf("portal url: %w", err)
	}
	adminURL = strings.TrimRight(strings.TrimSpace(adminURL), "/")
	if adminURL != "" {
		if err := ValidateURL(adminURL); err != nil {
			return nil, fmt.Errorf("admin url: %w", err)
		}
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("init cookie jar: %w", err)
	}
	return &Client{
		baseURL:  strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		adminURL: adminURL,
		httpClient: &http.Client{
			Timeout: defaultHTTPTimeout,
			Jar:     jar,
		},
	}, nil
}

// BaseURL returns the normalized Authelia portal URL.
func (c *Client) BaseURL() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.baseURL
}

// AdminURL returns the optional segregated Authelia admin URL.
func (c *Client) AdminURL() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.adminURL
}

// SetCSRFToken updates the CSRF header token sent on mutating requests.
func (c *Client) SetCSRFToken(token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.csrfToken = token
}

func (c *Client) getCSRFToken() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.csrfToken
}

// CheckHealth probes GET /api/health.
func (c *Client) CheckHealth(ctx context.Context) (HealthStatus, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL()+"/api/health", nil)
	if err != nil {
		return HealthStatus{}, fmt.Errorf("build health request: %w", err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return HealthStatus{}, fmt.Errorf("request /api/health: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return HealthStatus{
			Status:    "ERROR",
			CheckedAt: time.Now(),
		}, fmt.Errorf("health check returned status %d", resp.StatusCode)
	}
	return HealthStatus{
		Status:    "OK",
		CheckedAt: time.Now(),
	}, nil
}

// CheckHealthVerbose probes GET /api/health/verbose and falls back to
// [Client.CheckHealth] when the server does not expose the verbose endpoint.
func (c *Client) CheckHealthVerbose(ctx context.Context) (HealthStatus, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL()+"/api/health/verbose", nil)
	if err != nil {
		return HealthStatus{}, fmt.Errorf("build verbose health request: %w", err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return HealthStatus{}, fmt.Errorf("request /api/health/verbose: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return c.CheckHealth(ctx)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return HealthStatus{}, fmt.Errorf("read /api/health/verbose: %w", err)
	}
	var payload struct {
		Status    string    `json:"status"`
		CheckedAt time.Time `json:"checked_at"`
		Cached    bool      `json:"cached"`
		Providers map[string]struct {
			Status string `json:"status"`
			Took   string `json:"took"`
			Error  string `json:"error"`
		} `json:"providers"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return HealthStatus{}, fmt.Errorf("decode /api/health/verbose: %w", err)
	}
	providers := make([]ProviderHealth, 0, len(payload.Providers))
	for name, p := range payload.Providers {
		providers = append(providers, ProviderHealth{
			Name:   name,
			Status: p.Status,
			Took:   p.Took,
			Error:  p.Error,
		})
	}
	checked := payload.CheckedAt
	if checked.IsZero() {
		checked = time.Now()
	}
	return HealthStatus{
		Status:    strings.ToUpper(payload.Status),
		CheckedAt: checked,
		Cached:    payload.Cached,
		Providers: providers,
	}, nil
}

// GetState retrieves the authenticated session state from GET /api/state.
func (c *Client) GetState(ctx context.Context) (StateResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL()+"/api/state", nil)
	if err != nil {
		return StateResponse{}, fmt.Errorf("build state request: %w", err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return StateResponse{}, fmt.Errorf("request /api/state: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return StateResponse{}, fmt.Errorf("/api/state returned status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return StateResponse{}, fmt.Errorf("read /api/state: %w", err)
	}
	var env struct {
		Status string        `json:"status"`
		Data   StateResponse `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return StateResponse{}, fmt.Errorf("decode /api/state: %w", err)
	}
	return env.Data, nil
}

// Login submits first-factor credentials to POST /api/firstfactor.
// Password is never persisted or logged.
func (c *Client) Login(ctx context.Context, username, password string, keepMeLoggedIn bool) error {
	payload, err := json.Marshal(map[string]any{
		"username":       username,
		"password":       password,
		"keepMeLoggedIn": keepMeLoggedIn,
	})
	if err != nil {
		return fmt.Errorf("encode login payload: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL()+"/api/firstfactor", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build login request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if csrf := c.getCSRFToken(); csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("submit first-factor login: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("first-factor login failed with status %d", resp.StatusCode)
	}
	return nil
}
