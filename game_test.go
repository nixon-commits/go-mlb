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

func TestGameService_Linescore(t *testing.T) {
	fixture := loadFixture(t, "testdata/game/linescore.json")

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
	ls, err := client.Game.Linescore(context.Background(), 744834)
	if err != nil {
		t.Fatalf("Linescore() error = %v", err)
	}

	// Verify URL path
	if capturedPath != "/api/v1/game/744834/linescore" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/game/744834/linescore")
	}

	// Verify no unexpected query params
	if capturedQuery != "" {
		t.Errorf("query = %q, want empty", capturedQuery)
	}

	// Verify top-level fields
	if ls == nil {
		t.Fatal("Linescore() returned nil")
	}
	if ls.CurrentInning == nil || *ls.CurrentInning != 9 {
		t.Errorf("CurrentInning = %v, want 9", ls.CurrentInning)
	}
	if ls.ScheduledInnings == nil || *ls.ScheduledInnings != 9 {
		t.Errorf("ScheduledInnings = %v, want 9", ls.ScheduledInnings)
	}
	if ls.IsTopInning == nil || *ls.IsTopInning != true {
		t.Errorf("IsTopInning = %v, want true", ls.IsTopInning)
	}

	// Verify innings
	if len(ls.Innings) != 9 {
		t.Fatalf("len(Innings) = %d, want 9", len(ls.Innings))
	}
	if ls.Innings[0].Num != 1 {
		t.Errorf("Innings[0].Num = %d, want 1", ls.Innings[0].Num)
	}
	if ls.Innings[0].OrdinalNum != "1st" {
		t.Errorf("Innings[0].OrdinalNum = %q, want %q", ls.Innings[0].OrdinalNum, "1st")
	}

	// Verify 9th inning home runs is absent (home didn't bat bottom 9)
	ninthHome := ls.Innings[8].Home
	if ninthHome.Runs != nil {
		t.Errorf("Innings[8].Home.Runs = %v, want nil (home didn't bat)", *ninthHome.Runs)
	}
	// But hits/errors/leftOnBase are present
	if ninthHome.Hits == nil {
		t.Error("Innings[8].Home.Hits is nil, want non-nil")
	}

	// Verify team totals
	if ls.Teams.Home == nil {
		t.Fatal("Teams.Home is nil")
	}
	if ls.Teams.Home.Runs == nil || *ls.Teams.Home.Runs != 1 {
		t.Errorf("Teams.Home.Runs = %v, want 1", ls.Teams.Home.Runs)
	}
	if ls.Teams.Away == nil {
		t.Fatal("Teams.Away is nil")
	}
	if ls.Teams.Away.Runs == nil || *ls.Teams.Away.Runs != 0 {
		t.Errorf("Teams.Away.Runs = %v, want 0", ls.Teams.Away.Runs)
	}

	// Verify IsWinner on completed game
	if ls.Teams.Home.IsWinner == nil || *ls.Teams.Home.IsWinner != true {
		t.Errorf("Teams.Home.IsWinner = %v, want true", ls.Teams.Home.IsWinner)
	}
	if ls.Teams.Away.IsWinner == nil || *ls.Teams.Away.IsWinner != false {
		t.Errorf("Teams.Away.IsWinner = %v, want false", ls.Teams.Away.IsWinner)
	}

	// Verify defense
	if ls.Defense == nil {
		t.Fatal("Defense is nil")
	}
	if ls.Defense.Pitcher == nil || ls.Defense.Pitcher.ID == 0 {
		t.Error("Defense.Pitcher is nil or has zero ID")
	}
	if ls.Defense.Catcher == nil || ls.Defense.Catcher.ID == 0 {
		t.Error("Defense.Catcher is nil or has zero ID")
	}
	if ls.Defense.Team == nil || ls.Defense.Team.ID == 0 {
		t.Error("Defense.Team is nil or has zero ID")
	}
	if ls.Defense.BattingOrder == nil || *ls.Defense.BattingOrder != 6 {
		t.Errorf("Defense.BattingOrder = %v, want 6", ls.Defense.BattingOrder)
	}

	// Verify offense
	if ls.Offense == nil {
		t.Fatal("Offense is nil")
	}
	if ls.Offense.Batter == nil || ls.Offense.Batter.ID == 0 {
		t.Error("Offense.Batter is nil or has zero ID")
	}
	if ls.Offense.Team == nil || ls.Offense.Team.ID == 0 {
		t.Error("Offense.Team is nil or has zero ID")
	}

	// Verify balls/strikes/outs
	if ls.Balls == nil || ls.Strikes == nil || ls.Outs == nil {
		t.Error("Balls/Strikes/Outs should not be nil for completed game")
	}
	if *ls.Outs != 3 {
		t.Errorf("Outs = %d, want 3", *ls.Outs)
	}
}

func TestGameService_Linescore_WithTimecode(t *testing.T) {
	fixture := loadFixture(t, "testdata/game/linescore.json")

	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Game.Linescore(context.Background(), 744834, WithTimecode("20240704_160000"))
	if err != nil {
		t.Fatalf("Linescore() error = %v", err)
	}

	if !strings.Contains(capturedQuery, "timecode=20240704_160000") {
		t.Errorf("query = %q, missing timecode", capturedQuery)
	}
}

func TestGameService_Linescore_APIError(t *testing.T) {
	errBody, _ := json.Marshal(map[string]any{
		"messageNumber": 2,
		"message":       "Game data couldn't be found",
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write(errBody)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	ls, err := client.Game.Linescore(context.Background(), 99999)

	if err == nil {
		t.Fatal("Linescore() expected error for 404, got nil")
	}

	if ls != nil {
		t.Errorf("Linescore() expected nil result on error, got %+v", ls)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Linescore() error type = %T, want *APIError", err)
	}
}
