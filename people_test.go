package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/pmurley/go-mlb/models"
)

func TestPeopleService_Get(t *testing.T) {
	fixture := loadFixture(t, "testdata/people/get.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	person, err := client.People.Get(context.Background(), 592450)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if capturedPath != "/api/v1/people/592450" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/people/592450")
	}

	if person == nil {
		t.Fatal("Get() returned nil")
	}

	if person.ID != 592450 {
		t.Errorf("person.ID = %d, want 592450", person.ID)
	}

	if person.FullName != "Aaron Judge" {
		t.Errorf("person.FullName = %q, want %q", person.FullName, "Aaron Judge")
	}
}

func TestPeopleService_Get_NotFound(t *testing.T) {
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
	person, err := client.People.Get(context.Background(), 999999)

	if err == nil {
		t.Fatal("Get() expected error for 404, got nil")
	}

	if person != nil {
		t.Errorf("Get() expected nil person on error, got %+v", person)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Get() error type = %T, want *APIError", err)
	}

	if !apiErr.IsNotFound() {
		t.Errorf("apiErr.IsNotFound() = false, want true")
	}
}

func TestPeopleService_List(t *testing.T) {
	fixture := loadFixture(t, "testdata/people/list.json")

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
	people, err := client.People.List(context.Background(), []int{592450, 660271})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if capturedPath != "/api/v1/people" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/people")
	}

	// Verify personIds query param is present
	wantParam := "personIds=592450%2C660271"
	if capturedQuery != wantParam {
		t.Errorf("query = %q, want %q", capturedQuery, wantParam)
	}

	if len(people) != 2 {
		t.Fatalf("List() returned %d people, want 2", len(people))
	}
}

func TestPeopleService_Search(t *testing.T) {
	fixture := loadFixture(t, "testdata/people/search.json")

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
	people, err := client.People.Search(context.Background(), WithNames("judge"), WithActiveStatus("Y"))
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}

	if capturedPath != "/api/v1/people/search" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/people/search")
	}

	if capturedQuery == "" {
		t.Error("query is empty, expected names and activeStatus params")
	}

	if len(people) == 0 {
		t.Fatal("Search() returned empty slice")
	}
}

func TestPeopleService_Stats(t *testing.T) {
	fixture := loadFixture(t, "testdata/people/stats.json")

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
	stats, err := client.People.Stats(context.Background(), 592450,
		WithStatType(models.StatTypeSeason), WithStatGroup(models.StatGroupHitting), WithSeason(2024))
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}

	if capturedPath != "/api/v1/people/592450/stats" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/people/592450/stats")
	}

	if capturedQuery == "" {
		t.Error("query is empty, expected stats, group, and season params")
	}

	if len(stats) == 0 {
		t.Fatal("Stats() returned empty slice")
	}

	if len(stats[0].Splits) == 0 {
		t.Error("stats[0].Splits is empty")
	}
}

func TestPeopleService_GameStats(t *testing.T) {
	fixture := loadFixture(t, "testdata/people/game_stats.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	stats, err := client.People.GameStats(context.Background(), 592450, 746418)
	if err != nil {
		t.Fatalf("GameStats() error = %v", err)
	}

	wantPath := "/api/v1/people/592450/stats/game/746418"
	if capturedPath != wantPath {
		t.Errorf("path = %q, want %q", capturedPath, wantPath)
	}

	if len(stats) == 0 {
		t.Fatal("GameStats() returned empty slice")
	}
}

func TestPeopleService_Awards(t *testing.T) {
	fixture := loadFixture(t, "testdata/people/awards.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	awards, err := client.People.Awards(context.Background(), 592450)
	if err != nil {
		t.Fatalf("Awards() error = %v", err)
	}

	if capturedPath != "/api/v1/people/592450/awards" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/people/592450/awards")
	}

	if len(awards) == 0 {
		t.Fatal("Awards() returned empty slice")
	}

	found := false
	for _, a := range awards {
		if a.ID != "" && a.Name != "" {
			found = true
			break
		}
	}
	if !found {
		t.Error("no award with non-empty ID and Name found")
	}
}

func TestPeopleService_FreeAgents(t *testing.T) {
	fixture := loadFixture(t, "testdata/people/free_agents.json")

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
	agents, err := client.People.FreeAgents(context.Background(), 2024)
	if err != nil {
		t.Fatalf("FreeAgents() error = %v", err)
	}

	if capturedPath != "/api/v1/people/freeAgents" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/people/freeAgents")
	}

	if capturedQuery != "season=2024" {
		t.Errorf("query = %q, want %q", capturedQuery, "season=2024")
	}

	if len(agents) == 0 {
		t.Fatal("FreeAgents() returned empty slice")
	}

	if agents[0].Player.ID == 0 {
		t.Error("agents[0].Player.ID is zero")
	}
}

func TestPeopleService_Changes(t *testing.T) {
	fixture := loadFixture(t, "testdata/people/changes.json")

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

	ts := time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC)
	people, err := client.People.Changes(context.Background(), ts)
	if err != nil {
		t.Fatalf("Changes() error = %v", err)
	}

	if capturedPath != "/api/v1/people/changes" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/people/changes")
	}

	wantParam := "updatedSince=2024-12-01T00%3A00%3A00Z"
	if capturedQuery != wantParam {
		t.Errorf("query = %q, want %q", capturedQuery, wantParam)
	}

	if len(people) == 0 {
		t.Fatal("Changes() returned empty slice")
	}
}
