package mlb

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// APIError represents a non-2xx response from the MLB Stats API.
// It implements the error interface and supports errors.As for type assertion.
//
// The MLB Stats API returns errors in several formats; parseError normalizes
// all of them into this type.
type APIError struct {
	// StatusCode is the HTTP status code returned by the API.
	StatusCode int

	// MessageNumber is the MLB API's internal error code, when present.
	// A value of 0 means the response did not include a messageNumber.
	MessageNumber int

	// Message is the human-readable error description extracted from the response.
	Message string

	// URL is the request URL that produced this error.
	URL string

	// Body is the raw response body bytes.
	Body []byte

	// retryAfter is used by retry logic to honor Retry-After headers on 429s.
	retryAfter time.Duration
}

// Error implements the error interface.
// Format: "mlb api: 404 (code 10): Object not found" or "mlb api: 502: Bad Gateway"
// The "(code N)" segment is omitted when MessageNumber is 0.
func (e *APIError) Error() string {
	if e.MessageNumber != 0 {
		return fmt.Sprintf("mlb api: %d (code %d): %s", e.StatusCode, e.MessageNumber, e.Message)
	}
	return fmt.Sprintf("mlb api: %d: %s", e.StatusCode, e.Message)
}

// IsNotFound reports whether the error was a 404 Not Found response.
func (e *APIError) IsNotFound() bool {
	return e.StatusCode == 404
}

// IsInvalidRequest reports whether the error was a 400 Bad Request response.
func (e *APIError) IsInvalidRequest() bool {
	return e.StatusCode == 400
}

// IsServerError reports whether the error was a 5xx server error response.
func (e *APIError) IsServerError() bool {
	return e.StatusCode >= 500
}

// isDeterministic reports whether retrying the request is unlikely to change
// the outcome. A 5xx error with a MessageNumber indicates a deterministic
// server-side rejection (e.g., invalid parameters), not a transient failure.
func (e *APIError) isDeterministic() bool {
	return e.StatusCode >= 500 && e.MessageNumber > 0
}

// messageNumberFormat matches: {"messageNumber": N, "message": "..."}
type messageNumberFormat struct {
	MessageNumber int    `json:"messageNumber"`
	Message       string `json:"message"`
}

// pathNotFoundFormat matches: {"error": "...", "status": N, "path": "..."}
type pathNotFoundFormat struct {
	Error  string `json:"error"`
	Status int    `json:"status"`
	Path   string `json:"path"`
}

// parseError creates an APIError from an HTTP error response body.
//
// Parse order:
//  1. If contentType contains "text/html" → Message: "endpoint requires authentication"
//  2. Try unmarshal {"messageNumber": N, "message": "..."} → populate MessageNumber and Message
//  3. Try unmarshal {"error": "...", "status": N, "path": "..."} → populate Message, override StatusCode from status field
//  4. Fallback → body as string (truncated to 200 chars)
func parseError(statusCode int, body []byte, contentType string, url string) *APIError {
	e := &APIError{
		StatusCode: statusCode,
		URL:        url,
		Body:       body,
	}

	// 1. HTML response — typically means authentication is required.
	if strings.Contains(contentType, "text/html") {
		e.Message = "endpoint requires authentication"
		return e
	}

	// 2. Try {"messageNumber": N, "message": "..."} format.
	if len(body) > 0 {
		var msgNum messageNumberFormat
		if err := json.Unmarshal(body, &msgNum); err == nil && msgNum.Message != "" {
			e.MessageNumber = msgNum.MessageNumber
			e.Message = msgNum.Message
			return e
		}
	}

	// 3. Try {"error": "...", "status": N, "path": "..."} format.
	if len(body) > 0 {
		var pathErr pathNotFoundFormat
		if err := json.Unmarshal(body, &pathErr); err == nil && pathErr.Error != "" {
			e.Message = pathErr.Error
			if pathErr.Status != 0 {
				e.StatusCode = pathErr.Status
			}
			return e
		}
	}

	// 4. Fallback: use body as a string, truncated to 200 characters.
	bodyStr := strings.TrimSpace(string(body))
	if len(bodyStr) > 200 {
		bodyStr = bodyStr[:200]
	}
	e.Message = bodyStr
	return e
}
