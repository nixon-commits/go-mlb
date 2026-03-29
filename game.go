package mlb

import (
	"bytes"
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

// LiveFeed returns the complete live feed (GUMBO) for the given game, including
// game metadata, all plays with pitch-level tracking, boxscore, linescore, and
// game information.
// It wraps GET /api/v1.1/game/{gamePk}/feed/live.
//
// Note: uses API version v1.1 (v1 returns 404 for live feed endpoints).
// Non-existent numeric gamePks return HTTP 200 with gamePk=0 and status "Unknown".
// Common options: WithTimecode, WithLanguage, WithFields.
func (s *GameService) LiveFeed(ctx context.Context, gamePk int, opts ...RequestOption) (*models.LiveFeedResponse, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1.1/game/%d/feed/live", gamePk), opts...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string `json:"copyright,omitempty"`
		models.LiveFeedResponse
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling live feed response: %w", err)
	}

	return &wrapper.LiveFeedResponse, nil
}

// Timestamps returns all available timecodes for a game's live feed.
// Each timecode is a string in YYYYMMDD_HHMMSS format that can be passed
// to WithTimecode on LiveFeed or to WithStartTimecode/WithEndTimecode on DiffPatch.
// It wraps GET /api/v1.1/game/{gamePk}/feed/live/timestamps.
//
// Returns an empty slice for non-existent games (the API returns 200 with []).
func (s *GameService) Timestamps(ctx context.Context, gamePk int, opts ...RequestOption) ([]string, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1.1/game/%d/feed/live/timestamps", gamePk), opts...)
	if err != nil {
		return nil, err
	}

	var timestamps []string
	if err := json.Unmarshal(body, &timestamps); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling timestamps response: %w", err)
	}

	return timestamps, nil
}

// DiffPatch returns differential updates between timestamps for a game's live feed.
// It wraps GET /api/v1.1/game/{gamePk}/feed/live/diffPatch.
//
// The response type varies based on parameters and timestamp range:
//   - DiffPatchEmpty: nothing changed (empty array from API)
//   - DiffPatchPatches: RFC 6902 JSON Patch operations (gap ≤4 timestamps, no fullUpdate)
//   - DiffPatchSnapshot: full game state (gap >4, fullUpdate checkpoint, or single timecode)
//
// Common options: WithStartTimecode, WithEndTimecode, WithFields.
func (s *GameService) DiffPatch(ctx context.Context, gamePk int, opts ...RequestOption) (*models.DiffPatchResponse, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1.1/game/%d/feed/live/diffPatch", gamePk), opts...)
	if err != nil {
		return nil, err
	}

	// The API returns three response shapes. Detect by first non-whitespace byte.
	body = bytes.TrimSpace(body)
	if len(body) == 0 {
		return &models.DiffPatchResponse{Type: models.DiffPatchEmpty}, nil
	}

	switch body[0] {
	case '[':
		// Array: either empty [] or diff patches [{"diff": [...]}]
		var entries []models.DiffPatchEntry
		if err := json.Unmarshal(body, &entries); err != nil {
			return nil, fmt.Errorf("mlb: unmarshaling diffpatch patches response: %w", err)
		}
		if len(entries) == 0 {
			return &models.DiffPatchResponse{Type: models.DiffPatchEmpty}, nil
		}
		return &models.DiffPatchResponse{
			Type:    models.DiffPatchPatches,
			Patches: entries,
		}, nil

	case '{':
		// Object: full game snapshot
		var snapshot models.LiveFeedResponse
		if err := json.Unmarshal(body, &snapshot); err != nil {
			return nil, fmt.Errorf("mlb: unmarshaling diffpatch snapshot response: %w", err)
		}
		return &models.DiffPatchResponse{
			Type:     models.DiffPatchSnapshot,
			Snapshot: &snapshot,
		}, nil

	default:
		return nil, fmt.Errorf("mlb: unexpected diffpatch response starting with %q", string(body[:1]))
	}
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
