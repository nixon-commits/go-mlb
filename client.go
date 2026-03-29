package mlb

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/time/rate"
)

// Client provides access to the MLB Stats API.
// It is safe for concurrent use from multiple goroutines.
type Client struct {
	// Teams provides access to the Teams endpoints of the MLB Stats API.
	Teams *TeamsService
	// People provides access to the People endpoints of the MLB Stats API.
	People *PeopleService
	// Schedule provides access to the Schedule endpoints of the MLB Stats API.
	Schedule *ScheduleService
	// Sports provides access to the Sports endpoints of the MLB Stats API.
	Sports *SportsService
	// Standings provides access to the Standings endpoints of the MLB Stats API.
	Standings *StandingsService
	// Game provides access to the Game endpoints of the MLB Stats API.
	Game *GameService
	// Attendance provides access to the Attendance endpoint of the MLB Stats API.
	Attendance *AttendanceService
	// Awards provides access to the Awards endpoints of the MLB Stats API.
	Awards *AwardsService
	// Broadcast provides access to the Broadcast endpoints of the MLB Stats API.
	Broadcast *BroadcastService
	// Conferences provides access to the Conference endpoints of the MLB Stats API.
	Conferences *ConferenceService
	// Divisions provides access to the Divisions endpoints of the MLB Stats API.
	Divisions *DivisionsService
	// Draft provides access to the Draft endpoints of the MLB Stats API.
	Draft *DraftService
	// HomeRunDerby provides access to the Home Run Derby endpoints of the MLB Stats API.
	HomeRunDerby *HomeRunDerbyService
	// HighLow provides access to the High/Low statistical records endpoints of the MLB Stats API.
	HighLow *HighLowService
	// Jobs provides access to the Jobs endpoints of the MLB Stats API.
	Jobs *JobsService
	// League provides access to the League endpoints of the MLB Stats API.
	League *LeagueService
	// Meta provides access to the meta/lookup endpoints of the MLB Stats API.
	Meta *MetaService
	// Milestones provides access to the Milestones endpoints of the MLB Stats API.
	Milestones *MilestonesService
	// Misc provides access to additional lookup/config endpoints of the MLB Stats API.
	Misc *MiscService
	// Reviews provides access to the replay review endpoint of the MLB Stats API.
	Reviews *ReviewService
	// Seasons provides access to the Seasons endpoints of the MLB Stats API.
	Seasons *SeasonsService
	// Stats provides access to the league-wide stats and leaderboard endpoints of the MLB Stats API.
	Stats *StatsService
	// Transactions provides access to the Transactions endpoints of the MLB Stats API.
	Transactions *TransactionsService
	// Uniforms provides access to the Uniforms endpoints of the MLB Stats API.
	Uniforms *UniformsService
	// Venues provides access to the Venues endpoints of the MLB Stats API.
	Venues *VenuesService
	internal *internalClient
}

// internalClient holds the state and configuration for making API requests.
type internalClient struct {
	httpClient      *http.Client
	baseURL         string
	userAgent       string
	rateLimiter     *rate.Limiter // nil if disabled
	cache           Cache         // nil if no cache
	defaultCacheTTL time.Duration
	maxRetries      int
	logger          *slog.Logger // nil if no logging
	requestCounter  atomic.Int64
}

