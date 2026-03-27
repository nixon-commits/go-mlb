package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// GameService provides methods for accessing game-related endpoints
// of the MLB Stats API.
type GameService struct {
	client *internalClient
}

// Linescore returns the inning-by-inning linescore for the given game.
// It wraps GET /api/v1/game/{gamePk}/linescore.
//
// Common options: WithTimecode, WithFields.
func (s *GameService) Linescore(ctx context.Context, gamePk int, opts ...RequestOption) (*models.Linescore, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/game/%d/linescore", gamePk), opts...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string `json:"copyright,omitempty"`
		models.Linescore
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling linescore response: %w", err)
	}

	return &wrapper.Linescore, nil
}
