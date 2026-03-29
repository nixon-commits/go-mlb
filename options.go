package mlb

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/pmurley/go-mlb/models"
)

// ClientOption is a functional option for configuring a Client at construction time.
type ClientOption func(*clientConfig)

// clientConfig holds all configuration for a Client.
type clientConfig struct {
	httpClient      *http.Client
	baseURL         string
	userAgent       string
	rateLimit       int // requests per second; 0 disables rate limiting
	cache           Cache
	maxCacheEntries int
	defaultCacheTTL time.Duration
	maxRetries      int
	logger          *slog.Logger
}

// defaultClientConfig returns a clientConfig populated with sensible defaults.
func defaultClientConfig() clientConfig {
	return clientConfig{
		httpClient:      &http.Client{Timeout: 30 * time.Second},
		baseURL:         "https://statsapi.mlb.com",
		userAgent:       "go-mlb/0.1.0",
		rateLimit:       10,
		maxCacheEntries: 1000,
		defaultCacheTTL: 5 * time.Minute,
		maxRetries:      3,
	}
}

// newClientConfig applies options to the default config. Used by tests and NewClient.
func newClientConfig(opts ...ClientOption) clientConfig {
	cfg := defaultClientConfig()
	for _, opt := range opts {
		opt(&cfg)
	}
	return cfg
}

// WithHTTPClient sets a custom *http.Client for the SDK to use. This allows
// callers to configure transport-level settings such as TLS, proxies, or
// custom timeouts.
func WithHTTPClient(c *http.Client) ClientOption {
	return func(cfg *clientConfig) {
		cfg.httpClient = c
	}
}

// WithBaseURL overrides the default MLB Stats API base URL. Any trailing slash
// is trimmed. Useful for testing against a local stub server.
func WithBaseURL(u string) ClientOption {
	return func(cfg *clientConfig) {
		cfg.baseURL = strings.TrimRight(u, "/")
	}
}

// WithUserAgent sets the User-Agent header sent with every request.
func WithUserAgent(ua string) ClientOption {
	return func(cfg *clientConfig) {
		cfg.userAgent = ua
	}
}

// WithRateLimit sets the maximum number of requests per second the client will
// issue. A value of 0 disables rate limiting entirely.
func WithRateLimit(rps int) ClientOption {
	return func(cfg *clientConfig) {
		cfg.rateLimit = rps
	}
}

// WithCache sets the Cache implementation used for response caching. Passing
// nil disables caching. The SDK provides InMemoryCache as a default
// implementation; callers may supply any Cache-compatible implementation.
func WithCache(c Cache) ClientOption {
	return func(cfg *clientConfig) {
		cfg.cache = c
	}
}

// WithMaxRetries sets the maximum number of retry attempts for transient
// failures (e.g. 429 Too Many Requests, 503 Service Unavailable). Setting this
// to 0 disables retries.
func WithMaxRetries(n int) ClientOption {
	return func(cfg *clientConfig) {
		cfg.maxRetries = n
	}
}

// WithLogger attaches a *slog.Logger for debug-level visibility into request
// lifecycle events. Each request is tagged with a correlation ID. Passing nil
// disables logging.
func WithLogger(l *slog.Logger) ClientOption {
	return func(cfg *clientConfig) {
		cfg.logger = l
	}
}

// RequestOption is a functional option for configuring a single API request.
type RequestOption func(*requestConfig)

// requestConfig holds per-request parameters that are applied on top of client
// defaults.
type requestConfig struct {
	queryParams map[string]string
	noCache     bool
	cacheTTL    time.Duration
}

// newRequestConfig applies options to a zero-value requestConfig. Used by
// individual API methods to build query parameters.
func newRequestConfig(opts ...RequestOption) requestConfig {
	cfg := requestConfig{queryParams: make(map[string]string)}
	for _, opt := range opts {
		opt(&cfg)
	}
	return cfg
}

