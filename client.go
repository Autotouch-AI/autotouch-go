package autotouch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the production Autotouch AI REST API base URL.
	DefaultBaseURL = "https://app.autotouch.ai/api"

	// DefaultTimeout is the default HTTP client timeout applied when no custom
	// *http.Client is provided.
	DefaultTimeout = 30 * time.Second

	// Version is the semantic version of the autotouch-go SDK.
	Version = "0.1.0"

	// EnvAPIKey is the environment variable read by [NewClientFromEnv] for the
	// Autotouch Developer API Key.
	EnvAPIKey = "AUTOTOUCH_API_KEY"

	// EnvBaseURL is the optional environment variable read by [NewClientFromEnv]
	// to override [DefaultBaseURL].
	EnvBaseURL = "AUTOTOUCH_BASE_URL"

	maxErrorBodyBytes = 1 << 20 // 1 MiB
)

// Option configures a [Client] constructed by [NewClient] or [NewClientFromEnv].
type Option func(*clientConfig) error

type clientConfig struct {
	baseURL    string
	baseURLSet bool
	httpClient *http.Client
	timeout    time.Duration
	timeoutSet bool
	userAgent  string
}

// WithBaseURL overrides the API base URL (default: [DefaultBaseURL]).
func WithBaseURL(rawURL string) Option {
	return func(cfg *clientConfig) error {
		trimmed := strings.TrimRight(strings.TrimSpace(rawURL), "/")
		if trimmed == "" {
			return fmt.Errorf("autotouch: base URL must not be empty")
		}
		parsed, err := url.Parse(trimmed)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return fmt.Errorf("autotouch: invalid base URL %q", rawURL)
		}
		cfg.baseURL = trimmed
		cfg.baseURLSet = true
		return nil
	}
}

// WithHTTPClient provides a custom *http.Client for outbound requests.
// When combined with [WithTimeout], a shallow copy of the provided client is
// made with the requested timeout.
func WithHTTPClient(hc *http.Client) Option {
	return func(cfg *clientConfig) error {
		if hc == nil {
			return fmt.Errorf("autotouch: HTTP client must not be nil")
		}
		cfg.httpClient = hc
		return nil
	}
}

// WithTimeout configures the request timeout (default: [DefaultTimeout]).
func WithTimeout(d time.Duration) Option {
	return func(cfg *clientConfig) error {
		if d <= 0 {
			return fmt.Errorf("autotouch: timeout must be positive")
		}
		cfg.timeout = d
		cfg.timeoutSet = true
		return nil
	}
}

// WithUserAgent sets a custom User-Agent header on outgoing API requests.
func WithUserAgent(ua string) Option {
	return func(cfg *clientConfig) error {
		trimmed := strings.TrimSpace(ua)
		if trimmed == "" {
			return fmt.Errorf("autotouch: user agent must not be empty")
		}
		cfg.userAgent = trimmed
		return nil
	}
}

// Client is a concurrent-safe HTTP client for the Autotouch AI REST API.
// Create one with [NewClient] or [NewClientFromEnv] and reuse it across
// goroutines.
type Client struct {
	apiKey     string
	baseURL    string
	userAgent  string
	httpClient *http.Client

	// Auth provides authentication verification endpoints (GET /auth/check).
	Auth *AuthService
	// Leads provides lead management endpoints (/leads/*).
	Leads *LeadsService
	// Companies provides company management endpoints (/companies/*).
	Companies *CompaniesService
}

// NewClient constructs a new Autotouch API [Client] authenticated with apiKey.
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	cleanedKey := strings.TrimSpace(apiKey)
	if cleanedKey == "" {
		return nil, ErrMissingAPIKey
	}

	cfg := &clientConfig{
		baseURL:   DefaultBaseURL,
		timeout:   DefaultTimeout,
		userAgent: "autotouch-go/" + Version,
	}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(cfg); err != nil {
			return nil, err
		}
	}

	var hc *http.Client
	if cfg.httpClient != nil {
		if cfg.timeoutSet {
			copied := *cfg.httpClient
			copied.Timeout = cfg.timeout
			hc = &copied
		} else {
			hc = cfg.httpClient
		}
	} else {
		hc = &http.Client{Timeout: cfg.timeout}
	}

	c := &Client{
		apiKey:     cleanedKey,
		baseURL:    cfg.baseURL,
		userAgent:  cfg.userAgent,
		httpClient: hc,
	}
	c.Auth = &AuthService{client: c}
	c.Leads = &LeadsService{client: c}
	c.Companies = &CompaniesService{client: c}
	return c, nil
}

