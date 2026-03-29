package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// HighLowService provides methods for accessing the high/low statistical
// records endpoints of the MLB Stats API.
type HighLowService struct {
	client *internalClient
}

// Types returns the available stat types that can be used as sortStat values.
// It wraps GET /api/v1/highLow/types.
//
// The response is a bare JSON array (no object wrapper).
func (s *HighLowService) Types(ctx context.Context) ([]models.HighLowStatType, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/highLow/types")
	if err != nil {
		return nil, err
	}

	var types []models.HighLowStatType
	if err := json.Unmarshal(body, &types); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling high/low types response: %w", err)
	}

	return types, nil
}

// Get returns ranked high/low statistical records for the given highLowType.
// It wraps GET /api/v1/highLow/{highLowType}.
//
// The highLowType must be one of "player", "team", or "game".
// Common options: WithSortStat, WithSeason, WithStatGroup, WithGameType,
// WithTeamID, WithLeagueID, WithSportID, WithLimit, WithFields.
func (s *HighLowService) Get(ctx context.Context, highLowType string, opts ...RequestOption) ([]models.HighLowResult, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/highLow/%s", highLowType), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.HighLowResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling high/low response: %w", err)
	}

	return resp.HighLowResults, nil
}
