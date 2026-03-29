package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// AwardsService provides methods for accessing award-related endpoints
// of the MLB Stats API.
type AwardsService struct {
	client *internalClient
}

// List returns all award types matching the given request options.
// It wraps GET /api/v1/awards.
//
// Common options: WithOrgID, WithFields.
func (s *AwardsService) List(ctx context.Context, opts ...RequestOption) ([]models.AwardDefinition, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/awards", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.AwardDefinitionsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling awards response: %w", err)
	}

	return resp.Awards, nil
}

// Get returns the award with the given awardID.
// It wraps GET /api/v1/awards/{awardId}.
//
// Returns nil, nil if the API returns an empty awards array for the given ID.
// Note: non-existent IDs return a 404 error, not an empty array.
// Common options: WithFields.
func (s *AwardsService) Get(ctx context.Context, awardID string, opts ...RequestOption) (*models.AwardDefinition, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/awards/%s", awardID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.AwardDefinitionsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling awards response: %w", err)
	}

	if len(resp.Awards) == 0 {
		return nil, nil
	}

	return &resp.Awards[0], nil
}

// Recipients returns the recipients of the award with the given awardID.
// It wraps GET /api/v1/awards/{awardId}/recipients.
//
// Without WithSeason, returns all-time recipients (newest first). The season
// parameter accepts only a single year; multiple seasons require separate calls.
//
// Common options: WithSeason, WithSportID, WithLeagueID, WithHydrate("team"),
// WithFields.
func (s *AwardsService) Recipients(ctx context.Context, awardID string, opts ...RequestOption) ([]models.AwardRecipient, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/awards/%s/recipients", awardID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.AwardRecipientsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling award recipients response: %w", err)
	}

	return resp.Awards, nil
}
