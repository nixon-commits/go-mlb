package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSportsService_List(t *testing.T) {
	fixture := loadFixture(t, "testdata/sports/list.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	sports, err := client.Sports.List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if capturedPath != "/api/v1/sports" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/sports")
	}

	if len(sports) == 0 {
		t.Fatal("List() returned empty slice")
	}

	found := false
	for _, s := range sports {
		if s.ID == 1 && s.Code == "mlb" {
			found = true
			break
		}
	}
	if !found {
		t.Error("MLB (id=1, code=mlb) not found in sports list")
	}
}

func TestSportsService_Get(t *testing.T) {
	fixture := loadFixture(t, "testdata/sports/get.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	sport, err := client.Sports.Get(context.Background(), 1)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if capturedPath != "/api/v1/sports/1" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/sports/1")
	}

	if sport == nil {
		t.Fatal("Get() returned nil")
	}

	if sport.ID != 1 {
		t.Errorf("sport.ID = %d, want 1", sport.ID)
	}

	if sport.Name != "Major League Baseball" {
		t.Errorf("sport.Name = %q, want %q", sport.Name, "Major League Baseball")
	}
}

func TestSportsService_Get_NotFound(t *testing.T) {
	// API returns 200 with empty sports array for non-existent IDs
	emptyResp := []byte(`{"copyright":"...","sports":[]}`)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(emptyResp)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	sport, err := client.Sports.Get(context.Background(), 999)

	if err != nil {
		t.Fatalf("Get(999) error = %v, want nil", err)
	}

	if sport != nil {
		t.Errorf("Get(999) = %+v, want nil", sport)
	}
}

func TestSportsService_Players(t *testing.T) {
	fixture := loadFixture(t, "testdata/sports/players.json")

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
	players, err := client.Sports.Players(context.Background(), 1, WithSeason(2024))
	if err != nil {
		t.Fatalf("Players() error = %v", err)
	}

	if capturedPath != "/api/v1/sports/1/players" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/sports/1/players")
	}

	if capturedQuery != "season=2024" {
		t.Errorf("query = %q, want %q", capturedQuery, "season=2024")
	}

	if len(players) == 0 {
		t.Fatal("Players() returned empty slice")
	}

	// Verify person fields are populated
	p := players[0]
	if p.ID == 0 {
		t.Error("players[0].ID is zero")
	}
	if p.FullName == "" {
		t.Error("players[0].FullName is empty")
	}
	// Players endpoint includes currentTeam by default
	if p.CurrentTeam == nil {
		t.Error("players[0].CurrentTeam is nil, expected non-nil from /sports/{id}/players")
	}
}

func TestSportsService_AllStarBallot(t *testing.T) {
	fixture := loadFixture(t, "testdata/sports/allstar_ballot.json")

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
	players, err := client.Sports.AllStarBallot(context.Background(), 1, 2024)
	if err != nil {
		t.Fatalf("AllStarBallot() error = %v", err)
	}

	if capturedPath != "/api/v1/sports/1/allSportBallot" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/sports/1/allSportBallot")
	}

	if capturedQuery != "season=2024" {
		t.Errorf("query = %q, want %q", capturedQuery, "season=2024")
	}

	if len(players) == 0 {
		t.Fatal("AllStarBallot() returned empty slice")
	}
}

func TestSportsService_List_APIError(t *testing.T) {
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
	sports, err := client.Sports.List(context.Background())

	if err == nil {
		t.Fatal("List() expected error for 400, got nil")
	}

	if sports != nil {
		t.Errorf("List() expected nil on error, got %+v", sports)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("List() error type = %T, want *APIError", err)
	}
}
