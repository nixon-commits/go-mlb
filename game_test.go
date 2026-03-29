package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pmurley/go-mlb/models"
)

func TestGameService_LiveFeed(t *testing.T) {
	fixture := loadFixture(t, "testdata/game/live_feed.json")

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
	feed, err := client.Game.LiveFeed(context.Background(), 744834)
	if err != nil {
		t.Fatalf("LiveFeed() error = %v", err)
	}

	// Verify URL path uses v1.1
	if capturedPath != "/api/v1.1/game/744834/feed/live" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1.1/game/744834/feed/live")
	}
	if capturedQuery != "" {
		t.Errorf("query = %q, want empty", capturedQuery)
	}

	if feed == nil {
		t.Fatal("LiveFeed() returned nil")
	}

	// Verify top-level fields
	if feed.GamePk != 744834 {
		t.Errorf("GamePk = %d, want 744834", feed.GamePk)
	}

	// Verify metaData
	if feed.MetaData.Wait != 10 {
		t.Errorf("MetaData.Wait = %d, want 10", feed.MetaData.Wait)
	}
	if feed.MetaData.TimeStamp == "" {
		t.Error("MetaData.TimeStamp is empty")
	}

	// Verify gameData.game
	if feed.GameData.Game.Pk != 744834 {
		t.Errorf("GameData.Game.Pk = %d, want 744834", feed.GameData.Game.Pk)
	}
	if feed.GameData.Game.Type != "R" {
		t.Errorf("GameData.Game.Type = %q, want %q", feed.GameData.Game.Type, "R")
	}
	if feed.GameData.Game.Season != "2024" {
		t.Errorf("GameData.Game.Season = %q, want %q", feed.GameData.Game.Season, "2024")
	}

	// Verify gameData.status
	if feed.GameData.Status.AbstractGameState != "Final" {
		t.Errorf("Status.AbstractGameState = %q, want %q", feed.GameData.Status.AbstractGameState, "Final")
	}
	if feed.GameData.Status.StatusCode != "F" {
		t.Errorf("Status.StatusCode = %q, want %q", feed.GameData.Status.StatusCode, "F")
	}

	// Verify gameData.datetime
	if feed.GameData.DateTime.OfficialDate != "2024-07-04" {
		t.Errorf("DateTime.OfficialDate = %q, want %q", feed.GameData.DateTime.OfficialDate, "2024-07-04")
	}
	if feed.GameData.DateTime.DayNight != "day" {
		t.Errorf("DateTime.DayNight = %q, want %q", feed.GameData.DateTime.DayNight, "day")
	}

	// Verify gameData.teams (reuses Team type)
	if feed.GameData.Teams.Home.ID != 120 {
		t.Errorf("Teams.Home.ID = %d, want 120", feed.GameData.Teams.Home.ID)
	}
	if feed.GameData.Teams.Away.ID != 121 {
		t.Errorf("Teams.Away.ID = %d, want 121", feed.GameData.Teams.Away.ID)
	}

	// Verify gameData.players map
	if len(feed.GameData.Players) == 0 {
		t.Fatal("GameData.Players is empty")
	}
	player, ok := feed.GameData.Players["ID663623"]
	if !ok {
		t.Fatal("GameData.Players missing key ID663623")
	}
	if player.FullName != "Jake Irvin" {
		t.Errorf("player.FullName = %q, want %q", player.FullName, "Jake Irvin")
	}

	// Verify gameData.venue (reuses Venue type)
	if feed.GameData.Venue.ID != 3309 {
		t.Errorf("Venue.ID = %d, want 3309", feed.GameData.Venue.ID)
	}
	if feed.GameData.Venue.Name != "Nationals Park" {
		t.Errorf("Venue.Name = %q, want %q", feed.GameData.Venue.Name, "Nationals Park")
	}

	// Verify gameData.weather
	if feed.GameData.Weather == nil {
		t.Fatal("GameData.Weather is nil")
	}
	if feed.GameData.Weather.Condition == "" {
		t.Error("Weather.Condition is empty")
	}

	// Verify gameData.flags
	if feed.GameData.Flags == nil {
		t.Fatal("GameData.Flags is nil")
	}

	// Verify gameData.probablePitchers
	if feed.GameData.ProbablePitchers == nil {
		t.Fatal("ProbablePitchers is nil")
	}

	// Verify gameData.gameInfo
	if feed.GameData.GameInfo == nil {
		t.Fatal("GameInfo is nil")
	}
	if feed.GameData.GameInfo.Attendance == nil || *feed.GameData.GameInfo.Attendance == 0 {
		t.Error("GameInfo.Attendance is nil or zero")
	}

	// Verify liveData.plays (reuses PlayByPlayResponse)
	if len(feed.LiveData.Plays.AllPlays) == 0 {
		t.Error("LiveData.Plays.AllPlays is empty")
	}

	// Verify liveData.linescore (reuses Linescore)
	if feed.LiveData.Linescore.CurrentInning == nil {
		t.Error("LiveData.Linescore.CurrentInning is nil")
	}

	// Verify liveData.boxscore (reuses Boxscore)
	if feed.LiveData.Boxscore.Teams.Home == nil {
		t.Error("LiveData.Boxscore.Teams.Home is nil")
	}

	// Verify liveData.decisions (completed game)
	if feed.LiveData.Decisions == nil {
		t.Fatal("LiveData.Decisions is nil for completed game")
	}
	if feed.LiveData.Decisions.Winner == nil {
		t.Error("Decisions.Winner is nil")
	}
	if feed.LiveData.Decisions.Loser == nil {
		t.Error("Decisions.Loser is nil")
	}
}

