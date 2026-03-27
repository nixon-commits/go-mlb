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
