package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// UniformsService provides methods for accessing team and game uniform data
// from the MLB Stats API.
type UniformsService struct {
	client *internalClient
}

// Team returns uniform assets for the given team IDs.
// It wraps GET /api/v1/uniforms/team?teamIds=...
//
// At least one team ID must be provided. By default returns the current season's
// uniforms; use WithSeason to request a specific season (though only the current
// season typically has data).
// Common options: WithSeason, WithFields.
func (s *UniformsService) Team(ctx context.Context, teamIDs []int, opts ...RequestOption) ([]models.TeamUniforms, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/uniforms/team",
		append(opts, setQueryParam("teamIds", joinInts(teamIDs)))...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string `json:"copyright,omitempty"`
		models.TeamUniformsResponse
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling team uniforms response: %w", err)
	}

	return wrapper.Uniforms, nil
}

// Game returns uniform data for the given game primary keys, showing what each
// team wore.
// It wraps GET /api/v1/uniforms/game?gamePks=...
//
// At least one game PK must be provided. Games without uniform data return an
// entry with the gamePk but nil Home/Away fields.
// Common options: WithFields.
func (s *UniformsService) Game(ctx context.Context, gamePks []int, opts ...RequestOption) ([]models.GameUniforms, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/uniforms/game",
		append(opts, setQueryParam("gamePks", joinInts(gamePks)))...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string `json:"copyright,omitempty"`
		models.GameUniformsResponse
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling game uniforms response: %w", err)
	}

	return wrapper.Uniforms, nil
}
