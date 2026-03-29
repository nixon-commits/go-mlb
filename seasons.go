package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// SeasonsService provides methods for accessing season-related endpoints of the
// MLB Stats API.
type SeasonsService struct {
	client *internalClient
}

// All returns all seasons for a given sport, league, or division.
// It wraps GET /api/v1/seasons/all.
//
// At least one of WithSportID, WithLeagueID, or WithDivisionID must be provided
// to get results; otherwise the API returns an empty array.
// Common options: WithSportID, WithLeagueID, WithDivisionID, WithFields.
func (s *SeasonsService) All(ctx context.Context, opts ...RequestOption) ([]models.Season, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/seasons/all", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.SeasonsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling seasons response: %w", err)
	}

	return resp.Seasons, nil
}

// List returns season(s) for the given sport, optionally filtered by season year.
// It wraps GET /api/v1/seasons.
//
// Without WithSeason, returns only the current/upcoming season. Use WithSeason
// to request specific years (supports comma-delimited multi-season via the option).
// Common options: WithSeason, WithFields.
func (s *SeasonsService) List(ctx context.Context, sportID int, opts ...RequestOption) ([]models.Season, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/seasons",
		append(opts, WithSportID(sportID))...)
	if err != nil {
		return nil, err
	}

	var resp models.SeasonsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling seasons response: %w", err)
	}

	return resp.Seasons, nil
}

// Get returns a single season by its year identifier.
// It wraps GET /api/v1/seasons/{seasonId}.
//
// Returns nil, nil if the API returns an empty seasons array for the given ID.
// Common options: WithFields.
func (s *SeasonsService) Get(ctx context.Context, seasonID string, sportID int, opts ...RequestOption) (*models.Season, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/seasons/%s", seasonID),
		append(opts, WithSportID(sportID))...)
	if err != nil {
		return nil, err
	}

	var resp models.SeasonsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling seasons response: %w", err)
	}

	if len(resp.Seasons) == 0 {
		return nil, nil
	}

	return &resp.Seasons[0], nil
}
