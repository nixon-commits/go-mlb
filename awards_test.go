package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAwardsService_List(t *testing.T) {
	fixture := loadFixture(t, "testdata/awards/list.json")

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
	awards, err := client.Awards.List(context.Background(), WithOrgID(1))
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if capturedPath != "/api/v1/awards" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/awards")
	}

	if capturedQuery != "orgId=1" {
		t.Errorf("query = %q, want %q", capturedQuery, "orgId=1")
	}

	if len(awards) == 0 {
		t.Fatal("List() returned empty awards slice")
	}

	// Verify first award has expected fields.
	first := awards[0]
	if first.ID == "" {
		t.Error("first award ID is empty")
	}
	if first.Name == "" {
		t.Error("first award Name is empty")
	}
}

func TestAwardsService_Get(t *testing.T) {
	fixture := loadFixture(t, "testdata/awards/get.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	award, err := client.Awards.Get(context.Background(), "ALMVP")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if capturedPath != "/api/v1/awards/ALMVP" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/awards/ALMVP")
	}

	if award == nil {
		t.Fatal("Get() returned nil award")
	}

	if award.ID != "ALMVP" {
		t.Errorf("award.ID = %q, want %q", award.ID, "ALMVP")
	}

	if award.Name == "" {
		t.Error("award.Name is empty")
	}

	if award.League == nil {
		t.Error("award.League is nil, expected league reference for AL MVP")
	}
}

func TestAwardsService_Get_NotFound(t *testing.T) {
	notFoundBody, _ := json.Marshal(map[string]any{
		"messageNumber": 10,
		"message":       "Object not found",
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write(notFoundBody)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	award, err := client.Awards.Get(context.Background(), "NONEXISTENT")

	if err == nil {
		t.Fatal("Get() expected error for 404, got nil")
	}

	if award != nil {
		t.Errorf("Get() expected nil award on error, got %+v", award)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Get() error type = %T, want *APIError", err)
	}

	if !apiErr.IsNotFound() {
		t.Errorf("apiErr.IsNotFound() = false, want true (StatusCode = %d)", apiErr.StatusCode)
	}
}

func TestAwardsService_Recipients(t *testing.T) {
	fixture := loadFixture(t, "testdata/awards/recipients.json")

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
	recipients, err := client.Awards.Recipients(context.Background(), "ALMVP", WithSeason(2024))
	if err != nil {
		t.Fatalf("Recipients() error = %v", err)
	}

	if capturedPath != "/api/v1/awards/ALMVP/recipients" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/awards/ALMVP/recipients")
	}

	if capturedQuery != "season=2024" {
		t.Errorf("query = %q, want %q", capturedQuery, "season=2024")
	}

	if len(recipients) == 0 {
		t.Fatal("Recipients() returned empty slice")
	}

	first := recipients[0]
	if first.ID != "ALMVP" {
		t.Errorf("recipient.ID = %q, want %q", first.ID, "ALMVP")
	}
	if first.Season != "2024" {
		t.Errorf("recipient.Season = %q, want %q", first.Season, "2024")
	}
	if first.Player.ID == 0 {
		t.Error("recipient.Player.ID is 0")
	}
	if first.Player.NameFirstLast == "" {
		t.Error("recipient.Player.NameFirstLast is empty")
	}
	if first.Team.ID == 0 {
		t.Error("recipient.Team.ID is 0")
	}
}

func TestAwardsService_Recipients_EmptyResult(t *testing.T) {
	emptyResponse, _ := json.Marshal(map[string]any{
		"copyright": "test",
		"awards":    []any{},
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(emptyResponse)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	recipients, err := client.Awards.Recipients(context.Background(), "ALMVP", WithSeason(1900))
	if err != nil {
		t.Fatalf("Recipients() error = %v", err)
	}

	if len(recipients) != 0 {
		t.Errorf("Recipients() returned %d items, want 0", len(recipients))
	}
}
