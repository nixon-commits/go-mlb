package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHighLowService_Types(t *testing.T) {
	fixture := loadFixture(t, "testdata/highlow/types.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	types, err := client.HighLow.Types(context.Background())
	if err != nil {
		t.Fatalf("Types() error = %v", err)
	}

	if capturedPath != "/api/v1/highLow/types" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/highLow/types")
	}

	if len(types) != 2 {
		t.Fatalf("Types() returned %d entries, want 2", len(types))
	}

	st := types[0]
	if st.LookupParam != "atBats" {
		t.Errorf("types[0].LookupParam = %q, want %q", st.LookupParam, "atBats")
	}
	if st.Label != "At bats" {
		t.Errorf("types[0].Label = %q, want %q", st.Label, "At bats")
	}
	if len(st.StatGroups) != 2 {
		t.Errorf("types[0].StatGroups has %d entries, want 2", len(st.StatGroups))
	}
	if len(st.HighLowTypes) != 3 {
		t.Errorf("types[0].HighLowTypes has %d entries, want 3", len(st.HighLowTypes))
	}
}

func TestHighLowService_Get(t *testing.T) {
	fixture := loadFixture(t, "testdata/highlow/player.json")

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
	results, err := client.HighLow.Get(context.Background(), "player",
		WithSortStat("homeRuns"), WithSeason(2024), WithLimit(2))
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if capturedPath != "/api/v1/highLow/player" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/highLow/player")
	}

	// Verify query params are forwarded (order may vary)
	for _, want := range []string{"sortStat=homeRuns", "season=2024", "limit=2"} {
		if !contains(capturedQuery, want) {
			t.Errorf("query %q missing expected param %q", capturedQuery, want)
		}
	}

	if len(results) != 1 {
		t.Fatalf("Get() returned %d result groups, want 1", len(results))
	}

	r := results[0]
	if r.Group.DisplayName != "hitting" {
		t.Errorf("results[0].Group.DisplayName = %q, want %q", r.Group.DisplayName, "hitting")
	}
	if r.TotalSplits != 303 {
		t.Errorf("results[0].TotalSplits = %d, want 303", r.TotalSplits)
	}
	if r.Season != "2024" {
		t.Errorf("results[0].Season = %q, want %q", r.Season, "2024")
	}
	if r.CombinedStats {
		t.Error("results[0].CombinedStats = true, want false")
	}

	// Verify splits
	if len(r.Splits) != 2 {
		t.Fatalf("results[0].Splits has %d entries, want 2", len(r.Splits))
	}

	split := r.Splits[0]
	if split.Player == nil {
		t.Fatal("split.Player is nil")
	}
	if split.Player.FullName != "Yordan Alvarez" {
		t.Errorf("split.Player.FullName = %q, want %q", split.Player.FullName, "Yordan Alvarez")
	}
	if split.Team == nil {
		t.Fatal("split.Team is nil")
	}
	if split.Team.ID != 117 {
		t.Errorf("split.Team.ID = %d, want 117", split.Team.ID)
	}
	if split.Rank == nil || *split.Rank != 1 {
		t.Errorf("split.Rank = %v, want 1", split.Rank)
	}
	// Stat is a map — verify the homeRuns value
	if hr, ok := split.Stat["homeRuns"]; !ok {
		t.Error("split.Stat missing homeRuns key")
	} else if hr.(float64) != 3 {
		t.Errorf("split.Stat[homeRuns] = %v, want 3", hr)
	}

	// Verify splitsTiedWithLimit
	if len(r.SplitsTiedWithLimit) != 1 {
		t.Fatalf("results[0].SplitsTiedWithLimit has %d entries, want 1", len(r.SplitsTiedWithLimit))
	}
	if r.SplitsTiedWithLimit[0].Player.FullName != "Lawrence Butler" {
		t.Errorf("tied split player = %q, want %q", r.SplitsTiedWithLimit[0].Player.FullName, "Lawrence Butler")
	}

	// Verify sortStat metadata
	if r.SortStat == nil {
		t.Fatal("results[0].SortStat is nil")
	}
	if r.SortStat.LookupParam != "homeRuns" {
		t.Errorf("results[0].SortStat.LookupParam = %q, want %q", r.SortStat.LookupParam, "homeRuns")
	}
}

func TestHighLowService_Get_APIError(t *testing.T) {
	errBody, _ := json.Marshal(map[string]any{
		"messageNumber": 11,
		"message":       "Invalid Request with value: invalid",
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write(errBody)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	results, err := client.HighLow.Get(context.Background(), "invalid")

	if err == nil {
		t.Fatal("Get() expected error for 400, got nil")
	}

	if results != nil {
		t.Errorf("Get() expected nil on error, got %+v", results)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Get() error type = %T, want *APIError", err)
	}
}

// contains checks if s contains substr. Used for query param verification
// where parameter order is not guaranteed.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstr(s, substr))
}

func containsSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
