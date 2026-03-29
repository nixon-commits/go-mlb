package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMilestonesService_List(t *testing.T) {
	fixture := loadFixture(t, "testdata/milestones/list.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	milestones, err := client.Milestones.List(context.Background(), WithLimit(5))
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if capturedPath != "/api/v1/milestones" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/milestones")
	}

	if len(milestones) != 5 {
		t.Fatalf("List() returned %d milestones, want 5", len(milestones))
	}

	// Verify first milestone (pending)
	m := milestones[0]
	if m.MilestoneAchievementID == 0 {
		t.Error("milestoneAchievementId is zero")
	}
	if m.Player.ID == 0 {
		t.Error("player.ID is zero")
	}
	if m.AchievementStatus.AchievementStatusCode != "P" {
		t.Errorf("achievementStatus.Code = %q, want %q",
			m.AchievementStatus.AchievementStatusCode, "P")
	}
	if m.StatDifference == nil {
		t.Error("statDifference is nil for pending milestone")
	}
	if m.GameID != nil {
		t.Error("gameId should be nil for pending milestone")
	}
}

func TestMilestonesService_List_Achieved(t *testing.T) {
	fixture := loadFixture(t, "testdata/milestones/achieved.json")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	milestones, err := client.Milestones.List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	// Find an achieved milestone
	for _, m := range milestones {
		if m.AchievementStatus.AchievementStatusCode == "A" {
			if m.GameID == nil {
				t.Error("gameId is nil for achieved milestone")
			}
			if m.StatDifference != nil {
				t.Error("statDifference should be nil for achieved milestone")
			}
			// Verify milestone rule details
			rule := m.MilestoneRule
			if rule.MilestoneRuleID == 0 {
				t.Error("milestoneRule.milestoneRuleId is zero")
			}
			if rule.MilestoneStatistic.StatisticDesc == "" {
				t.Error("milestoneStatistic.statisticDesc is empty")
			}
			if rule.OrgType.OrgTypeCode == "" {
				t.Error("orgType.orgTypeCode is empty")
			}
			return
		}
	}
	t.Fatal("no achieved milestone found in fixture")
}

func TestMilestonesService_List_QueryParams(t *testing.T) {
	fixture := loadFixture(t, "testdata/milestones/list.json")

	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Milestones.List(context.Background(),
		WithSeason(2024),
		WithOrgType("S"),
		WithShowFirsts(true),
	)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	for _, want := range []string{"season=2024", "orgType=S", "showFirsts=true"} {
		if !containsParam(capturedQuery, want) {
			t.Errorf("query %q missing expected param %q", capturedQuery, want)
		}
	}
}

func TestMilestonesService_List_RepeatedParams(t *testing.T) {
	fixture := loadFixture(t, "testdata/milestones/list.json")

	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Milestones.List(context.Background(),
		WithMilestoneStatistics(1009, 1007),
	)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	// Should produce repeated params: milestoneStatistics=1007&milestoneStatistics=1009
	// (url.Values sorts keys alphabetically)
	count := strings.Count(capturedQuery, "milestoneStatistics=")
	if count != 2 {
		t.Errorf("expected 2 milestoneStatistics params, got %d in %q", count, capturedQuery)
	}
	if !strings.Contains(capturedQuery, "milestoneStatistics=1009") {
		t.Errorf("query %q missing milestoneStatistics=1009", capturedQuery)
	}
	if !strings.Contains(capturedQuery, "milestoneStatistics=1007") {
		t.Errorf("query %q missing milestoneStatistics=1007", capturedQuery)
	}
}

func TestMilestonesService_Types(t *testing.T) {
	fixture := loadFixture(t, "testdata/milestones/types.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	types, err := client.Milestones.Types(context.Background())
	if err != nil {
		t.Fatalf("Types() error = %v", err)
	}

	if capturedPath != "/api/v1/milestoneTypes" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/milestoneTypes")
	}

	if len(types) != 2 {
		t.Fatalf("Types() returned %d, want 2", len(types))
	}

	if types[0].MilestoneTypeCode != "C" {
		t.Errorf("types[0].Code = %q, want %q", types[0].MilestoneTypeCode, "C")
	}
}

