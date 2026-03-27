package mlb

import (
	"log/slog"
	"net/http"
	"testing"
	"time"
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
	cfg := newRequestConfig(WithGameType("R"))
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
