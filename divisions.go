package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// DivisionsService provides methods for accessing division-related endpoints
// of the MLB Stats API.
type DivisionsService struct {
	client *internalClient
}

// List returns all divisions, optionally filtered by sport, league, or season.
// It wraps GET /api/v1/divisions.
//
// Common options: WithSportID, WithLeagueID, WithSeason, WithIncludeInactive, WithHydrate, WithFields.
func (s *DivisionsService) List(ctx context.Context, opts ...RequestOption) ([]models.Division, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/divisions", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.DivisionsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling divisions response: %w", err)
	}

	return resp.Divisions, nil
}

// Get returns the division with the given divisionID.
// It wraps GET /api/v1/divisions/{divisionId}.
//
// Returns nil, nil if the API returns an empty divisions array for the given ID.
// Common options: WithSeason, WithHydrate, WithFields.
func (s *DivisionsService) Get(ctx context.Context, divisionID int, opts ...RequestOption) (*models.Division, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/divisions/%d", divisionID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.DivisionsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling divisions response: %w", err)
	}

	if len(resp.Divisions) == 0 {
		return nil, nil
	}

	return &resp.Divisions[0], nil
}
