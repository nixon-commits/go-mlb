package mlb

import (
	"errors"
	"strings"
	"testing"
)

func TestParseError_MessageNumber(t *testing.T) {
	tests := []struct {
		name           string
		statusCode     int
		body           string
		contentType    string
		url            string
		wantStatus     int
		wantMsgNum     int
		wantMsgContain string
	}{
		{
			name:           "missing required param (code 5)",
			statusCode:     400,
			body:           `{"messageNumber":5,"message":"Required request parameter 'sportId' for method parameter type int is not present"}`,
			contentType:    "application/json",
			url:            "https://statsapi.mlb.com/api/v1/stats",
			wantStatus:     400,
			wantMsgNum:     5,
			wantMsgContain: "Required request parameter",
		},
		{
			name:           "one-of-required group (code 7)",
			statusCode:     400,
			body:           `{"messageNumber":7,"message":"Must specify at least one of teamId, leagueId"}`,
			contentType:    "application/json",
			url:            "https://statsapi.mlb.com/api/v1/attendance",
			wantStatus:     400,
			wantMsgNum:     7,
			wantMsgContain: "Must specify",
		},
		{
			name:           "object not found (code 10)",
			statusCode:     404,
			body:           `{"messageNumber":10,"message":"Object not found"}`,
			contentType:    "application/json",
			url:            "https://statsapi.mlb.com/api/v1/teams/99999",
			wantStatus:     404,
			wantMsgNum:     10,
			wantMsgContain: "Object not found",
		},
		{
			name:           "invalid request value (code 11)",
			statusCode:     400,
			body:           `{"messageNumber":11,"message":"Invalid Request with value: abc"}`,
			contentType:    "application/json",
			url:            "https://statsapi.mlb.com/api/v1/teams/abc",
			wantStatus:     400,
			wantMsgNum:     11,
			wantMsgContain: "Invalid Request",
		},
		{
			name:           "internal server error (code 1)",
			statusCode:     500,
			body:           `{"messageNumber":1,"message":"Internal Server Error"}`,
			contentType:    "application/json",
			url:            "https://statsapi.mlb.com/api/v1/standings",
			wantStatus:     500,
			wantMsgNum:     1,
			wantMsgContain: "Internal Server Error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := parseError(tt.statusCode, []byte(tt.body), tt.contentType, tt.url)
			if err.StatusCode != tt.wantStatus {
				t.Errorf("StatusCode = %d, want %d", err.StatusCode, tt.wantStatus)
			}
			if err.MessageNumber != tt.wantMsgNum {
				t.Errorf("MessageNumber = %d, want %d", err.MessageNumber, tt.wantMsgNum)
			}
			if !strings.Contains(err.Message, tt.wantMsgContain) {
				t.Errorf("Message = %q, want to contain %q", err.Message, tt.wantMsgContain)
			}
			if err.URL != tt.url {
				t.Errorf("URL = %q, want %q", err.URL, tt.url)
			}
		})
	}
}

func TestParseError_PathNotFound(t *testing.T) {
	body := `{"error":"Not Found","path":"/api/v1/notReal","status":404}`
	err := parseError(404, []byte(body), "application/json", "https://statsapi.mlb.com/api/v1/notReal")
	if err.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", err.StatusCode)
	}
	if err.MessageNumber != 0 {
		t.Errorf("MessageNumber = %d, want 0", err.MessageNumber)
	}
	if !strings.Contains(err.Message, "Not Found") {
		t.Errorf("Message = %q, want to contain 'Not Found'", err.Message)
	}
}

func TestParseError_HTML401(t *testing.T) {
	body := `<html><head><title>Please Login</title></head><body>Okta SSO</body></html>`
	err := parseError(401, []byte(body), "text/html; charset=utf-8", "https://statsapi.mlb.com/api/v1/analytics")
	if err.StatusCode != 401 {
		t.Errorf("StatusCode = %d, want 401", err.StatusCode)
	}
	if !strings.Contains(err.Message, "authentication") {
		t.Errorf("Message = %q, want to contain 'authentication'", err.Message)
	}
}

func TestParseError_EmptyBody(t *testing.T) {
	err := parseError(502, []byte{}, "text/plain", "https://statsapi.mlb.com/api/v1/teams")
	if err.StatusCode != 502 {
		t.Errorf("StatusCode = %d, want 502", err.StatusCode)
	}
}

func TestParseError_MalformedJSON(t *testing.T) {
	body := `not json at all`
	err := parseError(500, []byte(body), "text/plain", "https://statsapi.mlb.com/api/v1/teams")
	if err.StatusCode != 500 {
		t.Errorf("StatusCode = %d, want 500", err.StatusCode)
	}
	if !strings.Contains(err.Message, "not json at all") {
		t.Errorf("Message = %q, want to contain body text", err.Message)
	}
}

func TestAPIError_Error(t *testing.T) {
	err := &APIError{StatusCode: 404, MessageNumber: 10, Message: "Object not found", URL: "https://statsapi.mlb.com/api/v1/teams/99999"}
	got := err.Error()
	if !strings.Contains(got, "404") || !strings.Contains(got, "Object not found") {
		t.Errorf("Error() = %q, want to contain status and message", got)
	}
}

func TestAPIError_ErrorWithoutMessageNumber(t *testing.T) {
	err := &APIError{StatusCode: 502, Message: "Bad Gateway"}
	got := err.Error()
	if strings.Contains(got, "code 0") {
		t.Errorf("Error() = %q, should not show code 0", got)
	}
}

func TestAPIError_Helpers(t *testing.T) {
	tests := []struct {
		name      string
		err       *APIError
		notFound  bool
		invalid   bool
		serverErr bool
	}{
		{"404", &APIError{StatusCode: 404}, true, false, false},
		{"400", &APIError{StatusCode: 400}, false, true, false},
		{"500", &APIError{StatusCode: 500}, false, false, true},
		{"503", &APIError{StatusCode: 503}, false, false, true},
		{"200", &APIError{StatusCode: 200}, false, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.IsNotFound(); got != tt.notFound {
				t.Errorf("IsNotFound() = %v, want %v", got, tt.notFound)
			}
			if got := tt.err.IsInvalidRequest(); got != tt.invalid {
				t.Errorf("IsInvalidRequest() = %v, want %v", got, tt.invalid)
			}
			if got := tt.err.IsServerError(); got != tt.serverErr {
				t.Errorf("IsServerError() = %v, want %v", got, tt.serverErr)
			}
		})
	}
}

func TestAPIError_IsDeterministic(t *testing.T) {
	tests := []struct {
		name string
		err  *APIError
		want bool
	}{
		{"500 with messageNumber", &APIError{StatusCode: 500, MessageNumber: 1}, true},
		{"500 without messageNumber", &APIError{StatusCode: 500, MessageNumber: 0}, false},
		{"502 without messageNumber", &APIError{StatusCode: 502, MessageNumber: 0}, false},
		{"400 with messageNumber", &APIError{StatusCode: 400, MessageNumber: 5}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.isDeterministic(); got != tt.want {
				t.Errorf("isDeterministic() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAPIError_ErrorsAs(t *testing.T) {
	var err error = &APIError{StatusCode: 404, Message: "not found"}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatal("errors.As failed to match *APIError")
	}
	if apiErr.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", apiErr.StatusCode)
	}
}
