package mlb

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/pmurley/go-mlb/models"
)

func TestStatsService_Stats(t *testing.T) {
	fixture := loadFixture(t, "testdata/stats/stats.json")

	var capturedPath string
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	resp, err := client.Stats.Stats(context.Background(),
		[]models.StatType{models.StatTypeSeason},
		[]models.StatGroup{models.StatGroupHitting},
	)
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}

	// Verify URL path.
	if capturedPath != "/api/v1/stats" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/stats")
	}

	// Verify required query parameters.
	if want := "group=hitting&stats=season"; capturedQuery != want {
		t.Errorf("query = %q, want %q", capturedQuery, want)
	}

	// Verify deserialization.
	if resp == nil {
		t.Fatal("Stats() returned nil")
	}
	if len(resp.Stats) != 1 {
		t.Fatalf("len(Stats) = %d, want 1", len(resp.Stats))
	}

	container := resp.Stats[0]
	if container.Type.DisplayName != "season" {
		t.Errorf("Type.DisplayName = %q, want %q", container.Type.DisplayName, "season")
	}
	if container.Group.DisplayName != "hitting" {
		t.Errorf("Group.DisplayName = %q, want %q", container.Group.DisplayName, "hitting")
	}
	if container.TotalSplits != 145 {
		t.Errorf("TotalSplits = %d, want 145", container.TotalSplits)
	}
	if len(container.Splits) != 2 {
		t.Fatalf("len(Splits) = %d, want 2", len(container.Splits))
	}

	// Verify first split.
	s := container.Splits[0]
	if s.Player.ID != 592450 {
		t.Errorf("Splits[0].Player.ID = %d, want 592450", s.Player.ID)
	}
	if s.Player.FullName != "Aaron Judge" {
		t.Errorf("Splits[0].Player.FullName = %q, want %q", s.Player.FullName, "Aaron Judge")
	}
	if s.Team == nil || s.Team.ID != 147 {
		t.Errorf("Splits[0].Team.ID = %v, want 147", s.Team)
	}
	if s.Rank == nil || *s.Rank != 1 {
		t.Errorf("Splits[0].Rank = %v, want 1", s.Rank)
	}
	if s.NumTeams == nil || *s.NumTeams != 1 {
		t.Errorf("Splits[0].NumTeams = %v, want 1", s.NumTeams)
	}
	if s.Position == nil || s.Position.Abbreviation != "RF" {
		t.Errorf("Splits[0].Position.Abbreviation = %v, want RF", s.Position)
	}

	// Verify stat map has expected fields.
	hr, ok := s.Stat["homeRuns"]
	if !ok {
		t.Error("Splits[0].Stat missing homeRuns")
	} else if hr.(float64) != 53 {
		t.Errorf("Splits[0].Stat[homeRuns] = %v, want 53", hr)
	}
	avg, ok := s.Stat["avg"]
	if !ok {
		t.Error("Splits[0].Stat missing avg")
	} else if avg.(string) != ".331" {
		t.Errorf("Splits[0].Stat[avg] = %v, want .331", avg)
	}

	// Verify playerPool.
	if container.PlayerPool == nil || *container.PlayerPool != "QUALIFIED" {
		t.Errorf("PlayerPool = %v, want QUALIFIED", container.PlayerPool)
	}
}

func TestStatsService_Stats_with_options(t *testing.T) {
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"copyright":"","stats":[]}`))
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Stats.Stats(context.Background(),
		[]models.StatType{models.StatTypeSeason, models.StatTypeSabermetrics},
		[]models.StatGroup{models.StatGroupHitting, models.StatGroupPitching},
		WithSeason(2025),
		WithSortStat("homeRuns"),
		WithOrder("desc"),
		WithLimit(10),
		WithPlayerPool("ALL"),
	)
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}

	// Verify multiple stat types and groups are comma-joined.
	for _, want := range []string{
		"stats=season%2Csabermetrics",
		"group=hitting%2Cpitching",
		"season=2025",
		"sortStat=homeRuns",
		"order=desc",
		"limit=10",
		"playerPool=ALL",
	} {
		if !containsQueryParam(capturedQuery, want) {
			t.Errorf("query %q missing expected param %q", capturedQuery, want)
		}
	}
}

func TestStatsService_Stats_api_error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"messageNumber":5,"message":"Required request parameter 'stats' for method parameter type String is not present"}`))
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Stats.Stats(context.Background(),
		[]models.StatType{models.StatTypeSeason},
		[]models.StatGroup{models.StatGroupHitting},
	)
	if err == nil {
		t.Fatal("Stats() error = nil, want error")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error type = %T, want *APIError", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusBadRequest)
	}
}

