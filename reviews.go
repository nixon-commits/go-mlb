package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// ReviewService provides methods for accessing the replay review endpoint
// of the MLB Stats API.
type ReviewService struct {
	client *internalClient
}

// Get returns all replay reviews for a given sport, season, and game type.
// Each split represents one reviewed play, including the review type, outcome,
// teams, and game context. It wraps GET /api/v1/review.
//
// The sportID, season, and gameType parameters are all required by the API.
// Common options: WithFields.
func (s *ReviewService) Get(ctx context.Context, sportID int, season int, gameType models.GameType, opts ...RequestOption) (*models.ReviewResponse, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/review",
		append(opts, WithSportID(sportID), WithSeason(season), WithGameType(gameType))...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string `json:"copyright,omitempty"`
		models.ReviewResponse
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling review response: %w", err)
	}

	return &wrapper.ReviewResponse, nil
}
