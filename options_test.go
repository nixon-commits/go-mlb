package mlb

import (
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/pmurley/go-mlb/models"
)

func TestRequestOption_WithSeason(t *testing.T) {
	cfg := newRequestConfig(WithSeason(2024))
	if got := cfg.queryParams["season"]; got != "2024" {
		t.Errorf("season = %q, want %q", got, "2024")
	}
}

func TestRequestOption_WithSportID(t *testing.T) {
	cfg := newRequestConfig(WithSportID(1))
	if got := cfg.queryParams["sportId"]; got != "1" {
		t.Errorf("sportId = %q, want %q", got, "1")
	}
}

func TestRequestOption_WithLeagueID_Single(t *testing.T) {
	cfg := newRequestConfig(WithLeagueID(103))
	if got := cfg.queryParams["leagueId"]; got != "103" {
		t.Errorf("leagueId = %q, want %q", got, "103")
	}
}

func TestRequestOption_WithLeagueID_Multiple(t *testing.T) {
	cfg := newRequestConfig(WithLeagueID(103, 104))
	if got := cfg.queryParams["leagueId"]; got != "103,104" {
		t.Errorf("leagueId = %q, want %q", got, "103,104")
	}
}

func TestRequestOption_WithTeamID_Multiple(t *testing.T) {
	cfg := newRequestConfig(WithTeamID(147, 111))
	if got := cfg.queryParams["teamId"]; got != "147,111" {
		t.Errorf("teamId = %q, want %q", got, "147,111")
	}
}

func TestRequestOption_WithHydrate(t *testing.T) {
	cfg := newRequestConfig(WithHydrate("team", "person"))
	if got := cfg.queryParams["hydrate"]; got != "team,person" {
		t.Errorf("hydrate = %q, want %q", got, "team,person")
	}
}

func TestRequestOption_WithFields(t *testing.T) {
	cfg := newRequestConfig(WithFields("teams", "id", "name"))
	if got := cfg.queryParams["fields"]; got != "teams,id,name" {
		t.Errorf("fields = %q, want %q", got, "teams,id,name")
	}
}

func TestRequestOption_WithGameType(t *testing.T) {
	cfg := newRequestConfig(WithGameType(models.GameTypeRegularSeason))
	if got := cfg.queryParams["gameType"]; got != "R" {
		t.Errorf("gameType = %q, want %q", got, "R")
	}
}

func TestRequestOption_WithDateRange(t *testing.T) {
	cfg := newRequestConfig(WithStartDate("2024-07-01"), WithEndDate("2024-07-31"))
	if got := cfg.queryParams["startDate"]; got != "2024-07-01" {
		t.Errorf("startDate = %q, want %q", got, "2024-07-01")
	}
	if got := cfg.queryParams["endDate"]; got != "2024-07-31" {
		t.Errorf("endDate = %q, want %q", got, "2024-07-31")
	}
}

func TestRequestOption_WithLimitOffset(t *testing.T) {
	cfg := newRequestConfig(WithLimit(25), WithOffset(50))
	if got := cfg.queryParams["limit"]; got != "25" {
		t.Errorf("limit = %q, want %q", got, "25")
	}
	if got := cfg.queryParams["offset"]; got != "50" {
		t.Errorf("offset = %q, want %q", got, "50")
	}
}

func TestRequestOption_WithQueryParam(t *testing.T) {
	cfg := newRequestConfig(WithQueryParam("customKey", "customVal"))
	if got := cfg.queryParams["customKey"]; got != "customVal" {
		t.Errorf("customKey = %q, want %q", got, "customVal")
	}
}

func TestRequestOption_LastWriteWins(t *testing.T) {
	cfg := newRequestConfig(WithSeason(2023), WithSeason(2024))
	if got := cfg.queryParams["season"]; got != "2024" {
		t.Errorf("season = %q, want %q (last write wins)", got, "2024")
	}
}

func TestRequestOption_NoCache(t *testing.T) {
	cfg := newRequestConfig(WithNoCache())
	if !cfg.noCache {
		t.Error("expected noCache to be true")
	}
}

func TestRequestOption_CacheTTL(t *testing.T) {
	cfg := newRequestConfig(WithCacheTTL(10 * time.Minute))
	if cfg.cacheTTL != 10*time.Minute {
		t.Errorf("cacheTTL = %v, want %v", cfg.cacheTTL, 10*time.Minute)
	}
}

func TestClientOption_WithHTTPClient(t *testing.T) {
	custom := &http.Client{Timeout: 99 * time.Second}
	cfg := newClientConfig(WithHTTPClient(custom))
	if cfg.httpClient != custom {
		t.Error("expected custom HTTP client")
	}
}

func TestClientOption_WithBaseURL(t *testing.T) {
	cfg := newClientConfig(WithBaseURL("http://localhost:8080"))
	if cfg.baseURL != "http://localhost:8080" {
		t.Errorf("baseURL = %q, want %q", cfg.baseURL, "http://localhost:8080")
	}
}

