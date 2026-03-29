package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDivisionsService_List(t *testing.T) {
	fixture := loadFixture(t, "testdata/divisions/list.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	divisions, err := client.Divisions.List(context.Background(), WithSportID(1))
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if capturedPath != "/api/v1/divisions" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/divisions")
	}

	if len(divisions) != 6 {
		t.Fatalf("List() returned %d divisions, want 6", len(divisions))
	}

	// Verify AL West is present with correct fields
	d := divisions[0]
	if d.ID != 200 {
		t.Errorf("divisions[0].ID = %d, want 200", d.ID)
	}
	if d.Name == nil || *d.Name != "American League West" {
		t.Errorf("divisions[0].Name = %v, want %q", d.Name, "American League West")
	}
	if d.Abbreviation == nil || *d.Abbreviation != "ALW" {
		t.Errorf("divisions[0].Abbreviation = %v, want %q", d.Abbreviation, "ALW")
	}
	if d.League.ID != 103 {
		t.Errorf("divisions[0].League.ID = %d, want 103", d.League.ID)
	}
	if d.Sport.ID != 1 {
		t.Errorf("divisions[0].Sport.ID = %d, want 1", d.Sport.ID)
	}
	if d.NumPlayoffTeams == nil || *d.NumPlayoffTeams != 1 {
		t.Errorf("divisions[0].NumPlayoffTeams = %v, want 1", d.NumPlayoffTeams)
	}
}

func TestDivisionsService_List_QueryParams(t *testing.T) {
	fixture := loadFixture(t, "testdata/divisions/list.json")

	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Divisions.List(context.Background(),
		WithSportID(1),
		WithSeason(2024),
		WithIncludeInactive(true),
	)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	// Verify all query params are forwarded
	for _, want := range []string{"sportId=1", "season=2024", "includeInactive=true"} {
		if !containsParam(capturedQuery, want) {
			t.Errorf("query %q missing expected param %q", capturedQuery, want)
		}
	}
}

func TestDivisionsService_Get(t *testing.T) {
	fixture := loadFixture(t, "testdata/divisions/get.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	division, err := client.Divisions.Get(context.Background(), 200)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if capturedPath != "/api/v1/divisions/200" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/divisions/200")
	}

	if division == nil {
		t.Fatal("Get() returned nil")
	}

	if division.ID != 200 {
		t.Errorf("division.ID = %d, want 200", division.ID)
	}

	if division.Name == nil || *division.Name != "American League West" {
		t.Errorf("division.Name = %v, want %q", division.Name, "American League West")
	}

	if division.Season != "2026" {
		t.Errorf("division.Season = %q, want %q", division.Season, "2026")
	}

	if !division.Active {
		t.Error("division.Active = false, want true")
	}
}

func TestDivisionsService_Get_NotFound(t *testing.T) {
	// API returns 200 with empty divisions array for non-existent IDs
	emptyResp := []byte(`{"copyright":"...","divisions":[]}`)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(emptyResp)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	division, err := client.Divisions.Get(context.Background(), 99999)

	if err != nil {
		t.Fatalf("Get(99999) error = %v, want nil", err)
	}

	if division != nil {
		t.Errorf("Get(99999) = %+v, want nil", division)
	}
}

func TestDivisionsService_List_APIError(t *testing.T) {
	errBody, _ := json.Marshal(map[string]any{
		"messageNumber": 11,
		"message":       "Invalid Request with value: abc",
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write(errBody)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	divisions, err := client.Divisions.List(context.Background())

	if err == nil {
		t.Fatal("List() expected error for 400, got nil")
	}

	if divisions != nil {
		t.Errorf("List() expected nil on error, got %+v", divisions)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("List() error type = %T, want *APIError", err)
	}
}

// containsParam checks if a raw query string contains a specific key=value pair.
func containsParam(rawQuery, param string) bool {
	for _, p := range splitQuery(rawQuery) {
		if p == param {
			return true
		}
	}
	return false
}

// splitQuery splits a raw query string on "&".
func splitQuery(rawQuery string) []string {
	if rawQuery == "" {
		return nil
	}
	result := []string{}
	start := 0
	for i := 0; i < len(rawQuery); i++ {
		if rawQuery[i] == '&' {
			result = append(result, rawQuery[start:i])
			start = i + 1
		}
	}
	result = append(result, rawQuery[start:])
	return result
}