// NewClientFromEnv constructs a [Client] using the AUTOTOUCH_API_KEY
// environment variable. If AUTOTOUCH_BASE_URL is set and [WithBaseURL] is not
// passed in opts, that value is used as the base URL.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	apiKey := os.Getenv(EnvAPIKey)
	var allOpts []Option
	if envBase := strings.TrimSpace(os.Getenv(EnvBaseURL)); envBase != "" {
		allOpts = append(allOpts, WithBaseURL(envBase))
	}
	allOpts = append(allOpts, opts...)
	return NewClient(apiKey, allOpts...)
}

// BaseURL returns the configured API base URL without a trailing slash.
func (c *Client) BaseURL() string {
	return c.baseURL
}

// UserAgent returns the User-Agent header value sent on API requests.
func (c *Client) UserAgent() string {
	return c.userAgent
}

// String implements [fmt.Stringer] without exposing the API key.
func (c *Client) String() string {
	return fmt.Sprintf("autotouch.Client{baseURL:%q}", c.baseURL)
}

// Do sends an authenticated JSON request to path (relative to BaseURL) and
// decodes a JSON response into out when out is non-nil.
func (c *Client) Do(ctx context.Context, method, path string, reqBody any, out any) error {
	if ctx == nil {
		ctx = context.Background()
	}

	normalizedPath := path
	if !strings.HasPrefix(normalizedPath, "/") {
		normalizedPath = "/" + normalizedPath
	}
	fullURL := c.baseURL + normalizedPath

	var bodyReader io.Reader
	var hasBody bool
	if reqBody != nil {
		encoded, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("autotouch: marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(encoded)
		hasBody = true
	}

	req, err := http.NewRequestWithContext(ctx, strings.ToUpper(method), fullURL, bodyReader)
	if err != nil {
		return fmt.Errorf("autotouch: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if hasBody {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("autotouch: %s %s: %w", req.Method, normalizedPath, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		rawErr, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
		decoded := decodeBodyAny(rawErr)
		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    extractErrorMessage(resp.StatusCode, decoded),
			Body:       decoded,
			RawBody:    rawErr,
			Headers:    resp.Header.Clone(),
		}
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("autotouch: read response body: %w", err)
	}
	if out == nil || len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("autotouch: decode response body: %w", err)
	}
	return nil
}

func decodeBodyAny(raw []byte) any {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil
	}
	var parsed any
	if err := json.Unmarshal(trimmed, &parsed); err == nil {
		return parsed
	}
	return string(trimmed)
}

func requireNonEmpty(value, field string) (string, error) {
	cleaned := strings.TrimSpace(value)
	if cleaned == "" {
		return "", fmt.Errorf("autotouch: %s must be a non-empty string", field)
	}
	return cleaned, nil
}

func normalizeIDs(ids []string, field string) ([]string, error) {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if trimmed := strings.TrimSpace(id); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("autotouch: %s must contain at least one non-empty ID", field)
	}
	return out, nil
}

// FlexString unmarshals a JSON string, number, or null into a Go string.
// This handles API fields like employee_count that may be returned as either
// a number or a string.
type FlexString string

// UnmarshalJSON implements [json.Unmarshaler].
func (f *FlexString) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*f = ""
		return nil
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err == nil {
		*f = FlexString(s)
		return nil
	}
	var num json.Number
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	if err := dec.Decode(&num); err == nil {
		*f = FlexString(num.String())
		return nil
	}
	*f = FlexString(string(trimmed))
	return nil
}

// Bool returns a pointer to v for optional boolean request fields.
func Bool(v bool) *bool { return &v }

// Int returns a pointer to v for optional integer request fields.
func Int(v int) *int { return &v }