func TestGameService_LiveFeed_WithTimecode(t *testing.T) {
	fixture := loadFixture(t, "testdata/game/live_feed.json")

	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Game.LiveFeed(context.Background(), 744834, WithTimecode("20240704_160000"))
	if err != nil {
		t.Fatalf("LiveFeed() error = %v", err)
	}

	if !strings.Contains(capturedQuery, "timecode=20240704_160000") {
		t.Errorf("query = %q, missing timecode", capturedQuery)
	}
}

func TestGameService_LiveFeed_APIError(t *testing.T) {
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
	feed, err := client.Game.LiveFeed(context.Background(), 744834)

	if err == nil {
		t.Fatal("LiveFeed() expected error for 400, got nil")
	}
	if feed != nil {
		t.Errorf("LiveFeed() expected nil result on error, got non-nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("LiveFeed() error type = %T, want *APIError", err)
	}
}

func TestGameService_Timestamps(t *testing.T) {
	fixture := loadFixture(t, "testdata/game/timestamps.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	ts, err := client.Game.Timestamps(context.Background(), 744834)
	if err != nil {
		t.Fatalf("Timestamps() error = %v", err)
	}

	// Verify URL path uses v1.1
	if capturedPath != "/api/v1.1/game/744834/feed/live/timestamps" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1.1/game/744834/feed/live/timestamps")
	}

	// Verify we got timestamps
	if len(ts) == 0 {
		t.Fatal("Timestamps() returned empty slice")
	}

	// Verify format of first timestamp (YYYYMMDD_HHMMSS)
	first := ts[0]
	if len(first) != 15 || first[8] != '_' {
		t.Errorf("first timestamp %q does not match YYYYMMDD_HHMMSS format", first)
	}

	// Verify sorted order
	for i := 1; i < len(ts); i++ {
		if ts[i] < ts[i-1] {
			t.Errorf("timestamps not sorted: [%d]=%q > [%d]=%q", i-1, ts[i-1], i, ts[i])
			break
		}
	}
}

func TestGameService_Timestamps_Empty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("[]"))
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	ts, err := client.Game.Timestamps(context.Background(), 999999999)
	if err != nil {
		t.Fatalf("Timestamps() error = %v", err)
	}
	if len(ts) != 0 {
		t.Errorf("Timestamps() = %v, want empty slice", ts)
	}
}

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

