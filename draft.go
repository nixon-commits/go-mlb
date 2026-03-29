package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// DraftService provides methods for accessing the MLB Rule 4 (June Amateur)
// Draft endpoints of the MLB Stats API.
type DraftService struct {
	client *internalClient
}

// Get returns all draft picks for the given year, organized by rounds.
// It wraps GET /api/v1/draft/{year}.
//
// Years with no draft data (future years, pre-1965) return a response with
// zero rounds, not an error.
// Common options: WithRound, WithTeamID, WithFields.
func (s *DraftService) Get(ctx context.Context, year int, opts ...RequestOption) (*models.DraftResponse, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/draft/%d", year), opts...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string              `json:"copyright,omitempty"`
		Drafts    models.DraftResponse `json:"drafts"`
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling draft response: %w", err)
	}

	return &wrapper.Drafts, nil
}

// Prospects returns draft prospects for the given year with pagination support.
// It wraps GET /api/v1/draft/prospects/{year}.
//
// The response includes pagination metadata (QueriedSize, ReturnedSize, Offset)
// for iterating through results.
// Common options: WithTeamID, WithPosition, WithRound, WithState, WithCountry,
// WithDrafted, WithPlayerID, WithBisPlayerID, WithLimit, WithOffset, WithSortBy,
// WithFields.
func (s *DraftService) Prospects(ctx context.Context, year int, opts ...RequestOption) (*models.DraftProspectsResponse, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/draft/prospects/%d", year), opts...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string `json:"copyright,omitempty"`
		models.DraftProspectsResponse
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling draft prospects response: %w", err)
	}

	return &wrapper.DraftProspectsResponse, nil
}

// Latest returns the most recent pick and upcoming teams for the given draft year.
// It wraps GET /api/v1/draft/{year}/latest.
//
// For completed drafts, NextUp will be empty and Pick will be the final pick.
// This endpoint is most useful during a live draft for tracking progress.
func (s *DraftService) Latest(ctx context.Context, year int, opts ...RequestOption) (*models.DraftLatestResponse, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/draft/%d/latest", year), opts...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string `json:"copyright,omitempty"`
		models.DraftLatestResponse
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling draft latest response: %w", err)
	}

	return &wrapper.DraftLatestResponse, nil
}
