package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/pmurley/go-mlb/models"
)

func TestScheduleService_Games(t *testing.T) {
	fixture := loadFixture(t, "testdata/schedule/games.json")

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
	resp, err := client.Schedule.Games(context.Background(), WithSportID(1), WithDate("2024-07-04"))
	if err != nil {
		t.Fatalf("Games() error = %v", err)
	}

	if capturedPath != "/api/v1/schedule" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/schedule")
	}

	if capturedQuery == "" {
		t.Error("query is empty, expected sportId and date params")
	}

	if resp == nil {
		t.Fatal("Games() returned nil")
	}

	if resp.TotalGames == 0 {
		t.Error("resp.TotalGames is zero")
	}

	if len(resp.Dates) == 0 {
		t.Fatal("resp.Dates is empty")
	}

	if len(resp.Dates[0].Games) == 0 {
		t.Fatal("resp.Dates[0].Games is empty")
	}

	game := resp.Dates[0].Games[0]
	if game.GamePk == 0 {
		t.Error("game.GamePk is zero")
	}
	if game.Teams.Away.Team.Name == "" {
		t.Error("game.Teams.Away.Team.Name is empty")
	}
}

func TestScheduleService_Events(t *testing.T) {
	fixture := loadFixture(t, "testdata/schedule/events.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	resp, err := client.Schedule.Events(context.Background(), WithSportID(1), WithDate("2024-07-04"))
	if err != nil {
		t.Fatalf("Events() error = %v", err)
	}

	if capturedPath != "/api/v1/schedule/events" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/schedule/events")
	}

	if resp == nil {
		t.Fatal("Events() returned nil")
	}

	// Verify events deserialized with correct field mapping
	if len(resp.Dates) > 0 {
		for _, date := range resp.Dates {
			for _, event := range date.Events {
				if event.Name != "" && event.EventType.Name == "" {
					t.Errorf("event %q has empty EventType.Name, expected non-empty", event.Name)
				}
				break
			}
			break
		}
	}
}

func TestScheduleService_Games_APIError(t *testing.T) {
	errBody, _ := json.Marshal(map[string]any{
		"messageNumber": 7,
		"message":       "Missing required parameter sportId or gamePk",
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write(errBody)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	resp, err := client.Schedule.Games(context.Background())

	if err == nil {
		t.Fatal("Games() expected error for 400, got nil")
	}

	if resp != nil {
		t.Errorf("Games() expected nil resp on error, got %+v", resp)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Games() error type = %T, want *APIError", err)
	}
}

func TestScheduleService_Postseason(t *testing.T) {
	fixture := loadFixture(t, "testdata/schedule/postseason.json")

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
	resp, err := client.Schedule.Postseason(context.Background(), 2024, WithGameTypes(models.GameTypeWorldSeries))
	if err != nil {
		t.Fatalf("Postseason() error = %v", err)
	}

	if capturedPath != "/api/v1/schedule/postseason" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/schedule/postseason")
	}

	if capturedQuery == "" {
		t.Error("query is empty, expected season param")
	}

	if resp == nil {
		t.Fatal("Postseason() returned nil")
	}

	if resp.TotalGames == 0 {
		t.Error("resp.TotalGames is zero")
	}
}

func TestScheduleService_PostseasonSeries(t *testing.T) {
	fixture := loadFixture(t, "testdata/schedule/postseason_series.json")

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
	resp, err := client.Schedule.PostseasonSeries(context.Background(), 2024)
	if err != nil {
		t.Fatalf("PostseasonSeries() error = %v", err)
	}

	if capturedPath != "/api/v1/schedule/postseason/series" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/schedule/postseason/series")
	}

	if capturedQuery != "season=2024" {
		t.Errorf("query = %q, want %q", capturedQuery, "season=2024")
	}

	if resp == nil {
		t.Fatal("PostseasonSeries() returned nil")
	}

	if len(resp.Series) == 0 {
		t.Fatal("resp.Series is empty")
	}

	if resp.Series[0].Series.ID == "" {
		t.Error("resp.Series[0].Series.ID is empty")
	}
}

func TestScheduleService_TiedGames(t *testing.T) {
	fixture := loadFixture(t, "testdata/schedule/tied_games.json")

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
	resp, err := client.Schedule.TiedGames(context.Background(), 2016)
	if err != nil {
		t.Fatalf("TiedGames() error = %v", err)
	}

	if capturedPath != "/api/v1/schedule/games/tied" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/schedule/games/tied")
	}

	if capturedQuery != "season=2016" {
		t.Errorf("query = %q, want %q", capturedQuery, "season=2016")
	}

	if resp == nil {
		t.Fatal("TiedGames() returned nil")
	}
}
