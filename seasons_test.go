package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSeasonsService_All(t *testing.T) {
	fixture := loadFixture(t, "testdata/seasons/all.json")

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
	seasons, err := client.Seasons.All(context.Background(), WithSportID(1))
	if err != nil {
		t.Fatalf("All() error = %v", err)
	}

	if capturedPath != "/api/v1/seasons/all" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/seasons/all")
	}

	if !containsParam(capturedQuery, "sportId=1") {
		t.Errorf("query %q missing sportId=1", capturedQuery)
	}

	if len(seasons) != 3 {
		t.Fatalf("All() returned %d seasons, want 3", len(seasons))
	}

	// Verify 1876 — minimal fields, no wildcard
	s1876 := seasons[0]
	if s1876.SeasonID != "1876" {
		t.Errorf("seasons[0].SeasonID = %q, want %q", s1876.SeasonID, "1876")
	}
	if s1876.HasWildcard {
		t.Error("seasons[0].HasWildcard = true, want false")
	}
	if s1876.PostSeasonStartDate != nil {
		t.Errorf("seasons[0].PostSeasonStartDate = %v, want nil", s1876.PostSeasonStartDate)
	}
	if s1876.AllStarDate != nil {
		t.Errorf("seasons[0].AllStarDate = %v, want nil", s1876.AllStarDate)
	}
	if s1876.SpringStartDate != nil {
		t.Errorf("seasons[0].SpringStartDate = %v, want nil", s1876.SpringStartDate)
	}

	// Verify 2024 — full modern season with all optional fields
	s2024 := seasons[2]
	if s2024.SeasonID != "2024" {
		t.Errorf("seasons[2].SeasonID = %q, want %q", s2024.SeasonID, "2024")
	}
	if !s2024.HasWildcard {
		t.Error("seasons[2].HasWildcard = false, want true")
	}
	if s2024.SpringStartDate == nil || *s2024.SpringStartDate != "2024-02-22" {
		t.Errorf("seasons[2].SpringStartDate = %v, want %q", s2024.SpringStartDate, "2024-02-22")
	}
	if s2024.AllStarDate == nil || *s2024.AllStarDate != "2024-07-16" {
		t.Errorf("seasons[2].AllStarDate = %v, want %q", s2024.AllStarDate, "2024-07-16")
	}
	if s2024.PostSeasonStartDate == nil || *s2024.PostSeasonStartDate != "2024-10-01" {
		t.Errorf("seasons[2].PostSeasonStartDate = %v, want %q", s2024.PostSeasonStartDate, "2024-10-01")
	}
	// Verify offseason casing inconsistency is handled
	if s2024.OffseasonStartDate == nil || *s2024.OffseasonStartDate != "2024-10-31" {
		t.Errorf("seasons[2].OffseasonStartDate = %v, want %q", s2024.OffseasonStartDate, "2024-10-31")
	}
	if s2024.OffSeasonEndDate == nil || *s2024.OffSeasonEndDate != "2024-12-31" {
		t.Errorf("seasons[2].OffSeasonEndDate = %v, want %q", s2024.OffSeasonEndDate, "2024-12-31")
	}
	if s2024.QualifierPlateAppearances == nil || *s2024.QualifierPlateAppearances != 3.1 {
		t.Errorf("seasons[2].QualifierPlateAppearances = %v, want 3.1", s2024.QualifierPlateAppearances)
	}
	if s2024.QualifierOutsPitched == nil || *s2024.QualifierOutsPitched != 3.0 {
		t.Errorf("seasons[2].QualifierOutsPitched = %v, want 3.0", s2024.QualifierOutsPitched)
	}
}

func TestSeasonsService_All_QueryParams(t *testing.T) {
	fixture := loadFixture(t, "testdata/seasons/all.json")

	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Seasons.All(context.Background(),
		WithDivisionID(200),
		WithLeagueID(103),
	)
	if err != nil {
		t.Fatalf("All() error = %v", err)
	}

	for _, want := range []string{"divisionId=200", "leagueId=103"} {
		if !containsParam(capturedQuery, want) {
			t.Errorf("query %q missing expected param %q", capturedQuery, want)
		}
	}
}

func TestSeasonsService_List(t *testing.T) {
	fixture := loadFixture(t, "testdata/seasons/list.json")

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
	seasons, err := client.Seasons.List(context.Background(), 1, WithSeason(2024))
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if capturedPath != "/api/v1/seasons" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/seasons")
	}

	if !containsParam(capturedQuery, "sportId=1") {
		t.Errorf("query %q missing sportId=1", capturedQuery)
	}
	if !containsParam(capturedQuery, "season=2024") {
		t.Errorf("query %q missing season=2024", capturedQuery)
	}

	if len(seasons) != 1 {
		t.Fatalf("List() returned %d seasons, want 1", len(seasons))
	}

	if seasons[0].SeasonID != "2024" {
		t.Errorf("seasons[0].SeasonID = %q, want %q", seasons[0].SeasonID, "2024")
	}
}

func TestSeasonsService_Get(t *testing.T) {
	fixture := loadFixture(t, "testdata/seasons/get.json")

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
	season, err := client.Seasons.Get(context.Background(), "2024", 1)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if capturedPath != "/api/v1/seasons/2024" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/seasons/2024")
	}

	if !containsParam(capturedQuery, "sportId=1") {
		t.Errorf("query %q missing sportId=1", capturedQuery)
	}

	if season == nil {
		t.Fatal("Get() returned nil")
	}

	if season.SeasonID != "2024" {
		t.Errorf("season.SeasonID = %q, want %q", season.SeasonID, "2024")
	}
	if season.RegularSeasonStartDate == nil || *season.RegularSeasonStartDate != "2024-03-20" {
		t.Errorf("season.RegularSeasonStartDate = %v, want %q", season.RegularSeasonStartDate, "2024-03-20")
	}
}

func TestSeasonsService_Get_NotFound(t *testing.T) {
	emptyResp := []byte(`{"copyright":"...","seasons":[]}`)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(emptyResp)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	season, err := client.Seasons.Get(context.Background(), "9999", 1)

	if err != nil {
		t.Fatalf("Get(9999) error = %v, want nil", err)
	}

	if season != nil {
		t.Errorf("Get(9999) = %+v, want nil", season)
	}
}

func TestSeasonsService_List_APIError(t *testing.T) {
	errBody, _ := json.Marshal(map[string]any{
		"messageNumber": 7,
		"message":       "Missing required parameter sportId",
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write(errBody)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	seasons, err := client.Seasons.List(context.Background(), 1)

	if err == nil {
		t.Fatal("List() expected error for 400, got nil")
	}

	if seasons != nil {
		t.Errorf("List() expected nil on error, got %+v", seasons)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("List() error type = %T, want *APIError", err)
	}
}
