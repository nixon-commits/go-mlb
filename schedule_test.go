package mlb

import (
	"context"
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
