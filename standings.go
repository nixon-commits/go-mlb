package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// StandingsService provides methods for accessing standings-related endpoints
// of the MLB Stats API.
type StandingsService struct {
	client *internalClient
}

// List returns standings records for the specified leagues and season.
// It wraps GET /api/v1/standings.
//
// Without WithLeagueID, the API returns empty records (not an error).
// Common options: WithLeagueID, WithSeason, WithStandingsTypes, WithDate,
// WithHydrate, WithFields.
func (s *StandingsService) List(ctx context.Context, opts ...RequestOption) (*models.StandingsResponse, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/standings", opts...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string `json:"copyright,omitempty"`
		models.StandingsResponse
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling standings response: %w", err)
	}

	return &wrapper.StandingsResponse, nil
}
