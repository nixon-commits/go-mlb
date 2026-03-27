package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// ScheduleService provides methods for accessing schedule-related endpoints
// of the MLB Stats API.
type ScheduleService struct {
	client *internalClient
}

// Games returns the game schedule for the given filters. If no date options are
// provided, the API defaults to today's date. At least WithSportID or a game PK
// option must be provided. It wraps GET /api/v1/schedule.
//
// Common options: WithSportID (usually required), WithDate, WithStartDate,
// WithEndDate, WithSeason, WithTeamID, WithGameType, WithGameTypes,
// WithHydrate, WithFields.
func (s *ScheduleService) Games(ctx context.Context, opts ...RequestOption) (*models.ScheduleResponse, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/schedule", opts...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string `json:"copyright,omitempty"`
		models.ScheduleResponse
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling schedule response: %w", err)
	}

	return &wrapper.ScheduleResponse, nil
}
