package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLeagueService_List(t *testing.T) {
	fixture := loadFixture(t, "testdata/league/list.json")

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
	leagues, err := client.League.List(context.Background(), WithSportID(1), WithActiveStatus("Y"))
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if capturedPath != "/api/v1/league" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/league")
	}

	for _, want := range []string{"sportId=1", "activeStatus=Y"} {
		if !contains(capturedQuery, want) {
			t.Errorf("query %q missing expected param %q", capturedQuery, want)
		}
	}

	if len(leagues) != 2 {
		t.Fatalf("List() returned %d leagues, want 2", len(leagues))
	}

	al := leagues[0]
	if al.ID != 103 {
		t.Errorf("leagues[0].ID = %d, want 103", al.ID)
	}
	if al.Name != "American League" {
		t.Errorf("leagues[0].Name = %q, want %q", al.Name, "American League")
	}
	if al.Abbreviation != "AL" {
		t.Errorf("leagues[0].Abbreviation = %q, want %q", al.Abbreviation, "AL")
	}
	if !al.HasWildCard {
		t.Error("leagues[0].HasWildCard = false, want true")
	}
	if al.NumGames != 162 {
		t.Errorf("leagues[0].NumGames = %d, want 162", al.NumGames)
	}
	if al.NumTeams != 15 {
		t.Errorf("leagues[0].NumTeams = %d, want 15", al.NumTeams)
	}
	if !al.Active {
		t.Error("leagues[0].Active = false, want true")
	}

	// Verify seasonDateInfo
	if al.SeasonDateInfo == nil {
		t.Fatal("leagues[0].SeasonDateInfo is nil")
	}
	if al.SeasonDateInfo.SeasonID != "2026" {
		t.Errorf("SeasonDateInfo.SeasonID = %q, want %q", al.SeasonDateInfo.SeasonID, "2026")
	}
	if al.SeasonDateInfo.QualifierPlateAppearances == nil || *al.SeasonDateInfo.QualifierPlateAppearances != 3.1 {
		t.Errorf("SeasonDateInfo.QualifierPlateAppearances = %v, want 3.1", al.SeasonDateInfo.QualifierPlateAppearances)
	}

	// Verify sport reference
	if al.Sport == nil {
		t.Fatal("leagues[0].Sport is nil")
	}
	if al.Sport.ID != 1 {
		t.Errorf("leagues[0].Sport.ID = %d, want 1", al.Sport.ID)
	}
}

func TestLeagueService_Get(t *testing.T) {
	fixture := loadFixture(t, "testdata/league/get.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	league, err := client.League.Get(context.Background(), 103)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if capturedPath != "/api/v1/league/103" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/league/103")
	}

	if league == nil {
		t.Fatal("Get() returned nil")
	}

	if league.ID != 103 {
		t.Errorf("league.ID = %d, want 103", league.ID)
	}
	if !league.DivisionsInUse {
		t.Error("league.DivisionsInUse = false, want true")
	}
}

func TestLeagueService_Get_NotFound(t *testing.T) {
	emptyResp := []byte(`{"copyright":"...","leagues":[]}`)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(emptyResp)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	league, err := client.League.Get(context.Background(), 99999)

	if err != nil {
		t.Fatalf("Get(99999) error = %v, want nil", err)
	}

	if league != nil {
		t.Errorf("Get(99999) = %+v, want nil", league)
	}
}

func TestLeagueService_AllStarBallot(t *testing.T) {
	fixture := loadFixture(t, "testdata/league/allstar_ballot.json")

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
	people, err := client.League.AllStarBallot(context.Background(), 103, WithSeason(2024))
	if err != nil {
		t.Fatalf("AllStarBallot() error = %v", err)
	}

	if capturedPath != "/api/v1/league/103/allStarBallot" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/league/103/allStarBallot")
	}

	if capturedQuery != "season=2024" {
		t.Errorf("query = %q, want %q", capturedQuery, "season=2024")
	}

	if len(people) != 2 {
		t.Fatalf("AllStarBallot() returned %d people, want 2", len(people))
	}

	if people[0].FullName != "Triston Casas" {
		t.Errorf("people[0].FullName = %q, want %q", people[0].FullName, "Triston Casas")
	}
	if people[0].PrimaryPosition == nil {
		t.Error("people[0].PrimaryPosition is nil, expected non-nil for ballot entry")
	}
}

func TestLeagueService_AllStarWriteIns(t *testing.T) {
	// Reuse ballot fixture — same response structure
	fixture := loadFixture(t, "testdata/league/allstar_ballot.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	people, err := client.League.AllStarWriteIns(context.Background(), 103, WithSeason(2024))
	if err != nil {
		t.Fatalf("AllStarWriteIns() error = %v", err)
	}

	if capturedPath != "/api/v1/league/103/allStarWriteIns" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/league/103/allStarWriteIns")
	}

	if len(people) == 0 {
		t.Fatal("AllStarWriteIns() returned empty slice")
	}
}

func TestLeagueService_AllStarFinalVote(t *testing.T) {
	fixture := loadFixture(t, "testdata/league/allstar_ballot.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	people, err := client.League.AllStarFinalVote(context.Background(), 104, WithSeason(2024))
	if err != nil {
		t.Fatalf("AllStarFinalVote() error = %v", err)
	}

	if capturedPath != "/api/v1/league/104/allStarFinalVote" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/league/104/allStarFinalVote")
	}

	if len(people) == 0 {
		t.Fatal("AllStarFinalVote() returned empty slice")
	}
}

func TestLeagueService_List_APIError(t *testing.T) {
	errBody, _ := json.Marshal(map[string]any{
		"messageNumber": 10,
		"message":       "Object not found",
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write(errBody)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	leagues, err := client.League.List(context.Background())

	if err == nil {
		t.Fatal("List() expected error for 404, got nil")
	}

	if leagues != nil {
		t.Errorf("List() expected nil on error, got %+v", leagues)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("List() error type = %T, want *APIError", err)
	}
}
