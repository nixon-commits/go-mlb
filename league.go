package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// LeagueService provides methods for accessing league-related endpoints of
// the MLB Stats API. This includes league listing/detail and All-Star voting
// sub-endpoints.
type LeagueService struct {
	client *internalClient
}

// List returns all leagues matching the given filters.
// It wraps GET /api/v1/league.
//
// Without any options, returns all 118 leagues (active and inactive).
// Common options: WithSportID, WithSeason, WithSeasons, WithLeagueIDs,
// WithActiveStatus, WithFields.
func (s *LeagueService) List(ctx context.Context, opts ...RequestOption) ([]models.League, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/league", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.LeaguesResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling leagues response: %w", err)
	}

	return resp.Leagues, nil
}

// Get returns the league with the given leagueID.
// It wraps GET /api/v1/league/{leagueId}.
//
// Returns nil, nil if the API returns an empty leagues array for the given ID.
// Common options: WithSeason, WithSeasons, WithFields.
func (s *LeagueService) Get(ctx context.Context, leagueID int, opts ...RequestOption) (*models.League, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/league/%d", leagueID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.LeaguesResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling leagues response: %w", err)
	}

	if len(resp.Leagues) == 0 {
		return nil, nil
	}

	return &resp.Leagues[0], nil
}

// AllStarBallot returns All-Star ballot candidates for the given league.
// It wraps GET /api/v1/league/{leagueId}/allStarBallot.
//
// Returns full Person objects. Use WithSeason to query historical data
// (available back to ~2019). Returns an empty slice when voting is not active.
// Common options: WithSeason, WithHydrate, WithFields.
func (s *LeagueService) AllStarBallot(ctx context.Context, leagueID int, opts ...RequestOption) ([]models.Person, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/league/%d/allStarBallot", leagueID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.PeopleResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling all-star ballot response: %w", err)
	}

	return resp.People, nil
}

// AllStarWriteIns returns All-Star write-in candidates for the given league.
// It wraps GET /api/v1/league/{leagueId}/allStarWriteIns.
//
// Similar to AllStarBallot but returns a larger candidate pool and entries
// do not include primaryPosition.
// Common options: WithSeason, WithHydrate, WithFields.
func (s *LeagueService) AllStarWriteIns(ctx context.Context, leagueID int, opts ...RequestOption) ([]models.Person, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/league/%d/allStarWriteIns", leagueID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.PeopleResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling all-star write-ins response: %w", err)
	}

	return resp.People, nil
}

// AllStarFinalVote returns All-Star Final Vote candidates for the given league.
// It wraps GET /api/v1/league/{leagueId}/allStarFinalVote.
//
// Returns a smaller set of players in the final round of voting (~17 per league).
// Common options: WithSeason, WithHydrate, WithFields.
func (s *LeagueService) AllStarFinalVote(ctx context.Context, leagueID int, opts ...RequestOption) ([]models.Person, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/league/%d/allStarFinalVote", leagueID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.PeopleResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling all-star final vote response: %w", err)
	}

	return resp.People, nil
}
