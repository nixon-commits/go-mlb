package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// HomeRunDerbyService provides methods for accessing Home Run Derby endpoints
// of the MLB Stats API. HRD events use event IDs (not regular gamePks) — these
// can be discovered via the schedule events endpoint.
type HomeRunDerbyService struct {
	client *internalClient
}

// Get returns the Home Run Derby data for the given event ID in its default
// (bracket) format.
// It wraps GET /api/v1/homeRunDerby/{gamePk}.
//
// Returns nil, nil if no data exists for the given event ID.
// Common options: WithFields.
func (s *HomeRunDerbyService) Get(ctx context.Context, gamePk int, opts ...RequestOption) (*models.HomeRunDerby, error) {
	return s.fetch(ctx, fmt.Sprintf("v1/homeRunDerby/%d", gamePk), opts...)
}

// Bracket returns the Home Run Derby data with all rounds in bracket format —
// batters organized into matchups with topSeed/bottomSeed pairings.
// It wraps GET /api/v1/homeRunDerby/{gamePk}/bracket.
//
// Common options: WithFields.
func (s *HomeRunDerbyService) Bracket(ctx context.Context, gamePk int, opts ...RequestOption) (*models.HomeRunDerby, error) {
	return s.fetch(ctx, fmt.Sprintf("v1/homeRunDerby/%d/bracket", gamePk), opts...)
}

// Pool returns the Home Run Derby data with all rounds in pool format —
// batters listed as a flat array without matchup pairings.
// It wraps GET /api/v1/homeRunDerby/{gamePk}/pool.
//
// Common options: WithFields.
func (s *HomeRunDerbyService) Pool(ctx context.Context, gamePk int, opts ...RequestOption) (*models.HomeRunDerby, error) {
	return s.fetch(ctx, fmt.Sprintf("v1/homeRunDerby/%d/pool", gamePk), opts...)
}

// Mixed returns the Home Run Derby data with rounds formatted according to
// their actual type — Pool-type rounds use the Batters array, Bracket-type
// rounds use Matchups. This is the most accurate representation for 2024+
// derbies that mix round formats.
// It wraps GET /api/v1/homeRunDerby/{gamePk}/mixed.
//
// Common options: WithFields.
func (s *HomeRunDerbyService) Mixed(ctx context.Context, gamePk int, opts ...RequestOption) (*models.HomeRunDerby, error) {
	return s.fetch(ctx, fmt.Sprintf("v1/homeRunDerby/%d/mixed", gamePk), opts...)
}

// fetch is the shared implementation for all HRD endpoints.
func (s *HomeRunDerbyService) fetch(ctx context.Context, path string, opts ...RequestOption) (*models.HomeRunDerby, error) {
	body, err := s.client.do(ctx, http.MethodGet, path, opts...)
	if err != nil {
		return nil, err
	}

	var resp models.HomeRunDerby
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling home run derby response: %w", err)
	}

	return &resp, nil
}
