package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestJobsService_List(t *testing.T) {
	fixture := loadFixture(t, "testdata/jobs/list.json")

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
	roster, err := client.Jobs.List(context.Background(), "UMPR")
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if capturedPath != "/api/v1/jobs" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/jobs")
	}

	if capturedQuery != "jobType=UMPR" {
		t.Errorf("query = %q, want %q", capturedQuery, "jobType=UMPR")
	}

	if len(roster) != 2 {
		t.Fatalf("List() returned %d entries, want 2", len(roster))
	}

	entry := roster[0]
	if entry.Person.ID != 596809 {
		t.Errorf("roster[0].Person.ID = %d, want 596809", entry.Person.ID)
	}
	if entry.Person.FullName != "Ryan Additon" {
		t.Errorf("roster[0].Person.FullName = %q, want %q", entry.Person.FullName, "Ryan Additon")
	}
	if entry.JerseyNumber != "67" {
		t.Errorf("roster[0].JerseyNumber = %q, want %q", entry.JerseyNumber, "67")
	}
	if entry.JobID != "UMPR" {
		t.Errorf("roster[0].JobID = %q, want %q", entry.JobID, "UMPR")
	}
}

func TestJobsService_List_WithOptions(t *testing.T) {
	fixture := loadFixture(t, "testdata/jobs/list.json")

	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Jobs.List(context.Background(), "MNGR", WithSportID(1), WithDate("2024-06-15"))
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	for _, want := range []string{"jobType=MNGR", "sportId=1", "date=2024-06-15"} {
		if !contains(capturedQuery, want) {
			t.Errorf("query %q missing expected param %q", capturedQuery, want)
		}
	}
}

func TestJobsService_Umpires(t *testing.T) {
	fixture := loadFixture(t, "testdata/jobs/umpires.json")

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
	roster, err := client.Jobs.Umpires(context.Background(), WithSeason(2024))
	if err != nil {
		t.Fatalf("Umpires() error = %v", err)
	}

	if capturedPath != "/api/v1/jobs/umpires" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/jobs/umpires")
	}

	if capturedQuery != "season=2024" {
		t.Errorf("query = %q, want %q", capturedQuery, "season=2024")
	}

	if len(roster) != 1 {
		t.Fatalf("Umpires() returned %d entries, want 1", len(roster))
	}

	if roster[0].Job != "Umpire" {
		t.Errorf("roster[0].Job = %q, want %q", roster[0].Job, "Umpire")
	}
}

func TestJobsService_OfficialScorers(t *testing.T) {
	fixture := loadFixture(t, "testdata/jobs/scorers.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	roster, err := client.Jobs.OfficialScorers(context.Background())
	if err != nil {
		t.Fatalf("OfficialScorers() error = %v", err)
	}

	if capturedPath != "/api/v1/jobs/officialScorers" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/jobs/officialScorers")
	}

	if len(roster) != 1 {
		t.Fatalf("OfficialScorers() returned %d entries, want 1", len(roster))
	}

	if roster[0].JobID != "SCOR" {
		t.Errorf("roster[0].JobID = %q, want %q", roster[0].JobID, "SCOR")
	}
}

func TestJobsService_Datacasters(t *testing.T) {
	fixture := loadFixture(t, "testdata/jobs/datacasters.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	roster, err := client.Jobs.Datacasters(context.Background())
	if err != nil {
		t.Fatalf("Datacasters() error = %v", err)
	}

	if capturedPath != "/api/v1/jobs/datacasters" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/jobs/datacasters")
	}

	if len(roster) != 1 {
		t.Fatalf("Datacasters() returned %d entries, want 1", len(roster))
	}

	if roster[0].JobID != "MSTR" {
		t.Errorf("roster[0].JobID = %q, want %q", roster[0].JobID, "MSTR")
	}
}

func TestJobsService_List_APIError(t *testing.T) {
	errBody, _ := json.Marshal(map[string]any{
		"messageNumber": 5,
		"message":       "Required request parameter 'jobType' for method parameter type String is not present",
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write(errBody)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	roster, err := client.Jobs.List(context.Background(), "")

	if err == nil {
		t.Fatal("List() expected error for 400, got nil")
	}

	if roster != nil {
		t.Errorf("List() expected nil on error, got %+v", roster)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("List() error type = %T, want *APIError", err)
	}
}
