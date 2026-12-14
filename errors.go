package autotouch

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// ErrMissingAPIKey is returned when no Autotouch API key is supplied to
// [NewClient] or found in the AUTOTOUCH_API_KEY environment variable by
// [NewClientFromEnv].
var ErrMissingAPIKey = errors.New("autotouch: missing API key; pass an API key to NewClient or set AUTOTOUCH_API_KEY")

// APIError represents an HTTP 4xx or 5xx error returned by the Autotouch AI
// REST API. Use [errors.As] to inspect an APIError returned from any service
// method.
type APIError struct {
	// StatusCode is the HTTP status code returned by the API.
	StatusCode int
	// Message is a human-readable summary extracted from the error payload.
	Message string
	// Body holds the decoded JSON response body (or raw string if non-JSON).
	Body any
	// RawBody holds the raw response body bytes (truncated to 1 MiB).
	RawBody []byte
	// Headers contains a copy of the HTTP response headers.
	Headers http.Header
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Message != "" {
		return fmt.Sprintf("autotouch: HTTP %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("autotouch: HTTP %d", e.StatusCode)
}

// IsAuthError reports whether the API rejected authentication (HTTP 401).
func (e *APIError) IsAuthError() bool {
	return e != nil && e.StatusCode == http.StatusUnauthorized
}

// IsForbidden reports whether the API key lacks the required scope or
// permission for the requested operation (HTTP 403).
func (e *APIError) IsForbidden() bool {
	return e != nil && e.StatusCode == http.StatusForbidden
}

// IsNotFound reports whether the requested resource does not exist (HTTP 404).
func (e *APIError) IsNotFound() bool {
	return e != nil && e.StatusCode == http.StatusNotFound
}

// IsValidationError reports whether the request payload failed validation
// (HTTP 400 or HTTP 422).
func (e *APIError) IsValidationError() bool {
	return e != nil && (e.StatusCode == http.StatusBadRequest || e.StatusCode == http.StatusUnprocessableEntity)
}

// IsRateLimited reports whether the request was rate-limited (HTTP 429).
func (e *APIError) IsRateLimited() bool {
	return e != nil && e.StatusCode == http.StatusTooManyRequests
}

// IsServerError reports whether the API returned an HTTP 5xx server error.
func (e *APIError) IsServerError() bool {
	return e != nil && e.StatusCode >= 500 && e.StatusCode < 600
}

func extractErrorMessage(statusCode int, body any) string {
	switch v := body.(type) {
	case map[string]any:
		if detail, ok := v["detail"]; ok {
			if msg := extractDetailMessage(detail); msg != "" {
				return msg
			}
		}
		for _, key := range []string{"message", "error"} {
			if s, ok := v[key].(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	case string:
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return fmt.Sprintf("request failed with status %d", statusCode)
}

func extractDetailMessage(detail any) string {
	switch d := detail.(type) {
	case string:
		return strings.TrimSpace(d)
	case []any:
		var parts []string
		for _, item := range d {
			if m, ok := item.(map[string]any); ok {
				if msg, ok := m["msg"].(string); ok && strings.TrimSpace(msg) != "" {
					parts = append(parts, strings.TrimSpace(msg))
				}
			}
		}
		if len(parts) > 0 {
			return strings.Join(parts, "; ")
		}
	case map[string]any:
		for _, key := range []string{"message", "error", "detail"} {
			if s, ok := d[key].(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}
