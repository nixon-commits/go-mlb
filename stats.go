package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/pmurley/go-mlb/models"
)

// StatsService provides methods for accessing the league-wide stats and
// leaderboard endpoints of the MLB Stats API. For per-player stats, use
// PeopleService; for per-team stats, use TeamsService.
type StatsService struct {
	client *internalClient
}

// Stats returns league-wide player statistics with filtering, sorting, and
// pagination. It wraps GET /api/v1/stats.
//
// The statTypes and groups parameters are both required for meaningful results.
// The response contains one StatContainer per stat type/group combination.
// Common options: WithSeason, WithSportID, WithTeamID, WithLeagueID,
// WithGameType, WithPosition, WithPlayerPool, WithSortStat, WithOrder,
// WithLimit, WithOffset, WithStartDate, WithEndDate, WithHydrate, WithFields.
func (s *StatsService) Stats(ctx context.Context, statTypes []models.StatType, groups []models.StatGroup, opts ...RequestOption) (*models.LeagueStatsResponse, error) {
	// Build comma-separated stat types.
	stParts := make([]string, len(statTypes))
	for i, st := range statTypes {
		stParts[i] = string(st)
	}
	// Build comma-separated groups.
	gParts := make([]string, len(groups))
	for i, g := range groups {
		gParts[i] = string(g)
	}

	body, err := s.client.do(ctx, http.MethodGet, "v1/stats",
		append(opts,
			setQueryParam("stats", strings.Join(stParts, ",")),
			setQueryParam("group", strings.Join(gParts, ",")),
		)...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string `json:"copyright,omitempty"`
		models.LeagueStatsResponse
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling stats response: %w", err)
	}

	return &wrapper.LeagueStatsResponse, nil
}

// Leaders returns statistical leaderboards for the given categories.
// It wraps GET /api/v1/stats/leaders.
//
// The categories parameter lists one or more leader category names from
// /api/v1/leagueLeaderTypes (e.g., "homeRuns", "battingAverage").
// Common options: WithSeason, WithStatGroup, WithSportID, WithTeamID,
// WithLeagueID, WithPosition, WithPlayerPool, WithPlayerActive,
// WithLeaderGameTypes, WithLimit, WithOffset, WithHydrate, WithFields.
func (s *StatsService) Leaders(ctx context.Context, categories []string, opts ...RequestOption) (*models.LeadersResponse, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/stats/leaders",
		append(opts, WithLeaderCategories(categories...))...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string `json:"copyright,omitempty"`
		models.LeadersResponse
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling leaders response: %w", err)
	}

	return &wrapper.LeadersResponse, nil
}

// StreakTypes returns the parameter options for streak queries, including
// valid streak levels, spans, org types, and statistics.
// It wraps GET /api/v1/streaks/types.
//
// Note: The main /streaks endpoint requires authentication and is not
// available in this SDK. This endpoint is public and provides reference
// data for streak statistics.
func (s *StatsService) StreakTypes(ctx context.Context, opts ...RequestOption) (*models.StreakTypesResponse, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/streaks/types", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.StreakTypesResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling streak types response: %w", err)
	}

	return &resp, nil
}