// setQueryParam returns a RequestOption that sets the named query parameter to
// the given value, overwriting any previously set value for the same key.
func setQueryParam(key, value string) RequestOption {
	return func(cfg *requestConfig) {
		if cfg.queryParams == nil {
			cfg.queryParams = make(map[string]string)
		}
		cfg.queryParams[key] = value
	}
}

// joinInts converts a slice of ints to a comma-separated string, suitable for
// MLB API parameters that accept multiple IDs.
func joinInts(ids []int) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = fmt.Sprintf("%d", id)
	}
	return strings.Join(parts, ",")
}

// WithSeason filters results to the given season year (e.g. 2024). Maps to the
// "season" query parameter.
func WithSeason(year int) RequestOption {
	return setQueryParam("season", fmt.Sprintf("%d", year))
}

// WithSportID filters results to the given sport ID. Maps to the "sportId"
// query parameter. The primary MLB sport ID is 1.
func WithSportID(id int) RequestOption {
	return setQueryParam("sportId", fmt.Sprintf("%d", id))
}

// WithLeagueID filters results to one or more league IDs. Multiple IDs are
// joined as a comma-separated string in the "leagueId" query parameter.
func WithLeagueID(ids ...int) RequestOption {
	return setQueryParam("leagueId", joinInts(ids))
}

// WithTeamID filters results to one or more team IDs. Multiple IDs are joined
// as a comma-separated string in the "teamId" query parameter.
func WithTeamID(ids ...int) RequestOption {
	return setQueryParam("teamId", joinInts(ids))
}

// WithHydrate requests additional data to be embedded in the response via the
// MLB API's hydration system. Multiple values are joined with commas. Example:
// WithHydrate("team", "person") produces hydrate=team,person.
func WithHydrate(values ...string) RequestOption {
	return setQueryParam("hydrate", strings.Join(values, ","))
}

// WithFields limits the response to specific fields, reducing payload size.
// Multiple field names are joined with commas. Maps to the "fields" query
// parameter.
func WithFields(fields ...string) RequestOption {
	return setQueryParam("fields", strings.Join(fields, ","))
}

// WithGameType filters results to the given game type. Use the models.GameType
// constants (e.g. models.GameTypeRegularSeason, models.GameTypePostseason).
// Maps to the "gameType" query parameter.
func WithGameType(gt models.GameType) RequestOption {
	return setQueryParam("gameType", string(gt))
}

// WithStartDate sets the inclusive start date for date-ranged queries. The
// expected format is "YYYY-MM-DD". Maps to the "startDate" query parameter.
func WithStartDate(date string) RequestOption {
	return setQueryParam("startDate", date)
}

// WithEndDate sets the inclusive end date for date-ranged queries. The
// expected format is "YYYY-MM-DD". Maps to the "endDate" query parameter.
func WithEndDate(date string) RequestOption {
	return setQueryParam("endDate", date)
}

// WithLimit sets the maximum number of results to return per page. Maps to the
// "limit" query parameter.
func WithLimit(n int) RequestOption {
	return setQueryParam("limit", fmt.Sprintf("%d", n))
}

// WithOffset sets the zero-based starting index for paginated results. Maps to
// the "offset" query parameter.
func WithOffset(n int) RequestOption {
	return setQueryParam("offset", fmt.Sprintf("%d", n))
}

// WithQueryParam is an escape hatch that sets an arbitrary query parameter by
// key and value. Use this for parameters the SDK does not yet have a typed
// option for, or when you need to pass raw API syntax directly.
func WithQueryParam(key, value string) RequestOption {
	return setQueryParam(key, value)
}

// WithNoCache bypasses the cache for this request, always fetching a fresh
// response from the API regardless of any cached value.
func WithNoCache() RequestOption {
	return func(cfg *requestConfig) {
		cfg.noCache = true
	}
}

// WithCacheTTL sets a per-request cache TTL, overriding the client's default
// cache TTL for this response only. A duration of zero means the entry never
// expires.
func WithCacheTTL(d time.Duration) RequestOption {
	return func(cfg *requestConfig) {
		cfg.cacheTTL = d
	}
}

