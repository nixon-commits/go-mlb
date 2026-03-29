package mlb

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestAttendanceService_Get(t *testing.T) {
	fixture := loadFixture(t, "testdata/attendance/get.json")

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
	resp, err := client.Attendance.Get(context.Background(), WithTeamID(147), WithSeason(2024))
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	// Verify URL path
	if capturedPath != "/api/v1/attendance" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/attendance")
	}

	// Verify query parameters
	if capturedQuery == "" {
		t.Error("expected query parameters, got empty string")
	}

	// Verify deserialization - records
	if resp == nil {
		t.Fatal("Get() returned nil")
	}
	if len(resp.Records) != 1 {
		t.Fatalf("len(Records) = %d, want 1", len(resp.Records))
	}

	rec := resp.Records[0]
	if rec.Year != "2024" {
		t.Errorf("Year = %q, want %q", rec.Year, "2024")
	}
	if rec.Team.ID != 147 {
		t.Errorf("Team.ID = %d, want 147", rec.Team.ID)
	}
	if rec.Team.Name != "New York Yankees" {
		t.Errorf("Team.Name = %q, want %q", rec.Team.Name, "New York Yankees")
	}
	if rec.AttendanceTotal != 5947960 {
		t.Errorf("AttendanceTotal = %d, want 5947960", rec.AttendanceTotal)
	}
	if rec.AttendanceHigh != 48760 {
		t.Errorf("AttendanceHigh = %d, want 48760", rec.AttendanceHigh)
	}
	if rec.AttendanceLow != 30060 {
		t.Errorf("AttendanceLow = %d, want 30060", rec.AttendanceLow)
	}
	if rec.GameType.ID != "R" {
		t.Errorf("GameType.ID = %q, want %q", rec.GameType.ID, "R")
	}
	if rec.GameType.Description != "Regular Season" {
		t.Errorf("GameType.Description = %q, want %q", rec.GameType.Description, "Regular Season")
	}
	if rec.OpeningsTotal != 160 {
		t.Errorf("OpeningsTotal = %d, want 160", rec.OpeningsTotal)
	}
	if rec.GamesTotal != 165 {
		t.Errorf("GamesTotal = %d, want 165", rec.GamesTotal)
	}

	// Verify game references
	if rec.AttendanceHighGame == nil {
		t.Fatal("AttendanceHighGame is nil")
	}
	if rec.AttendanceHighGame.GamePk != 745716 {
		t.Errorf("AttendanceHighGame.GamePk = %d, want 745716", rec.AttendanceHighGame.GamePk)
	}
	if rec.AttendanceLowGame == nil {
		t.Fatal("AttendanceLowGame is nil")
	}
	if rec.AttendanceLowGame.GamePk != 745712 {
		t.Errorf("AttendanceLowGame.GamePk = %d, want 745712", rec.AttendanceLowGame.GamePk)
	}

	// Verify aggregate totals
	if resp.AggregateTotals == nil {
		t.Fatal("AggregateTotals is nil")
	}
	if resp.AggregateTotals.AttendanceTotal != 5947960 {
		t.Errorf("AggregateTotals.AttendanceTotal = %d, want 5947960", resp.AggregateTotals.AttendanceTotal)
	}
	if resp.AggregateTotals.AttendanceHigh != 48760 {
		t.Errorf("AggregateTotals.AttendanceHigh = %d, want 48760", resp.AggregateTotals.AttendanceHigh)
	}
}

func TestAttendanceService_Get_apiError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"messageNumber":7,"message":"Must specify at least one of: teamId, leagueId, leagueListId"}`))
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Attendance.Get(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusBadRequest)
	}
}

func TestAttendanceService_Get_emptyRecords(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"copyright":"...","records":[]}`))
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	resp, err := client.Attendance.Get(context.Background(), WithTeamID(99999))
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if resp == nil {
		t.Fatal("Get() returned nil")
	}
	if len(resp.Records) != 0 {
		t.Errorf("len(Records) = %d, want 0", len(resp.Records))
	}
}

func TestAttendanceService_Get_queryParams(t *testing.T) {
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"copyright":"...","records":[]}`))
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))

	t.Run("leagueListId", func(t *testing.T) {
		_, _ = client.Attendance.Get(context.Background(), WithLeagueListID("mlb"), WithSeason(2024))
		if capturedQuery == "" {
			t.Fatal("expected query parameters")
		}
		params, _ := url.ParseQuery(capturedQuery)
		if got := params.Get("leagueListId"); got != "mlb" {
			t.Errorf("leagueListId = %q, want %q", got, "mlb")
		}
		if got := params.Get("season"); got != "2024" {
			t.Errorf("season = %q, want %q", got, "2024")
		}
	})

	t.Run("dateRange", func(t *testing.T) {
		_, _ = client.Attendance.Get(context.Background(),
			WithTeamID(147),
			WithStartDate("2024-07-01"),
			WithEndDate("2024-07-31"),
		)
		params, _ := url.ParseQuery(capturedQuery)
		if got := params.Get("startDate"); got != "2024-07-01" {
			t.Errorf("startDate = %q, want %q", got, "2024-07-01")
		}
		if got := params.Get("endDate"); got != "2024-07-31" {
			t.Errorf("endDate = %q, want %q", got, "2024-07-31")
		}
	})
}