func TestStatsService_Leaders(t *testing.T) {
	fixture := loadFixture(t, "testdata/stats/leaders.json")

	var capturedPath string
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	resp, err := client.Stats.Leaders(context.Background(), []string{"homeRuns"})
	if err != nil {
		t.Fatalf("Leaders() error = %v", err)
	}

	// Verify URL path.
	if capturedPath != "/api/v1/stats/leaders" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/stats/leaders")
	}

	// Verify required query parameter.
	if want := "leaderCategories=homeRuns"; capturedQuery != want {
		t.Errorf("query = %q, want %q", capturedQuery, want)
	}

	// Verify deserialization.
	if resp == nil {
		t.Fatal("Leaders() returned nil")
	}
	if len(resp.LeagueLeaders) != 1 {
		t.Fatalf("len(LeagueLeaders) = %d, want 1", len(resp.LeagueLeaders))
	}

	cat := resp.LeagueLeaders[0]
	if cat.LeaderCategory != "homeRuns" {
		t.Errorf("LeaderCategory = %q, want %q", cat.LeaderCategory, "homeRuns")
	}
	if cat.Season == nil || *cat.Season != "2025" {
		t.Errorf("Season = %v, want 2025", cat.Season)
	}
	if cat.StatGroup != "hitting" {
		t.Errorf("StatGroup = %q, want %q", cat.StatGroup, "hitting")
	}
	if cat.TotalSplits != 522 {
		t.Errorf("TotalSplits = %d, want 522", cat.TotalSplits)
	}
	if cat.GameType == nil || cat.GameType.ID != "R" {
		t.Errorf("GameType = %v, want R", cat.GameType)
	}

	if len(cat.Leaders) != 2 {
		t.Fatalf("len(Leaders) = %d, want 2", len(cat.Leaders))
	}

	leader := cat.Leaders[0]
	if leader.Rank != 1 {
		t.Errorf("Leaders[0].Rank = %d, want 1", leader.Rank)
	}
	if leader.Value != "60" {
		t.Errorf("Leaders[0].Value = %q, want %q", leader.Value, "60")
	}
	if leader.Person.ID != 663728 {
		t.Errorf("Leaders[0].Person.ID = %d, want 663728", leader.Person.ID)
	}
	if leader.Team.ID != 136 {
		t.Errorf("Leaders[0].Team.ID = %d, want 136", leader.Team.ID)
	}
	if leader.NumTeams != 1 {
		t.Errorf("Leaders[0].NumTeams = %d, want 1", leader.NumTeams)
	}
}

func TestStatsService_Leaders_with_options(t *testing.T) {
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"copyright":"","leagueLeaders":[]}`))
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Stats.Leaders(context.Background(),
		[]string{"homeRuns", "battingAverage"},
		WithSeason(2025),
		WithLeaderStatGroup(models.StatGroupHitting),
		WithLimit(10),
		WithLeaderGameTypes("R"),
		WithPlayerActive("Y"),
	)
	if err != nil {
		t.Fatalf("Leaders() error = %v", err)
	}

	for _, want := range []string{
		"leaderCategories=homeRuns%2CbattingAverage",
		"season=2025",
		"statGroup=hitting",
		"limit=10",
		"leaderGameTypes=R",
		"playerActive=Y",
	} {
		if !containsQueryParam(capturedQuery, want) {
			t.Errorf("query %q missing expected param %q", capturedQuery, want)
		}
	}
}

func TestStatsService_StreakTypes(t *testing.T) {
	fixture := loadFixture(t, "testdata/stats/streak_types.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	resp, err := client.Stats.StreakTypes(context.Background())
	if err != nil {
		t.Fatalf("StreakTypes() error = %v", err)
	}

	// Verify URL path.
	if capturedPath != "/api/v1/streaks/types" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/streaks/types")
	}

	// Verify deserialization.
	if resp == nil {
		t.Fatal("StreakTypes() returned nil")
	}
	if len(resp.StreakLevel) != 2 {
		t.Errorf("len(StreakLevel) = %d, want 2", len(resp.StreakLevel))
	}
	if len(resp.StreakOrg) != 2 {
		t.Errorf("len(StreakOrg) = %d, want 2", len(resp.StreakOrg))
	}
	if len(resp.StreakStat) != 2 {
		t.Fatalf("len(StreakStat) = %d, want 2", len(resp.StreakStat))
	}

	st := resp.StreakStat[0]
	if st.Name != "at_bats" {
		t.Errorf("StreakStat[0].Name = %q, want %q", st.Name, "at_bats")
	}
	if st.LookupParam != "atBats" {
		t.Errorf("StreakStat[0].LookupParam = %q, want %q", st.LookupParam, "atBats")
	}
	if !st.IsCounting {
		t.Error("StreakStat[0].IsCounting = false, want true")
	}
	if len(st.StatGroups) != 1 || st.StatGroups[0].DisplayName != "hitting" {
		t.Errorf("StreakStat[0].StatGroups = %v, want [{hitting}]", st.StatGroups)
	}
}

// containsQueryParam checks if a query string contains a specific key=value pair.
// splitQuery is defined in divisions_test.go.
func containsQueryParam(query, want string) bool {
	for _, param := range splitQuery(query) {
		if param == want {
			return true
		}
	}
	return false
}
