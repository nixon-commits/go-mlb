package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// MilestonesService provides methods for accessing milestone-related endpoints
// of the MLB Stats API. Milestones track career statistical achievements
// (e.g., 500 home runs, 3000 hits) at Sport, League, and Team levels.
type MilestonesService struct {
	client *internalClient
}

// List returns pending and achieved career milestones.
// It wraps GET /api/v1/milestones.
//
// Without options, returns current-season milestones (~77 results).
// With WithSeason, returns all milestones for that season (up to ~1,700).
//
// Common options: WithSeason, WithPlayerIDs, WithTeamID, WithOrgType,
// WithMilestoneStatistics, WithMilestoneValues, WithStatGroup, WithShowFirsts,
// WithIsLastAchievement, WithLimit, WithHydrate, WithFields.
func (s *MilestonesService) List(ctx context.Context, opts ...RequestOption) ([]models.Milestone, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/milestones", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.MilestonesResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling milestones response: %w", err)
	}

	return resp.Milestones, nil
}

// Types returns the list of milestone type categories (Cumulative, Top-n).
// It wraps GET /api/v1/milestoneTypes.
//
// This endpoint returns a bare JSON array (no object wrapper).
func (s *MilestonesService) Types(ctx context.Context) ([]models.MilestoneType, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/milestoneTypes")
	if err != nil {
		return nil, err
	}

	var types []models.MilestoneType
	if err := json.Unmarshal(body, &types); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling milestone types response: %w", err)
	}

	return types, nil
}

// Statistics returns the list of statistics tracked for milestones (19 total).
// It wraps GET /api/v1/milestoneStatistics.
//
// This endpoint returns a bare JSON array (no object wrapper).
func (s *MilestonesService) Statistics(ctx context.Context) ([]models.MilestoneStatistic, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/milestoneStatistics")
	if err != nil {
		return nil, err
	}

	var stats []models.MilestoneStatistic
	if err := json.Unmarshal(body, &stats); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling milestone statistics response: %w", err)
	}

	return stats, nil
}

// Durations returns the list of milestone duration types (Career, Season, Month, Game).
// It wraps GET /api/v1/milestoneDurations.
//
// This endpoint returns a bare JSON array (no object wrapper).
func (s *MilestonesService) Durations(ctx context.Context) ([]models.MilestoneDuration, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/milestoneDurations")
	if err != nil {
		return nil, err
	}

	var durations []models.MilestoneDuration
	if err := json.Unmarshal(body, &durations); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling milestone durations response: %w", err)
	}

	return durations, nil
}

// AchievementStatuses returns the list of milestone achievement statuses
// (Achieved, Tied, Pending).
// It wraps GET /api/v1/achievementStatuses.
//
// Note: the field names in this response ("achievementType*") differ from the
// field names used in milestone data objects ("achievementStatus*").
// This endpoint returns a bare JSON array (no object wrapper).
func (s *MilestonesService) AchievementStatuses(ctx context.Context) ([]models.AchievementStatus, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/achievementStatuses")
	if err != nil {
		return nil, err
	}

	var statuses []models.AchievementStatus
	if err := json.Unmarshal(body, &statuses); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling achievement statuses response: %w", err)
	}

	return statuses, nil
}

// Lookups returns all four enum types in a single response: achievement statuses,
// milestone types, milestone statistics, and milestone durations.
// It wraps GET /api/v1/milestoneLookups.
func (s *MilestonesService) Lookups(ctx context.Context) (*models.MilestoneLookupsResponse, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/milestoneLookups")
	if err != nil {
		return nil, err
	}

	var resp models.MilestoneLookupsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling milestone lookups response: %w", err)
	}

	return &resp, nil
}