// WithRosterType filters results to the given roster type. Use the
// models.RosterType constants (e.g. models.RosterTypeActive, models.RosterType40Man).
// Maps to the "rosterType" query parameter.
func WithRosterType(rt models.RosterType) RequestOption {
	return setQueryParam("rosterType", string(rt))
}

// WithStatType sets the type of statistical query to perform. Use the
// models.StatType constants (e.g. models.StatTypeSeason, models.StatTypeCareer).
// Maps to the "stats" query parameter.
func WithStatType(st models.StatType) RequestOption {
	return setQueryParam("stats", string(st))
}

// WithStatGroup filters statistics to one or more stat groups. Use the
// models.StatGroup constants (e.g. models.StatGroupHitting, models.StatGroupPitching).
// Multiple groups are joined with commas in the "group" query parameter.
func WithStatGroup(groups ...models.StatGroup) RequestOption {
	parts := make([]string, len(groups))
	for i, g := range groups {
		parts[i] = string(g)
	}
	return setQueryParam("group", strings.Join(parts, ","))
}

// WithLeaderCategories sets the statistical categories for leaderboard queries.
// Multiple categories are joined with commas in the "leaderCategories" query parameter.
func WithLeaderCategories(cats ...string) RequestOption {
	return setQueryParam("leaderCategories", strings.Join(cats, ","))
}

// WithSortStat sets the statistical category to sort results by. Maps to the
// "sortStat" query parameter.
func WithSortStat(stat string) RequestOption {
	return setQueryParam("sortStat", stat)
}

// WithOrder sets the sort order for results, typically "asc" or "desc". Maps
// to the "order" query parameter.
func WithOrder(order string) RequestOption {
	return setQueryParam("order", order)
}

// WithActiveStatus filters players by their active status. Common values
// include "Y" (active), "N" (inactive), and "B" (both). Maps to the
// "activeStatus" query parameter.
func WithActiveStatus(status string) RequestOption {
	return setQueryParam("activeStatus", status)
}

// WithOpposingTeamID filters results to games or stats against the given
// opposing team ID. Maps to the "opposingTeamId" query parameter.
func WithOpposingTeamID(id int) RequestOption {
	return setQueryParam("opposingTeamId", fmt.Sprintf("%d", id))
}

// WithSitCodes filters pitching or batting stats by situation codes. Multiple
// codes are joined with commas in the "sitCodes" query parameter.
func WithSitCodes(codes ...string) RequestOption {
	return setQueryParam("sitCodes", strings.Join(codes, ","))
}

// WithPlayerPool filters player leaderboard results by pool. Common values
// include "ALL", "qualified", and "rookies". Maps to the "playerPool" query
// parameter.
func WithPlayerPool(pool string) RequestOption {
	return setQueryParam("playerPool", pool)
}

// WithPersonIDs filters results to the given person IDs. Multiple IDs are
// joined as a comma-separated string in the "personIds" query parameter.
func WithPersonIDs(ids ...int) RequestOption {
	return setQueryParam("personIds", joinInts(ids))
}

// WithNames sets the search names for people search queries. Multiple names
// are joined with commas in the "names" query parameter.
func WithNames(names ...string) RequestOption {
	return setQueryParam("names", strings.Join(names, ","))
}

// WithAccent controls whether names include diacritical marks (e.g., "Acuña"
// vs "Acuna"). Maps to the "accent" query parameter.
func WithAccent(enabled bool) RequestOption {
	return setQueryParam("accent", fmt.Sprintf("%t", enabled))
}

// WithSeasons filters results to multiple season years. Multiple years are
// joined as a comma-separated string in the "seasons" query parameter. This is
// distinct from WithSeason which sets a single "season" parameter.
func WithSeasons(years ...int) RequestOption {
	return setQueryParam("seasons", joinInts(years))
}

// WithOpposingPlayerID filters stats to matchups against the given player.
// Maps to the "opposingPlayerId" query parameter.
func WithOpposingPlayerID(id int) RequestOption {
	return setQueryParam("opposingPlayerId", fmt.Sprintf("%d", id))
}

