package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pmurley/go-mlb/models"
)

func TestStandingsService_List(t *testing.T) {
	fixture := loadFixture(t, "testdata/standings/list.json")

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
	resp, err := client.Standings.List(context.Background(),
		WithLeagueID(103, 104),
		WithSeason(2024),
	)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	// Verify URL path
	if capturedPath != "/api/v1/standings" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/standings")
	}

	// Verify query params forwarded
	if !strings.Contains(capturedQuery, "leagueId=103%2C104") && !strings.Contains(capturedQuery, "leagueId=103,104") {
		t.Errorf("query = %q, missing leagueId", capturedQuery)
	}
	if !strings.Contains(capturedQuery, "season=2024") {
		t.Errorf("query = %q, missing season", capturedQuery)
	}

	// Verify response structure
	if resp == nil {
		t.Fatal("List() returned nil")
	}

	if len(resp.Records) == 0 {
		t.Fatal("resp.Records is empty")
	}

	rec := resp.Records[0]
	if rec.StandingsType == "" {
		t.Error("rec.StandingsType is empty")
	}
	if rec.League.ID == 0 {
		t.Error("rec.League.ID is zero")
	}
	if rec.LastUpdated == "" {
		t.Error("rec.LastUpdated is empty")
	}

	if len(rec.TeamRecords) == 0 {
		t.Fatal("rec.TeamRecords is empty")
	}

	team := rec.TeamRecords[0]
	if team.Team.ID == 0 {
		t.Error("team.Team.ID is zero")
	}
	if team.Season == "" {
		t.Error("team.Season is empty")
	}
	if team.DivisionRank == "" {
		t.Error("team.DivisionRank is empty")
	}
	if team.WinningPercentage == "" {
		t.Error("team.WinningPercentage is empty")
	}
	if team.Streak.StreakCode == "" {
		t.Error("team.Streak.StreakCode is empty")
	}

	// Verify optional pointer fields on division leader
	if team.ClinchIndicator == nil {
		t.Error("team.ClinchIndicator is nil for division leader")
	}
	if team.MagicNumber == nil {
		t.Error("team.MagicNumber is nil for division leader")
	}

	// Verify optional pointer fields absent on non-leader
	nonLeader := rec.TeamRecords[1]
	if nonLeader.ClinchIndicator != nil {
		t.Errorf("non-leader ClinchIndicator = %q, want nil", *nonLeader.ClinchIndicator)
	}
	if nonLeader.MagicNumber != nil {
		t.Errorf("non-leader MagicNumber = %q, want nil", *nonLeader.MagicNumber)
	}

	// Verify split records deserialized
	if len(team.Records.SplitRecords) == 0 {
		t.Error("team.Records.SplitRecords is empty")
	}
	if len(team.Records.DivisionRecords) == 0 {
		t.Error("team.Records.DivisionRecords is empty")
	}
	if len(team.Records.OverallRecords) == 0 {
		t.Error("team.Records.OverallRecords is empty")
	}
	if len(team.Records.LeagueRecords) == 0 {
		t.Error("team.Records.LeagueRecords is empty")
	}
	if len(team.Records.ExpectedRecords) == 0 {
		t.Error("team.Records.ExpectedRecords is empty")
	}
}

func TestStandingsService_List_WithStandingsTypes(t *testing.T) {
	fixture := loadFixture(t, "testdata/standings/list.json")

	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Standings.List(context.Background(),
		WithLeagueID(103, 104),
		WithStandingsTypes(models.StandingsTypeWildCard),
	)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if !strings.Contains(capturedQuery, "standingsTypes=wildCard") {
		t.Errorf("query = %q, missing standingsTypes", capturedQuery)
	}
}

func TestStandingsService_List_APIError(t *testing.T) {
	errBody, _ := json.Marshal(map[string]any{
		"messageNumber": 7,
		"message":       "Invalid season parameter",
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write(errBody)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	resp, err := client.Standings.List(context.Background(),
		WithLeagueID(103),
		WithSeason(0),
	)

	if err == nil {
		t.Fatal("List() expected error for 400, got nil")
	}

	if resp != nil {
		t.Errorf("List() expected nil resp on error, got %+v", resp)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("List() error type = %T, want *APIError", err)
	}
}

func TestStandingsService_List_EmptyRecords(t *testing.T) {
	// API returns 200 with empty records when no leagueId is provided
	fixture := []byte(`{"copyright": "Copyright 2026 MLB", "records": []}`)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	resp, err := client.Standings.List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if resp == nil {
		t.Fatal("List() returned nil")
	}

	if len(resp.Records) != 0 {
		t.Errorf("resp.Records length = %d, want 0", len(resp.Records))
	}
}