// NewClient creates a new MLB Stats API client with the given options.
// If no options are provided, sensible defaults are used: 10 req/s rate limit,
// 3 retries, and an in-memory LRU cache with 1000 entries and 5-minute TTL.
func NewClient(opts ...ClientOption) *Client {
	cfg := newClientConfig(opts...)

	ic := &internalClient{
		httpClient:      cfg.httpClient,
		baseURL:         cfg.baseURL,
		userAgent:       cfg.userAgent,
		defaultCacheTTL: cfg.defaultCacheTTL,
		maxRetries:      cfg.maxRetries,
		logger:          cfg.logger,
	}

	// Set up rate limiter if rate limit is positive.
	if cfg.rateLimit > 0 {
		ic.rateLimiter = rate.NewLimiter(rate.Limit(cfg.rateLimit), cfg.rateLimit)
	}

	// Use provided cache or create default in-memory cache.
	if cfg.cache != nil {
		ic.cache = cfg.cache
	} else if cfg.maxCacheEntries > 0 {
		ic.cache = NewInMemoryCache(cfg.maxCacheEntries)
	}

	c := &Client{internal: ic}
	c.Teams = &TeamsService{client: ic}
	c.People = &PeopleService{client: ic}
	c.Schedule = &ScheduleService{client: ic}
	c.Sports = &SportsService{client: ic}
	c.Standings = &StandingsService{client: ic}
	c.Game = &GameService{client: ic}
	c.Attendance = &AttendanceService{client: ic}
	c.Awards = &AwardsService{client: ic}
	c.Broadcast = &BroadcastService{client: ic}
	c.Conferences = &ConferenceService{client: ic}
	c.Divisions = &DivisionsService{client: ic}
	c.Draft = &DraftService{client: ic}
	c.HomeRunDerby = &HomeRunDerbyService{client: ic}
	c.HighLow = &HighLowService{client: ic}
	c.Jobs = &JobsService{client: ic}
	c.League = &LeagueService{client: ic}
	c.Meta = &MetaService{client: ic}
	c.Milestones = &MilestonesService{client: ic}
	c.Misc = &MiscService{client: ic}
	c.Reviews = &ReviewService{client: ic}
	c.Seasons = &SeasonsService{client: ic}
	c.Stats = &StatsService{client: ic}
	c.Transactions = &TransactionsService{client: ic}
	c.Uniforms = &UniformsService{client: ic}
	c.Venues = &VenuesService{client: ic}
	return c
}

// do executes a full API request lifecycle: cache check, retry loop with
// exponential backoff, and cache storage on success.
func (c *internalClient) do(ctx context.Context, method, path string, opts ...RequestOption) ([]byte, error) {
	reqCfg := newRequestConfig(opts...)
	reqURL := c.buildURL(path, reqCfg.queryParams, reqCfg.repeatedQueryParams)
	reqID := c.requestCounter.Add(1)

	c.logDebug(reqID, "starting request", "method", method, "url", reqURL)

	// Check cache for GET requests.
	if method == http.MethodGet && c.cache != nil && !reqCfg.noCache {
		if cached, ok := c.cache.Get(reqURL); ok {
			c.logDebug(reqID, "cache hit", "url", reqURL)
			return cached, nil
		}
	}

	// Retry loop: 1 initial attempt + maxRetries retries.
	var lastErr error
	for attempt := range c.maxRetries + 1 {
		if attempt > 0 {
			wait := c.retryWait(attempt-1, lastErr)
			c.logDebug(reqID, "retrying", "attempt", attempt, "wait", wait)
			if err := sleepContext(ctx, wait); err != nil {
				return nil, err
			}
		}

		body, err := c.executeRequest(ctx, method, reqURL, reqID)
		if err == nil {
			// Cache successful GET responses.
			if method == http.MethodGet && c.cache != nil && !reqCfg.noCache {
				ttl := c.defaultCacheTTL
				if reqCfg.cacheTTL > 0 {
					ttl = reqCfg.cacheTTL
				}
				c.cache.Set(reqURL, body, ttl)
			}
			return body, nil
		}

		lastErr = err

		// Don't retry if not retryable.
		if !c.isRetryable(err) {
			return nil, err
		}
	}

	return nil, lastErr
}