func TestGameService_PlayByPlay(t *testing.T) {
	fixture := loadFixture(t, "testdata/game/playbyplay.json")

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
	pbp, err := client.Game.PlayByPlay(context.Background(), 744834)
	if err != nil {
		t.Fatalf("PlayByPlay() error = %v", err)
	}

	// Verify URL path
	if capturedPath != "/api/v1/game/744834/playByPlay" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/game/744834/playByPlay")
	}
	if capturedQuery != "" {
		t.Errorf("query = %q, want empty", capturedQuery)
	}

	if pbp == nil {
		t.Fatal("PlayByPlay() returned nil")
	}

	// Verify top-level response
	if len(pbp.AllPlays) != 61 {
		t.Errorf("len(AllPlays) = %d, want 61", len(pbp.AllPlays))
	}
	if pbp.CurrentPlay == nil {
		t.Error("CurrentPlay is nil")
	}
	if len(pbp.ScoringPlays) != 1 || pbp.ScoringPlays[0] != 55 {
		t.Errorf("ScoringPlays = %v, want [55]", pbp.ScoringPlays)
	}
	if len(pbp.PlaysByInning) != 9 {
		t.Errorf("len(PlaysByInning) = %d, want 9", len(pbp.PlaysByInning))
	}

	// Verify HR play (atBatIndex 55)
	hr := pbp.AllPlays[55]
	if hr.Result.Event == nil || *hr.Result.Event != "Home Run" {
		t.Errorf("HR result.event = %v, want %q", hr.Result.Event, "Home Run")
	}
	if hr.Result.RBI == nil || *hr.Result.RBI != 1 {
		t.Errorf("HR result.rbi = %v, want 1", hr.Result.RBI)
	}
	if hr.Result.HomeScore == nil || *hr.Result.HomeScore != 1 {
		t.Errorf("HR result.homeScore = %v, want 1", hr.Result.HomeScore)
	}
	if hr.About.Inning != 8 {
		t.Errorf("HR about.inning = %d, want 8", hr.About.Inning)
	}
	if !hr.About.IsScoringPlay {
		t.Error("HR about.isScoringPlay = false, want true")
	}
	if hr.Matchup.Batter.ID != 608385 {
		t.Errorf("HR matchup.batter.id = %d, want 608385", hr.Matchup.Batter.ID)
	}
	if hr.Matchup.Pitcher.ID != 605288 {
		t.Errorf("HR matchup.pitcher.id = %d, want 605288", hr.Matchup.Pitcher.ID)
	}

	// Verify runner on HR
	if len(hr.Runners) != 1 {
		t.Fatalf("HR runners count = %d, want 1", len(hr.Runners))
	}
	runner := hr.Runners[0]
	if runner.Movement.End == nil || *runner.Movement.End != "score" {
		t.Errorf("HR runner.movement.end = %v, want %q", runner.Movement.End, "score")
	}
	if !runner.Details.Earned {
		t.Error("HR runner.details.earned = false, want true")
	}

	// Verify playsByInning[0]
	pbi := pbp.PlaysByInning[0]
	if pbi.StartIndex != 0 {
		t.Errorf("playsByInning[0].startIndex = %d, want 0", pbi.StartIndex)
	}
	if pbi.Hits == nil {
		t.Fatal("playsByInning[0].hits is nil")
	}
	if len(pbi.Hits.Away) == 0 {
		t.Error("playsByInning[0].hits.away is empty")
	}
}

func TestGameService_PlayByPlay_PitchData(t *testing.T) {
	fixture := loadFixture(t, "testdata/game/playbyplay.json")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	pbp, err := client.Game.PlayByPlay(context.Background(), 744834)
	if err != nil {
		t.Fatalf("PlayByPlay() error = %v", err)
	}

	// Play 0, event 8 is an in-play pitch with hitData
	play0 := pbp.AllPlays[0]
	if len(play0.PlayEvents) < 9 {
		t.Fatalf("play 0 has %d events, need at least 9", len(play0.PlayEvents))
	}
	pitch := play0.PlayEvents[8]
	if pitch.Type != "pitch" {
		t.Fatalf("play0.event[8].type = %q, want %q", pitch.Type, "pitch")
	}

	// Verify pitchData
	if pitch.PitchData == nil {
		t.Fatal("pitchData is nil")
	}
	if pitch.PitchData.StartSpeed == nil {
		t.Error("pitchData.startSpeed is nil")
	}
	if pitch.PitchData.Coordinates == nil {
		t.Error("pitchData.coordinates is nil")
	}
	if pitch.PitchData.Breaks == nil {
		t.Error("pitchData.breaks is nil")
	}
	if pitch.PitchData.Zone == nil {
		t.Error("pitchData.zone is nil")
	}
	// 2024 game should have typeConfidence
	if pitch.PitchData.TypeConfidence == nil {
		t.Error("pitchData.typeConfidence is nil (expected for 2024 game)")
	}

	// Verify hitData (in-play pitch)
	if pitch.HitData == nil {
		t.Fatal("hitData is nil for in-play pitch")
	}
	if pitch.HitData.Trajectory == nil || *pitch.HitData.Trajectory != "ground_ball" {
		t.Errorf("hitData.trajectory = %v, want %q", pitch.HitData.Trajectory, "ground_ball")
	}
	if pitch.HitData.LaunchSpeed == nil {
		t.Error("hitData.launchSpeed is nil")
	}
	if pitch.HitData.Coordinates == nil {
		t.Error("hitData.coordinates is nil")
	}
}