func TestClientOption_WithBaseURL_TrailingSlash(t *testing.T) {
	cfg := newClientConfig(WithBaseURL("http://localhost:8080/"))
	if cfg.baseURL != "http://localhost:8080" {
		t.Errorf("baseURL = %q, want trailing slash trimmed", cfg.baseURL)
	}
}

func TestClientOption_WithRateLimit(t *testing.T) {
	cfg := newClientConfig(WithRateLimit(5))
	if cfg.rateLimit != 5 {
		t.Errorf("rateLimit = %d, want 5", cfg.rateLimit)
	}
}

func TestClientOption_WithRateLimitZero(t *testing.T) {
	cfg := newClientConfig(WithRateLimit(0))
	if cfg.rateLimit != 0 {
		t.Errorf("rateLimit = %d, want 0 (disabled)", cfg.rateLimit)
	}
}

func TestClientOption_WithLogger(t *testing.T) {
	logger := slog.Default()
	cfg := newClientConfig(WithLogger(logger))
	if cfg.logger != logger {
		t.Error("expected logger to be set")
	}
}

func TestClientOption_WithMaxRetries(t *testing.T) {
	cfg := newClientConfig(WithMaxRetries(5))
	if cfg.maxRetries != 5 {
		t.Errorf("maxRetries = %d, want 5", cfg.maxRetries)
	}
}

func TestClientOption_WithUserAgent(t *testing.T) {
	cfg := newClientConfig(WithUserAgent("my-app/1.0"))
	if cfg.userAgent != "my-app/1.0" {
		t.Errorf("userAgent = %q, want %q", cfg.userAgent, "my-app/1.0")
	}
}

func TestRequestOption_WithRosterType(t *testing.T) {
	cfg := newRequestConfig(WithRosterType(models.RosterTypeActive))
	if got := cfg.queryParams["rosterType"]; got != "active" {
		t.Errorf("rosterType = %q, want %q", got, "active")
	}
}

func TestRequestOption_WithStatType(t *testing.T) {
	cfg := newRequestConfig(WithStatType(models.StatTypeSeason))
	if got := cfg.queryParams["stats"]; got != "season" {
		t.Errorf("stats = %q, want %q", got, "season")
	}
}

func TestRequestOption_WithStatGroup(t *testing.T) {
	cfg := newRequestConfig(WithStatGroup(models.StatGroupHitting, models.StatGroupPitching))
	if got := cfg.queryParams["group"]; got != "hitting,pitching" {
		t.Errorf("group = %q, want %q", got, "hitting,pitching")
	}
}

func TestRequestOption_WithLeaderCategories(t *testing.T) {
	cfg := newRequestConfig(WithLeaderCategories("homeRuns", "battingAverage"))
	if got := cfg.queryParams["leaderCategories"]; got != "homeRuns,battingAverage" {
		t.Errorf("leaderCategories = %q, want %q", got, "homeRuns,battingAverage")
	}
}

func TestRequestOption_WithSortStat(t *testing.T) {
	cfg := newRequestConfig(WithSortStat("homeRuns"))
	if got := cfg.queryParams["sortStat"]; got != "homeRuns" {
		t.Errorf("sortStat = %q, want %q", got, "homeRuns")
	}
}

func TestRequestOption_WithOrder(t *testing.T) {
	cfg := newRequestConfig(WithOrder("desc"))
	if got := cfg.queryParams["order"]; got != "desc" {
		t.Errorf("order = %q, want %q", got, "desc")
	}
}

func TestRequestOption_WithActiveStatus(t *testing.T) {
	cfg := newRequestConfig(WithActiveStatus("Y"))
	if got := cfg.queryParams["activeStatus"]; got != "Y" {
		t.Errorf("activeStatus = %q, want %q", got, "Y")
	}
}

func TestRequestOption_WithOpposingTeamID(t *testing.T) {
	cfg := newRequestConfig(WithOpposingTeamID(111))
	if got := cfg.queryParams["opposingTeamId"]; got != "111" {
		t.Errorf("opposingTeamId = %q, want %q", got, "111")
	}
}

func TestRequestOption_WithSitCodes(t *testing.T) {
	cfg := newRequestConfig(WithSitCodes("h", "d"))
	if got := cfg.queryParams["sitCodes"]; got != "h,d" {
		t.Errorf("sitCodes = %q, want %q", got, "h,d")
	}
}

func TestRequestOption_WithPlayerPool(t *testing.T) {
	cfg := newRequestConfig(WithPlayerPool("ALL"))
	if got := cfg.queryParams["playerPool"]; got != "ALL" {
		t.Errorf("playerPool = %q, want %q", got, "ALL")
	}
}

func TestRequestOption_WithPersonIDs(t *testing.T) {
	cfg := newRequestConfig(WithPersonIDs(592450, 660271, 545361))
	got := cfg.queryParams["personIds"]
	want := "592450,660271,545361"
	if got != want {
		t.Errorf("personIds = %q, want %q", got, want)
	}
}

