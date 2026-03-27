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

func TestGameService_Boxscore(t *testing.T) {
	fixture := loadFixture(t, "testdata/game/boxscore.json")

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
	bs, err := client.Game.Boxscore(context.Background(), 744834)
	if err != nil {
		t.Fatalf("Boxscore() error = %v", err)
	}

	// Verify URL path
	if capturedPath != "/api/v1/game/744834/boxscore" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/game/744834/boxscore")
	}

	// Verify no unexpected query params
	if capturedQuery != "" {
		t.Errorf("query = %q, want empty", capturedQuery)
	}

	if bs == nil {
		t.Fatal("Boxscore() returned nil")
	}

	// Verify teams
	if bs.Teams.Home == nil {
		t.Fatal("Teams.Home is nil")
	}
	if bs.Teams.Away == nil {
		t.Fatal("Teams.Away is nil")
	}
	if bs.Teams.Home.Team == nil || bs.Teams.Home.Team.ID != 120 {
		t.Errorf("Teams.Home.Team.ID = %v, want 120", bs.Teams.Home.Team)
	}
	if bs.Teams.Away.Team == nil || bs.Teams.Away.Team.ID != 121 {
		t.Errorf("Teams.Away.Team.ID = %v, want 121", bs.Teams.Away.Team)
	}

	// Verify team batting stats
	homeBatting := bs.Teams.Home.TeamStats.Batting
	if homeBatting == nil {
		t.Fatal("Teams.Home.TeamStats.Batting is nil")
	}
	if homeBatting.Hits == nil || *homeBatting.Hits != 5 {
		t.Errorf("Home batting hits = %v, want 5", homeBatting.Hits)
	}
	if homeBatting.HomeRuns == nil || *homeBatting.HomeRuns != 1 {
		t.Errorf("Home batting homeRuns = %v, want 1", homeBatting.HomeRuns)
	}
	if homeBatting.Runs == nil || *homeBatting.Runs != 1 {
		t.Errorf("Home batting runs = %v, want 1", homeBatting.Runs)
	}
	// Team-level batting has rate stats
	if homeBatting.Avg == nil || *homeBatting.Avg == "" {
		t.Error("Home batting avg is nil or empty")
	}

	// Verify team pitching stats
	homePitching := bs.Teams.Home.TeamStats.Pitching
	if homePitching == nil {
		t.Fatal("Teams.Home.TeamStats.Pitching is nil")
	}
	if homePitching.StrikeOuts == nil || *homePitching.StrikeOuts != 10 {
		t.Errorf("Home pitching strikeOuts = %v, want 10", homePitching.StrikeOuts)
	}

	// Verify team fielding stats
	if bs.Teams.Home.TeamStats.Fielding == nil {
		t.Error("Teams.Home.TeamStats.Fielding is nil")
	}

	// Verify player map
	if len(bs.Teams.Home.Players) == 0 {
		t.Fatal("Teams.Home.Players is empty")
	}
	// Check leadoff batter by "ID" + playerID key
	leadoff, ok := bs.Teams.Home.Players["ID682928"]
	if !ok {
		t.Fatal("Teams.Home.Players missing key ID682928 (CJ Abrams)")
	}
	if leadoff.Person.FullName != "CJ Abrams" {
		t.Errorf("leadoff person = %q, want %q", leadoff.Person.FullName, "CJ Abrams")
	}
	if leadoff.Person.BoxscoreName == nil || *leadoff.Person.BoxscoreName != "Abrams" {
		t.Errorf("leadoff boxscoreName = %v, want %q", leadoff.Person.BoxscoreName, "Abrams")
	}
	if leadoff.BattingOrder == nil || *leadoff.BattingOrder != "100" {
		t.Errorf("leadoff battingOrder = %v, want %q", leadoff.BattingOrder, "100")
	}
	if leadoff.Stats.Batting == nil {
		t.Error("leadoff Stats.Batting is nil")
	}
	if leadoff.SeasonStats.Batting == nil {
		t.Error("leadoff SeasonStats.Batting is nil")
	}

	// Verify lineup arrays
	if len(bs.Teams.Home.BattingOrder) != 9 {
		t.Errorf("Home BattingOrder length = %d, want 9", len(bs.Teams.Home.BattingOrder))
	}
	if len(bs.Teams.Home.Batters) != 12 {
		t.Errorf("Home Batters length = %d, want 12", len(bs.Teams.Home.Batters))
	}
	if len(bs.Teams.Home.Pitchers) != 2 {
		t.Errorf("Home Pitchers length = %d, want 2", len(bs.Teams.Home.Pitchers))
	}

	// Verify officials
	if len(bs.Officials) != 4 {
		t.Fatalf("Officials length = %d, want 4", len(bs.Officials))
	}
	if bs.Officials[0].OfficialType != "Home Plate" {
		t.Errorf("Officials[0].OfficialType = %q, want %q", bs.Officials[0].OfficialType, "Home Plate")
	}
	if bs.Officials[0].Official.FullName != "Nate Tomlinson" {
		t.Errorf("Officials[0].Official.FullName = %q, want %q", bs.Officials[0].Official.FullName, "Nate Tomlinson")
	}

	// Verify top-level info
	if len(bs.Info) != 12 {
		t.Errorf("Info length = %d, want 12", len(bs.Info))
	}
	// Last info item has no Value (date entry)
	lastInfo := bs.Info[len(bs.Info)-1]
	if lastInfo.Value != nil {
		t.Errorf("last Info item Value = %v, want nil (date-only entry)", lastInfo.Value)
	}

	// Verify top performers
	if len(bs.TopPerformers) != 3 {
		t.Fatalf("TopPerformers length = %d, want 3", len(bs.TopPerformers))
	}
	if bs.TopPerformers[0].Type != "starter" {
		t.Errorf("TopPerformers[0].Type = %q, want %q", bs.TopPerformers[0].Type, "starter")
	}

	// Verify per-team info sections
	if len(bs.Teams.Home.Info) != 2 {
		t.Errorf("Home Info sections = %d, want 2", len(bs.Teams.Home.Info))
	}
	if bs.Teams.Home.Info[0].Title != "BATTING" {
		t.Errorf("Home Info[0].Title = %q, want %q", bs.Teams.Home.Info[0].Title, "BATTING")
	}
}

func TestGameService_Boxscore_WithTimecode(t *testing.T) {
	fixture := loadFixture(t, "testdata/game/boxscore.json")

	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Game.Boxscore(context.Background(), 744834, WithTimecode("20240704_160000"))
	if err != nil {
		t.Fatalf("Boxscore() error = %v", err)
	}

	if !strings.Contains(capturedQuery, "timecode=20240704_160000") {
		t.Errorf("query = %q, missing timecode", capturedQuery)
	}
}

func TestGameService_Boxscore_APIError(t *testing.T) {
	errBody, _ := json.Marshal(map[string]any{
		"messageNumber": 1,
		"message":       "Internal Server Error",
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write(errBody)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	bs, err := client.Game.Boxscore(context.Background(), 744834)

	if err == nil {
		t.Fatal("Boxscore() expected error for 500, got nil")
	}

	if bs != nil {
		t.Errorf("Boxscore() expected nil result on error, got %+v", bs)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Boxscore() error type = %T, want *APIError", err)
	}
}