func TestGameService_PlayByPlay_ActionEvents(t *testing.T) {
	fixture := loadFixture(t, "testdata/game/playbyplay.json")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	pbp, err := client.Game.PlayByPlay(context.Background(), 744834)
	if err != nil {
		t.Fatalf("PlayByPlay() error = %v", err)
	}

	// Play 55, event 0 is an offensive substitution (Jesse Winker PH)
	sub := pbp.AllPlays[55].PlayEvents[0]
	if sub.Type != "action" {
		t.Fatalf("sub.type = %q, want %q", sub.Type, "action")
	}
	if sub.IsSubstitution == nil || !*sub.IsSubstitution {
		t.Error("sub.isSubstitution is nil or false")
	}
	if sub.Player == nil || sub.Player.ID != 608385 {
		t.Errorf("sub.player.id = %v, want 608385", sub.Player)
	}
	if sub.Position == nil || sub.Position.Abbreviation != "PH" {
		t.Errorf("sub.position.abbreviation = %v, want %q", sub.Position, "PH")
	}
	if sub.ReplacedPlayer == nil || sub.ReplacedPlayer.ID != 623912 {
		t.Errorf("sub.replacedPlayer.id = %v, want 623912", sub.ReplacedPlayer)
	}
	if sub.BattingOrder == nil || *sub.BattingOrder != "301" {
		t.Errorf("sub.battingOrder = %v, want %q", sub.BattingOrder, "301")
	}
}

func TestGameService_PlayByPlay_PickoffStepoff(t *testing.T) {
	fixture := loadFixture(t, "testdata/game/playbyplay.json")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	pbp, err := client.Game.PlayByPlay(context.Background(), 744834)
	if err != nil {
		t.Fatalf("PlayByPlay() error = %v", err)
	}

	// Find a pickoff event
	foundPickoff := false
	for _, p := range pbp.AllPlays {
		for _, pe := range p.PlayEvents {
			if pe.Type == "pickoff" {
				foundPickoff = true
				if pe.Details.Code == nil || *pe.Details.Code != "1" {
					t.Errorf("pickoff code = %v, want %q", pe.Details.Code, "1")
				}
				if pe.Details.DisengagementNum == nil || *pe.Details.DisengagementNum != 1 {
					t.Errorf("pickoff disengagementNum = %v, want 1", pe.Details.DisengagementNum)
				}
				break
			}
		}
		if foundPickoff {
			break
		}
	}
	if !foundPickoff {
		t.Fatal("no pickoff event found")
	}

	// Find a stepoff event
	foundStepoff := false
	for _, p := range pbp.AllPlays {
		for _, pe := range p.PlayEvents {
			if pe.Type == "stepoff" {
				foundStepoff = true
				if pe.Details.Code == nil || *pe.Details.Code != "PSO" {
					t.Errorf("stepoff code = %v, want %q", pe.Details.Code, "PSO")
				}
				break
			}
		}
		if foundStepoff {
			break
		}
	}
	if !foundStepoff {
		t.Fatal("no stepoff event found")
	}
}

func TestGameService_PlayByPlay_WithTimecode(t *testing.T) {
	fixture := loadFixture(t, "testdata/game/playbyplay.json")

	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Game.PlayByPlay(context.Background(), 744834, WithTimecode("20240704_160000"))
	if err != nil {
		t.Fatalf("PlayByPlay() error = %v", err)
	}

	if !strings.Contains(capturedQuery, "timecode=20240704_160000") {
		t.Errorf("query = %q, missing timecode", capturedQuery)
	}
}