func TestRequestOption_WithNames(t *testing.T) {
	cfg := newRequestConfig(WithNames("judge", "ohtani"))
	got := cfg.queryParams["names"]
	want := "judge,ohtani"
	if got != want {
		t.Errorf("names = %q, want %q", got, want)
	}
}

func TestRequestOption_WithAccent(t *testing.T) {
	cfg := newRequestConfig(WithAccent(true))
	got := cfg.queryParams["accent"]
	if got != "true" {
		t.Errorf("accent = %q, want %q", got, "true")
	}

	cfg = newRequestConfig(WithAccent(false))
	got = cfg.queryParams["accent"]
	if got != "false" {
		t.Errorf("accent = %q, want %q", got, "false")
	}
}

func TestRequestOption_WithSeasons(t *testing.T) {
	cfg := newRequestConfig(WithSeasons(2022, 2023, 2024))
	got := cfg.queryParams["seasons"]
	want := "2022,2023,2024"
	if got != want {
		t.Errorf("seasons = %q, want %q", got, want)
	}
}

func TestRequestOption_WithOpposingPlayerID(t *testing.T) {
	cfg := newRequestConfig(WithOpposingPlayerID(660271))
	got := cfg.queryParams["opposingPlayerId"]
	want := "660271"
	if got != want {
		t.Errorf("opposingPlayerId = %q, want %q", got, want)
	}
}

func TestRequestOption_WithDaysBack(t *testing.T) {
	cfg := newRequestConfig(WithDaysBack(7))
	got := cfg.queryParams["daysBack"]
	if got != "7" {
		t.Errorf("daysBack = %q, want %q", got, "7")
	}
}

func TestRequestOption_WithGamesBack(t *testing.T) {
	cfg := newRequestConfig(WithGamesBack(10))
	got := cfg.queryParams["gamesBack"]
	if got != "10" {
		t.Errorf("gamesBack = %q, want %q", got, "10")
	}
}

func TestRequestOption_WithGroupBy(t *testing.T) {
	cfg := newRequestConfig(WithGroupBy("SEASON"))
	got := cfg.queryParams["groupBy"]
	if got != "SEASON" {
		t.Errorf("groupBy = %q, want %q", got, "SEASON")
	}
}

func TestRequestOption_WithDate(t *testing.T) {
	cfg := newRequestConfig(WithDate("2024-07-04"))
	got := cfg.queryParams["date"]
	if got != "2024-07-04" {
		t.Errorf("date = %q, want %q", got, "2024-07-04")
	}
}

func TestRequestOption_WithGameTypes(t *testing.T) {
	cfg := newRequestConfig(WithGameTypes(models.GameTypeWorldSeries, models.GameTypeDivisionSeries))
	got := cfg.queryParams["gameTypes"]
	want := "W,D"
	if got != want {
		t.Errorf("gameTypes = %q, want %q", got, want)
	}
}

func TestRequestOption_WithGamePk(t *testing.T) {
	cfg := newRequestConfig(WithGamePk(746418))
	got := cfg.queryParams["gamePk"]
	if got != "746418" {
		t.Errorf("gamePk = %q, want %q", got, "746418")
	}
}

func TestRequestOption_WithGamePks(t *testing.T) {
	cfg := newRequestConfig(WithGamePks(746418, 746419))
	got := cfg.queryParams["gamePks"]
	want := "746418,746419"
	if got != want {
		t.Errorf("gamePks = %q, want %q", got, want)
	}
}

func TestRequestOption_WithVenueIDs(t *testing.T) {
	cfg := newRequestConfig(WithVenueIDs(3313, 15))
	got := cfg.queryParams["venueIds"]
	want := "3313,15"
	if got != want {
		t.Errorf("venueIds = %q, want %q", got, want)
	}
}

func TestRequestOption_WithSeriesNumber(t *testing.T) {
	cfg := newRequestConfig(WithSeriesNumber(1))
	got := cfg.queryParams["seriesNumber"]
	if got != "1" {
		t.Errorf("seriesNumber = %q, want %q", got, "1")
	}
}

func TestRequestOption_WithOpponentID(t *testing.T) {
	cfg := newRequestConfig(WithOpponentID(121))
	got := cfg.queryParams["opponentId"]
	if got != "121" {
		t.Errorf("opponentId = %q, want %q", got, "121")
	}
}

func TestWithStandingsTypes(t *testing.T) {
	cfg := newRequestConfig(WithStandingsTypes(
		models.StandingsTypeRegularSeason,
		models.StandingsTypeWildCard,
	))
	got := cfg.queryParams["standingsTypes"]
	want := "regularSeason,wildCard"
	if got != want {
		t.Errorf("standingsTypes = %q, want %q", got, want)
	}
}

func TestWithTimecode(t *testing.T) {
	cfg := newRequestConfig(WithTimecode("20240704_150500"))
	if got := cfg.queryParams["timecode"]; got != "20240704_150500" {
		t.Errorf("WithTimecode() timecode = %q, want %q", got, "20240704_150500")
	}
}