// executeRequest performs a single HTTP request with rate limiting, User-Agent
// header, and error parsing.
func (c *internalClient) executeRequest(ctx context.Context, method, reqURL string, reqID int64) ([]byte, error) {
	// Rate limit wait.
	if c.rateLimiter != nil {
		if err := c.rateLimiter.Wait(ctx); err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("mlb: failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", c.userAgent)

	c.logDebug(reqID, "executing request", "method", method, "url", reqURL)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("mlb: failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		contentType := resp.Header.Get("Content-Type")
		apiErr := parseError(resp.StatusCode, body, contentType, reqURL)

		// Parse Retry-After header on 429.
		if resp.StatusCode == 429 {
			if ra := resp.Header.Get("Retry-After"); ra != "" {
				if seconds, parseErr := strconv.Atoi(ra); parseErr == nil {
					apiErr.retryAfter = time.Duration(seconds) * time.Second
				}
			}
		}

		c.logWarn(reqID, "request failed", "status", resp.StatusCode, "url", reqURL)
		return nil, apiErr
	}

	c.logDebug(reqID, "request succeeded", "status", resp.StatusCode)
	return body, nil
}

// buildURL constructs the full request URL from the base URL, path, and query
// parameters. The path is prefixed with "/api/" to form the full API path.
// repeatedParams allows the same key to appear multiple times in the URL, which
// some MLB API endpoints require instead of comma-separated values.
func (c *internalClient) buildURL(path string, queryParams map[string]string, repeatedParams map[string][]string) string {
	var b strings.Builder
	b.WriteString(c.baseURL)
	b.WriteString("/api/")
	b.WriteString(path)

	if len(queryParams) > 0 || len(repeatedParams) > 0 {
		vals := url.Values{}
		for k, v := range queryParams {
			vals.Set(k, v)
		}
		for k, vs := range repeatedParams {
			for _, v := range vs {
				vals.Add(k, v)
			}
		}
		b.WriteByte('?')
		b.WriteString(vals.Encode())
	}

	return b.String()
}

// isRetryable reports whether the given error represents a transient failure
// that may succeed on retry.
//
// Not retryable: context errors, 4xx client errors, deterministic 500s.
// Retryable: 429 (rate limited), transient 5xx (502, 503, 504), network errors.
func (c *internalClient) isRetryable(err error) bool {
	// Context errors are never retryable.
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}

	// Check APIError for status-based retryability.
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		// 429 is always retryable.
		if apiErr.StatusCode == 429 {
			return true
		}
		// 4xx are not retryable.
		if apiErr.StatusCode >= 400 && apiErr.StatusCode < 500 {
			return false
		}
		// Deterministic 500s (with message number) are not retryable.
		if apiErr.isDeterministic() {
			return false
		}
		// Transient 5xx (502, 503, 504, or 500 without message number).
		if apiErr.StatusCode >= 500 {
			return true
		}
	}

	// Network errors are retryable.
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}

	return false
}

// retryWait calculates the duration to wait before retry attempt number
// `attempt` (0-indexed). For 429 errors with a Retry-After header, the
// Retry-After duration is used. Otherwise, exponential backoff is applied:
// 100ms * 2^attempt + random jitter of 0-50ms.
func (c *internalClient) retryWait(attempt int, err error) time.Duration {
	// Honor Retry-After on 429 responses.
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.retryAfter > 0 {
		return apiErr.retryAfter
	}

	// Exponential backoff: 100ms * 2^attempt + 0-50ms jitter.
	base := 100 * time.Millisecond * (1 << uint(attempt))
	jitter := time.Duration(rand.IntN(51)) * time.Millisecond
	return base + jitter
}

// sleepContext waits for the given duration or until the context is cancelled,
// whichever comes first. Returns the context error if cancelled.
func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// logDebug logs a debug message if a logger is configured.
func (c *internalClient) logDebug(reqID int64, msg string, args ...any) {
	if c.logger != nil {
		c.logger.Debug(msg, append([]any{"reqID", reqID}, args...)...)
	}
}

// logWarn logs a warning message if a logger is configured.
func (c *internalClient) logWarn(reqID int64, msg string, args ...any) {
	if c.logger != nil {
		c.logger.Warn(msg, append([]any{"reqID", reqID}, args...)...)
	}
}