func TestGameService_PlayByPlay_APIError(t *testing.T) {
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
	pbp, err := client.Game.PlayByPlay(context.Background(), 744834)

	if err == nil {
		t.Fatal("PlayByPlay() expected error for 500, got nil")
	}
	if pbp != nil {
		t.Errorf("PlayByPlay() expected nil result on error, got %+v", pbp)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("PlayByPlay() error type = %T, want *APIError", err)
	}
}

func TestGameService_DiffPatch_Empty(t *testing.T) {
	fixture := loadFixture(t, "testdata/game/diffpatch_empty.json")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	resp, err := client.Game.DiffPatch(context.Background(), 744834, WithStartTimecode("20240704_170411"))
	if err != nil {
		t.Fatalf("DiffPatch() error = %v", err)
	}

	if resp.Type != models.DiffPatchEmpty {
		t.Errorf("Type = %d, want DiffPatchEmpty (%d)", resp.Type, models.DiffPatchEmpty)
	}
	if resp.Patches != nil {
		t.Errorf("Patches = %v, want nil", resp.Patches)
	}
	if resp.Snapshot != nil {
		t.Errorf("Snapshot = %v, want nil", resp.Snapshot)
	}
}

func TestGameService_DiffPatch_Patches(t *testing.T) {
	fixture := loadFixture(t, "testdata/game/diffpatch_patches.json")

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
	resp, err := client.Game.DiffPatch(context.Background(), 744834,
		WithStartTimecode("20240704_152029"),
		WithEndTimecode("20240704_152044"),
	)
	if err != nil {
		t.Fatalf("DiffPatch() error = %v", err)
	}

	// Verify URL path uses v1.1
	if capturedPath != "/api/v1.1/game/744834/feed/live/diffPatch" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1.1/game/744834/feed/live/diffPatch")
	}

	// Verify query params
	if !strings.Contains(capturedQuery, "startTimecode=20240704_152029") {
		t.Errorf("query = %q, missing startTimecode", capturedQuery)
	}
	if !strings.Contains(capturedQuery, "endTimecode=20240704_152044") {
		t.Errorf("query = %q, missing endTimecode", capturedQuery)
	}

	// Verify response type
	if resp.Type != models.DiffPatchPatches {
		t.Fatalf("Type = %d, want DiffPatchPatches (%d)", resp.Type, models.DiffPatchPatches)
	}
	if resp.Snapshot != nil {
		t.Errorf("Snapshot should be nil for patches response")
	}

	// Verify patches
	if len(resp.Patches) == 0 {
		t.Fatal("Patches is empty")
	}
	if len(resp.Patches[0].Diff) == 0 {
		t.Fatal("Patches[0].Diff is empty")
	}

	// Verify patch ops have expected fields
	op := resp.Patches[0].Diff[0]
	if op.Op == "" {
		t.Error("first op.Op is empty")
	}
	if op.Path == "" {
		t.Error("first op.Path is empty")
	}
}

func TestGameService_DiffPatch_Snapshot(t *testing.T) {
	fixture := loadFixture(t, "testdata/game/diffpatch_snapshot.json")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	resp, err := client.Game.DiffPatch(context.Background(), 744834)
	if err != nil {
		t.Fatalf("DiffPatch() error = %v", err)
	}

	if resp.Type != models.DiffPatchSnapshot {
		t.Fatalf("Type = %d, want DiffPatchSnapshot (%d)", resp.Type, models.DiffPatchSnapshot)
	}
	if resp.Patches != nil {
		t.Errorf("Patches should be nil for snapshot response")
	}

	// Verify snapshot is a valid live feed
	if resp.Snapshot == nil {
		t.Fatal("Snapshot is nil")
	}
	if resp.Snapshot.GamePk != 744834 {
		t.Errorf("Snapshot.GamePk = %d, want 744834", resp.Snapshot.GamePk)
	}
	if resp.Snapshot.GameData.Status.AbstractGameState != "Final" {
		t.Errorf("Snapshot status = %q, want %q", resp.Snapshot.GameData.Status.AbstractGameState, "Final")
	}
}

func TestGameService_DiffPatch_APIError(t *testing.T) {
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
	resp, err := client.Game.DiffPatch(context.Background(), 744834)

	if err == nil {
		t.Fatal("DiffPatch() expected error for 400, got nil")
	}
	if resp != nil {
		t.Errorf("DiffPatch() expected nil result on error, got non-nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("DiffPatch() error type = %T, want *APIError", err)
	}
}
