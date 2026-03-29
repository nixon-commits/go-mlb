package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// ConferenceService provides methods for accessing conference-related endpoints
// of the MLB Stats API.
type ConferenceService struct {
	client *internalClient
}

// List returns all conferences.
// It wraps GET /api/v1/conferences.
//
// Common options: WithSeason, WithFields.
func (s *ConferenceService) List(ctx context.Context, opts ...RequestOption) ([]models.Conference, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/conferences", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.ConferencesResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling conferences response: %w", err)
	}

	return resp.Conferences, nil
}

// Get returns the conference with the given conferenceID.
// It wraps GET /api/v1/conferences/{conferenceId}.
//
// Returns nil, nil if the API returns an empty conferences array for the given ID.
// Common options: WithSeason, WithFields.
func (s *ConferenceService) Get(ctx context.Context, conferenceID int, opts ...RequestOption) (*models.Conference, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/conferences/%d", conferenceID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.ConferencesResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling conferences response: %w", err)
	}

	if len(resp.Conferences) == 0 {
		return nil, nil
	}

	return &resp.Conferences[0], nil
}
