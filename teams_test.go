package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"

	"github.com/pmurley/go-mlb/models"
)

// loadFixture reads a test fixture file and returns its contents.
func loadFixture(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read fixture %s: %v", path, err)
	}
	return data
}

func TestTeamsService_List(t *testing.T) {
	fixture := loadFixture(t, "testdata/teams/list.json")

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
	teams, err := client.Teams.List(context.Background(), WithSportID(1))
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if capturedPath != "/api/v1/teams" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/teams")
	}

	if capturedQuery != "sportId=1" {
		t.Errorf("query = %q, want %q", capturedQuery, "sportId=1")
	}

	if len(teams) == 0 {
		t.Fatal("List() returned empty teams slice")
	}

	// Verify at least one team has a non-zero ID and non-empty name.
	found := false
	for _, tm := range teams {
		if tm.ID != 0 && tm.Name != "" {
			found = true
			break
		}
	}
	if !found {
		t.Error("no team with non-zero ID and non-empty name found")
	}
}

func TestTeamsService_Get(t *testing.T) {
	fixture := loadFixture(t, "testdata/teams/get.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	team, err := client.Teams.Get(context.Background(), 147)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if capturedPath != "/api/v1/teams/147" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/teams/147")
	}

	if team == nil {
		t.Fatal("Get() returned nil team")
	}

	if team.ID != 147 {
		t.Errorf("team.ID = %d, want 147", team.ID)
	}

	if team.Abbreviation == "" {
		t.Error("team.Abbreviation is empty")
	}
}

func TestTeamsService_Get_NotFound(t *testing.T) {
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
	team, err := client.Teams.Get(context.Background(), 999999)

	if err == nil {
		t.Fatal("Get() expected error for 404, got nil")
	}

	if team != nil {
		t.Errorf("Get() expected nil team on error, got %+v", team)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Get() error type = %T, want *APIError", err)
	}

	if !apiErr.IsNotFound() {
		t.Errorf("apiErr.IsNotFound() = false, want true (StatusCode = %d)", apiErr.StatusCode)
	}
}

func TestTeamsService_Affiliates(t *testing.T) {
	fixture := loadFixture(t, "testdata/teams/affiliates.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	affiliates, err := client.Teams.Affiliates(context.Background(), 147)
	if err != nil {
		t.Fatalf("Affiliates() error = %v", err)
	}

	wantPath := fmt.Sprintf("/api/v1/teams/147/affiliates")
	if capturedPath != wantPath {
		t.Errorf("path = %q, want %q", capturedPath, wantPath)
	}

	if len(affiliates) == 0 {
		t.Fatal("Affiliates() returned empty slice")
	}
}

func TestTeamsService_Roster(t *testing.T) {
	fixture := loadFixture(t, "testdata/teams/roster.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	roster, err := client.Teams.Roster(context.Background(), 147)
	if err != nil {
		t.Fatalf("Roster() error = %v", err)
	}

	if capturedPath != "/api/v1/teams/147/roster" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/teams/147/roster")
	}

	if len(roster) == 0 {
		t.Fatal("Roster() returned empty slice")
	}

	found := false
	for _, entry := range roster {
		if entry.Person.ID != 0 && entry.Position.Code != "" {
			found = true
			break
		}
	}
	if !found {
		t.Error("no roster entry with non-zero Person.ID and non-empty Position.Code found")
	}
}

func TestTeamsService_Coaches(t *testing.T) {
	fixture := loadFixture(t, "testdata/teams/coaches.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	coaches, err := client.Teams.Coaches(context.Background(), 147)
	if err != nil {
		t.Fatalf("Coaches() error = %v", err)
	}

	if capturedPath != "/api/v1/teams/147/coaches" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/teams/147/coaches")
	}

	if len(coaches) == 0 {
		t.Fatal("Coaches() returned empty slice")
	}

	found := false
	for _, entry := range coaches {
		if entry.Job != "" {
			found = true
			break
		}
	}
	if !found {
		t.Error("no coach entry with non-empty Job found")
	}
}

func TestTeamsService_Alumni(t *testing.T) {
	fixture := loadFixture(t, "testdata/teams/alumni.json")

	var capturedPath string
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		capturedQuery = r.URL.Query().Get("season")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	alumni, err := client.Teams.Alumni(context.Background(), 147, WithSeason(2023))
	if err != nil {
		t.Fatalf("Alumni() error = %v", err)
	}

	if capturedPath != "/api/v1/teams/147/alumni" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/teams/147/alumni")
	}

	if capturedQuery != "2023" {
		t.Errorf("season query param = %q, want %q", capturedQuery, "2023")
	}

	if len(alumni) == 0 {
		t.Fatal("Alumni() returned empty slice")
	}

	found := false
	for _, person := range alumni {
		if person.FullName != "" {
			found = true
			break
		}
	}
	if !found {
		t.Error("no alumni entry with non-empty FullName found")
	}
}

func TestTeamsService_Stats(t *testing.T) {
	fixture := loadFixture(t, "testdata/teams/stats.json")

	var capturedPath string
	var capturedQuery url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		capturedQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	stats, err := client.Teams.Stats(
		context.Background(),
		147,
		WithStatType(models.StatTypeSeason),
		WithStatGroup(models.StatGroupHitting),
	)
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}

	if capturedPath != "/api/v1/teams/147/stats" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/teams/147/stats")
	}

	if capturedQuery.Get("stats") != "season" {
		t.Errorf("stats query param = %q, want %q", capturedQuery.Get("stats"), "season")
	}

	if capturedQuery.Get("group") != "hitting" {
		t.Errorf("group query param = %q, want %q", capturedQuery.Get("group"), "hitting")
	}

	if len(stats) == 0 {
		t.Fatal("Stats() returned empty slice")
	}

	found := false
	for _, sg := range stats {
		if len(sg.Splits) > 0 && sg.Splits[0].Stat != nil {
			found = true
			break
		}
	}
	if !found {
		t.Error("no stat group with at least one split with non-nil Stat map found")
	}
}

func TestTeamsService_Leaders(t *testing.T) {
	fixture := loadFixture(t, "testdata/teams/leaders.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	leaders, err := client.Teams.Leaders(context.Background(), 147)
	if err != nil {
		t.Fatalf("Leaders() error = %v", err)
	}

	if capturedPath != "/api/v1/teams/147/leaders" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/teams/147/leaders")
	}

	if len(leaders) == 0 {
		t.Fatal("Leaders() returned empty slice")
	}

	found := false
	for _, cat := range leaders {
		for _, leader := range cat.Leaders {
			if leader.Person.ID != 0 {
				found = true
				break
			}
		}
		if found {
			break
		}
	}
	if !found {
		t.Error("no leader category with at least one leader with non-zero Person.ID found")
	}
}
