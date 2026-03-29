package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// TeamsService provides methods for accessing team-related endpoints
// of the MLB Stats API.
type TeamsService struct {
	client *internalClient
}

// List returns all teams matching the given request options.
// It wraps GET /api/v1/teams.
//
// Common options: WithSportID, WithLeagueID, WithSeason, WithActiveStatus,
// WithHydrate, WithFields.
func (s *TeamsService) List(ctx context.Context, opts ...RequestOption) ([]models.Team, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/teams", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.TeamsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling teams response: %w", err)
	}

	return resp.Teams, nil
}

// Get returns the team with the given teamID.
// It wraps GET /api/v1/teams/{teamId}.
//
// Returns nil, nil if the API returns an empty teams array for the given ID.
// Common options: WithSeason, WithHydrate, WithFields.
func (s *TeamsService) Get(ctx context.Context, teamID int, opts ...RequestOption) (*models.Team, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/teams/%d", teamID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.TeamsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling teams response: %w", err)
	}

	if len(resp.Teams) == 0 {
		return nil, nil
	}

	return &resp.Teams[0], nil
}

// History returns historical records for the team with the given teamID.
// It wraps GET /api/v1/teams/{teamId}/history.
//
// Each element in the returned slice represents the team's record for a
// particular season. Common options: WithStartSeason, WithEndSeason, WithFields.
func (s *TeamsService) History(ctx context.Context, teamID int, opts ...RequestOption) ([]models.Team, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/teams/%d/history", teamID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.TeamsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling teams response: %w", err)
	}

	return resp.Teams, nil
}

// HistoryAll returns historical records for all teams.
// It wraps GET /api/v1/teams/history.
//
// Common options: WithSportID, WithLeagueID, WithFields.
func (s *TeamsService) HistoryAll(ctx context.Context, opts ...RequestOption) ([]models.Team, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/teams/history", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.TeamsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling teams response: %w", err)
	}

	return resp.Teams, nil
}

// Affiliates returns the minor league affiliates for the team with the given teamID.
// It wraps GET /api/v1/teams/{teamId}/affiliates.
//
// Common options: WithSeason, WithSportID, WithFields.
func (s *TeamsService) Affiliates(ctx context.Context, teamID int, opts ...RequestOption) ([]models.Team, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/teams/%d/affiliates", teamID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.TeamsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling teams response: %w", err)
	}

	return resp.Teams, nil
}

// AffiliatesAll returns affiliate relationships for all teams.
// It wraps GET /api/v1/teams/affiliates.
//
// Common options: WithTeamID, WithSeason, WithSportID, WithFields.
func (s *TeamsService) AffiliatesAll(ctx context.Context, opts ...RequestOption) ([]models.Team, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/teams/affiliates", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.TeamsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling teams response: %w", err)
	}

	return resp.Teams, nil
}

// Roster returns the roster for the team with the given teamID.
// It wraps GET /api/v1/teams/{teamId}/roster.
//
// Common options: WithRosterType, WithSeason, WithDate, WithHydrate, WithFields.
func (s *TeamsService) Roster(ctx context.Context, teamID int, opts ...RequestOption) ([]models.RosterEntry, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/teams/%d/roster", teamID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.RosterResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling roster response: %w", err)
	}

	return resp.Roster, nil
}

// Coaches returns the coaching staff for the team with the given teamID.
// It wraps GET /api/v1/teams/{teamId}/coaches.
//
// Common options: WithSeason, WithDate, WithFields.
func (s *TeamsService) Coaches(ctx context.Context, teamID int, opts ...RequestOption) ([]models.CoachEntry, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/teams/%d/coaches", teamID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.CoachResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling coaches response: %w", err)
	}

	return resp.Roster, nil
}

// Personnel returns the full personnel list for the team with the given teamID,
// including non-uniformed staff. It wraps GET /api/v1/teams/{teamId}/personnel.
//
// Common options: WithSeason, WithDate, WithFields.
func (s *TeamsService) Personnel(ctx context.Context, teamID int, opts ...RequestOption) ([]models.CoachEntry, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/teams/%d/personnel", teamID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.CoachResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling personnel response: %w", err)
	}

	return resp.Roster, nil
}

// Alumni returns alumni for the team with the given teamID.
// It wraps GET /api/v1/teams/{teamId}/alumni.
//
// Common options: WithSeason, WithHydrate, WithFields.
func (s *TeamsService) Alumni(ctx context.Context, teamID int, opts ...RequestOption) ([]models.Person, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/teams/%d/alumni", teamID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.PeopleResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling alumni response: %w", err)
	}

	return resp.People, nil
}

// Stats returns team-level statistics for the team with the given teamID.
// It wraps GET /api/v1/teams/{teamId}/stats.
//
// Common options: WithStatType, WithStatGroup, WithSeason, WithFields.
func (s *TeamsService) Stats(ctx context.Context, teamID int, opts ...RequestOption) ([]models.TeamStat, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/teams/%d/stats", teamID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.TeamStatsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling stats response: %w", err)
	}

	return resp.Stats, nil
}

// Leaders returns the team leaderboards for the team with the given teamID.
// It wraps GET /api/v1/teams/{teamId}/leaders.
//
// Common options: WithLeaderCategory, WithSeason, WithLimit, WithFields.
func (s *TeamsService) Leaders(ctx context.Context, teamID int, opts ...RequestOption) ([]models.TeamLeaderCategory, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/teams/%d/leaders", teamID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.TeamLeadersResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling leaders response: %w", err)
	}

	return resp.TeamLeaders, nil
}

// StatsAll returns team-level statistics across all teams.
// It wraps GET /api/v1/teams/stats.
//
// Common options: WithStatType, WithStatGroup, WithSeason, WithFields.
func (s *TeamsService) StatsAll(ctx context.Context, opts ...RequestOption) ([]models.TeamStat, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/teams/stats", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.TeamStatsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling stats response: %w", err)
	}

	return resp.Stats, nil
}

// LeadersAll returns league-wide team leaderboards across all teams.
// It wraps GET /api/v1/teams/stats/leaders.
//
// Common options: WithLeaderCategory, WithSeason, WithLimit, WithFields.
func (s *TeamsService) LeadersAll(ctx context.Context, opts ...RequestOption) ([]models.LeagueLeaderCategory, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/teams/stats/leaders", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.LeagueLeadersResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling league leaders response: %w", err)
	}

	return resp.LeagueLeaders, nil
}
