package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBroadcastService_List(t *testing.T) {
	fixture := loadFixture(t, "testdata/broadcast/list.json")

	var capturedPath string
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	broadcasters, err := client.Broadcast.List(context.Background(), WithActiveStatus("b"))
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if capturedPath != "/api/v1/broadcasters" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/broadcasters")
	}

	if capturedQuery != "activeStatus=b" {
		t.Errorf("query = %q, want %q", capturedQuery, "activeStatus=b")
	}

	if len(broadcasters) != 3 {
		t.Fatalf("List() returned %d broadcasters, want 3", len(broadcasters))
	}

	first := broadcasters[0]
	if first.ID != 6245 {
		t.Errorf("first.ID = %d, want 6245", first.ID)
	}
	if first.Name != "Matrix Midwest" {
		t.Errorf("first.Name = %q, want %q", first.Name, "Matrix Midwest")
	}
	if first.Type != "TV" {
		t.Errorf("first.Type = %q, want %q", first.Type, "TV")
	}
	if first.CallSign != "Matrix" {
		t.Errorf("first.CallSign = %q, want %q", first.CallSign, "Matrix")
	}
	if first.Availability.AvailabilityCode != "local_out_of_market" {
		t.Errorf("first.Availability.AvailabilityCode = %q, want %q", first.Availability.AvailabilityCode, "local_out_of_market")
	}
	if first.TeamID == nil || *first.TeamID != 138 {
		t.Errorf("first.TeamID = %v, want 138", first.TeamID)
	}

	// Second broadcaster has sourceComment but no teamId.
	second := broadcasters[1]
	if second.SourceComment == nil || *second.SourceComment != "National" {
		t.Errorf("second.SourceComment = %v, want %q", second.SourceComment, "National")
	}
	if second.TeamID != nil {
		t.Errorf("second.TeamID = %v, want nil", second.TeamID)
	}
}

func TestBroadcastService_Get(t *testing.T) {
	fixture := loadFixture(t, "testdata/broadcast/get.json")

	var capturedPath string
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	broadcasters, err := client.Broadcast.Get(context.Background(), []int{6245, 6211})
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if capturedPath != "/api/v1/broadcast" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/broadcast")
	}

	if capturedQuery != "broadcasterIds=6245%2C6211" {
		t.Errorf("query = %q, want %q", capturedQuery, "broadcasterIds=6245%2C6211")
	}

	if len(broadcasters) != 2 {
		t.Fatalf("Get() returned %d broadcasters, want 2", len(broadcasters))
	}

	if broadcasters[0].ID != 6245 {
		t.Errorf("broadcasters[0].ID = %d, want 6245", broadcasters[0].ID)
	}
	if broadcasters[1].ID != 6211 {
		t.Errorf("broadcasters[1].ID = %d, want 6211", broadcasters[1].ID)
	}
}

func TestBroadcastService_Get_NotFound(t *testing.T) {
	// Non-existent IDs return 200 with an empty array.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("[]"))
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	broadcasters, err := client.Broadcast.Get(context.Background(), []int{99999})
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if len(broadcasters) != 0 {
		t.Errorf("Get() returned %d broadcasters, want 0", len(broadcasters))
	}
}

func TestBroadcastService_Get_MissingParam(t *testing.T) {
	errorBody, _ := json.Marshal(map[string]any{
		"messageNumber": 5,
		"message":       "Required request parameter 'broadcasterIds' for method parameter type List is not present",
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write(errorBody)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Broadcast.Get(context.Background(), []int{})
	if err == nil {
		t.Fatal("Get() expected error for 400, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Get() error type = %T, want *APIError", err)
	}

	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("apiErr.StatusCode = %d, want %d", apiErr.StatusCode, http.StatusBadRequest)
	}
}