// WithDaysBack filters stats to the last N days from yesterday. Maps to the
// "daysBack" query parameter.
func WithDaysBack(n int) RequestOption {
	return setQueryParam("daysBack", fmt.Sprintf("%d", n))
}

// WithGamesBack filters stats to the last N games. Maps to the "gamesBack"
// query parameter.
func WithGamesBack(n int) RequestOption {
	return setQueryParam("gamesBack", fmt.Sprintf("%d", n))
}

// WithGroupBy sets how stat results are grouped. Common values: "PLAYER",
// "TEAM", "SEASON", "VENUE", "SPORT", "STAT_GROUP". Maps to the "groupBy"
// query parameter.
func WithGroupBy(group string) RequestOption {
	return setQueryParam("groupBy", group)
}

// WithDate sets the date for schedule queries. Accepts "YYYY-MM-DD" or
// "MM/DD/YYYY" format. Maps to the "date" query parameter.
func WithDate(date string) RequestOption {
	return setQueryParam("date", date)
}

// WithGameTypes filters results to one or more game types. Multiple types are
// joined with commas in the "gameTypes" query parameter. This is distinct from
// WithGameType which sets a single "gameType" parameter.
func WithGameTypes(types ...models.GameType) RequestOption {
	parts := make([]string, len(types))
	for i, gt := range types {
		parts[i] = string(gt)
	}
	return setQueryParam("gameTypes", strings.Join(parts, ","))
}

// WithGamePk filters results to a single game by its primary key. Maps to the
// "gamePk" query parameter.
func WithGamePk(pk int) RequestOption {
	return setQueryParam("gamePk", fmt.Sprintf("%d", pk))
}

// WithGamePks filters results to multiple games by their primary keys. Maps to
// the "gamePks" query parameter.
func WithGamePks(pks ...int) RequestOption {
	return setQueryParam("gamePks", joinInts(pks))
}

// WithVenueIDs filters results to one or more venues. Multiple IDs are joined
// with commas in the "venueIds" query parameter.
func WithVenueIDs(ids ...int) RequestOption {
	return setQueryParam("venueIds", joinInts(ids))
}

// WithSeriesNumber filters postseason results to the given series number.
// Maps to the "seriesNumber" query parameter.
func WithSeriesNumber(n int) RequestOption {
	return setQueryParam("seriesNumber", fmt.Sprintf("%d", n))
}

// WithOpponentID filters schedule results to games against the given opponent.
// Must be used with WithTeamID. Maps to the "opponentId" query parameter.
func WithOpponentID(id int) RequestOption {
	return setQueryParam("opponentId", fmt.Sprintf("%d", id))
}

// WithTimecode sets a historical timestamp to retrieve game state at that
// point in time. Format: "YYYYMMDD_HHMMSS". Maps to the "timecode" query
// parameter. Used by game endpoints (linescore, boxscore, playByPlay, etc.).
func WithTimecode(tc string) RequestOption {
	return setQueryParam("timecode", tc)
}

// WithLeagueListID sets the league list shorthand for queries that accept it.
// Known values include "mlb" (30 MLB teams), "mlb_hist", and "milb_full"
// (minor league teams). Maps to the "leagueListId" query parameter.
func WithLeagueListID(id string) RequestOption {
	return setQueryParam("leagueListId", id)
}

// WithOrgID filters results to a specific organization ID. For awards, known
// values include 1 (MLB), 11 (Minor leagues), 103 (AL), 104 (NL). Maps to the
// "orgId" query parameter.
func WithOrgID(id int) RequestOption {
	return setQueryParam("orgId", fmt.Sprintf("%d", id))
}

// WithStandingsTypes sets the standings view types to return. Multiple types
// can be combined. Use the models.StandingsType constants
// (e.g. models.StandingsTypeRegularSeason, models.StandingsTypeWildCard).
// Maps to the "standingsTypes" query parameter.
func WithStandingsTypes(types ...models.StandingsType) RequestOption {
	parts := make([]string, len(types))
	for i, st := range types {
		parts[i] = string(st)
	}
	return setQueryParam("standingsTypes", strings.Join(parts, ","))
}