func TestMilestonesService_Statistics(t *testing.T) {
	fixture := loadFixture(t, "testdata/milestones/statistics.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	stats, err := client.Milestones.Statistics(context.Background())
	if err != nil {
		t.Fatalf("Statistics() error = %v", err)
	}

	if capturedPath != "/api/v1/milestoneStatistics" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/milestoneStatistics")
	}

	if len(stats) == 0 {
		t.Fatal("Statistics() returned empty slice")
	}

	// Find Home Runs stat
	found := false
	for _, s := range stats {
		if s.StatisticID == 1009 && s.StatisticDesc == "Home Runs" {
			found = true
			if s.Category != "BATTER" {
				t.Errorf("HR category = %q, want BATTER", s.Category)
			}
			break
		}
	}
	if !found {
		t.Error("Home Runs (ID 1009) not found in statistics")
	}
}

func TestMilestonesService_Durations(t *testing.T) {
	fixture := loadFixture(t, "testdata/milestones/durations.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	durations, err := client.Milestones.Durations(context.Background())
	if err != nil {
		t.Fatalf("Durations() error = %v", err)
	}

	if capturedPath != "/api/v1/milestoneDurations" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/milestoneDurations")
	}

	if len(durations) != 4 {
		t.Fatalf("Durations() returned %d, want 4", len(durations))
	}

	if durations[0].MilestoneDurationCode != "C" {
		t.Errorf("durations[0].Code = %q, want %q", durations[0].MilestoneDurationCode, "C")
	}
}

func TestMilestonesService_AchievementStatuses(t *testing.T) {
	fixture := loadFixture(t, "testdata/milestones/achievement_statuses.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	statuses, err := client.Milestones.AchievementStatuses(context.Background())
	if err != nil {
		t.Fatalf("AchievementStatuses() error = %v", err)
	}

	if capturedPath != "/api/v1/achievementStatuses" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/achievementStatuses")
	}

	if len(statuses) != 3 {
		t.Fatalf("AchievementStatuses() returned %d, want 3", len(statuses))
	}

	// Note: uses "achievementType*" field names, not "achievementStatus*"
	if statuses[0].AchievementTypeCode != "A" {
		t.Errorf("statuses[0].Code = %q, want %q", statuses[0].AchievementTypeCode, "A")
	}
	if statuses[0].AchievementTypeText != "Achieved" {
		t.Errorf("statuses[0].Text = %q, want %q", statuses[0].AchievementTypeText, "Achieved")
	}
}

func TestMilestonesService_Lookups(t *testing.T) {
	fixture := loadFixture(t, "testdata/milestones/lookups.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	lookups, err := client.Milestones.Lookups(context.Background())
	if err != nil {
		t.Fatalf("Lookups() error = %v", err)
	}

	if capturedPath != "/api/v1/milestoneLookups" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/milestoneLookups")
	}

	if lookups == nil {
		t.Fatal("Lookups() returned nil")
	}

	if len(lookups.AchievementStatuses) == 0 {
		t.Error("lookups.AchievementStatuses is empty")
	}
	if len(lookups.MilestoneTypes) == 0 {
		t.Error("lookups.MilestoneTypes is empty")
	}
	if len(lookups.MilestoneStatistics) == 0 {
		t.Error("lookups.MilestoneStatistics is empty")
	}
	if len(lookups.MilestoneDurations) == 0 {
		t.Error("lookups.MilestoneDurations is empty")
	}
}

func TestMilestonesService_List_APIError(t *testing.T) {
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
	milestones, err := client.Milestones.List(context.Background())

	if err == nil {
		t.Fatal("List() expected error for 400, got nil")
	}

	if milestones != nil {
		t.Errorf("List() expected nil on error, got %+v", milestones)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("List() error type = %T, want *APIError", err)
	}
}
