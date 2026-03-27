package mlb

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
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
