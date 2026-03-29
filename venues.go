package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// VenuesService provides methods for accessing venue-related endpoints
// of the MLB Stats API.
type VenuesService struct {
	client *internalClient
}

// List returns all venues, optionally filtered by sport, league, or season.
// It wraps GET /api/v1/venues.
//
// Common options: WithSportID, WithLeagueID, WithSeason, WithVenueIDs,
// WithIncludeEvents, WithHydrate, WithFields.
func (s *VenuesService) List(ctx context.Context, opts ...RequestOption) ([]models.Venue, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/venues", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.VenuesResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling venues response: %w", err)
	}

	return resp.Venues, nil
}

// Get returns the venue with the given venueID.
// It wraps GET /api/v1/venues/{venueId}.
//
// Returns nil, nil if the API returns an empty venues array for the given ID.
// Common options: WithSeason, WithHydrate, WithFields.
func (s *VenuesService) Get(ctx context.Context, venueID int, opts ...RequestOption) (*models.Venue, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/venues/%d", venueID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.VenuesResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling venues response: %w", err)
	}

	if len(resp.Venues) == 0 {
		return nil, nil
	}

	return &resp.Venues[0], nil
}
