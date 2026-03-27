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

// Boxscore returns the full boxscore for the given game, including per-player
// game and season stats, team totals, officials, game notes, and top performers.
// It wraps GET /api/v1/game/{gamePk}/boxscore.
//
// Note: the API returns HTTP 200 with an empty structure for invalid game PKs
// (not 404 like the linescore endpoint).
// Common options: WithTimecode, WithFields.
func (s *GameService) Boxscore(ctx context.Context, gamePk int, opts ...RequestOption) (*models.Boxscore, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/game/%d/boxscore", gamePk), opts...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string `json:"copyright,omitempty"`
		models.Boxscore
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling boxscore response: %w", err)
	}

	return &wrapper.Boxscore, nil
}

// PlayByPlay returns the complete play-by-play data for the given game,
// including every at-bat, pitch, and action event with Statcast tracking data.
// It wraps GET /api/v1/game/{gamePk}/playByPlay.
//
// The Play types returned here are the same structure used by the live feed,
// winProbability, and withMetrics endpoints.
// Common options: WithTimecode, WithFields.
func (s *GameService) PlayByPlay(ctx context.Context, gamePk int, opts ...RequestOption) (*models.PlayByPlayResponse, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/game/%d/playByPlay", gamePk), opts...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string `json:"copyright,omitempty"`
		models.PlayByPlayResponse
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling play-by-play response: %w", err)
	}

	return &wrapper.PlayByPlayResponse, nil
}
