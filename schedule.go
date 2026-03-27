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

// Events returns non-game events (ballpark tours, studio events, etc.)
// for the given filters. It wraps GET /api/v1/schedule/events.
//
// Common options: WithSportID, WithDate, WithStartDate, WithEndDate,
// WithSeason, WithFields.
func (s *ScheduleService) Events(ctx context.Context, opts ...RequestOption) (*models.ScheduleResponse, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/schedule/events", opts...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string `json:"copyright,omitempty"`
		models.ScheduleResponse
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling schedule events response: %w", err)
	}

	return &wrapper.ScheduleResponse, nil
}

// Postseason returns the postseason schedule for the given season, organized by date.
// It wraps GET /api/v1/schedule/postseason.
//
// Common options: WithGameTypes, WithSeriesNumber, WithHydrate, WithFields.
func (s *ScheduleService) Postseason(ctx context.Context, season int, opts ...RequestOption) (*models.ScheduleResponse, error) {
	opts = append([]RequestOption{WithSeason(season)}, opts...)
	body, err := s.client.do(ctx, http.MethodGet, "v1/schedule/postseason", opts...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string `json:"copyright,omitempty"`
		models.ScheduleResponse
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling postseason schedule response: %w", err)
	}

	return &wrapper.ScheduleResponse, nil
}

// PostseasonSeries returns the postseason schedule organized by series rather
// than by date. It wraps GET /api/v1/schedule/postseason/series.
//
// Common options: WithGameTypes, WithSeriesNumber, WithDate, WithStartDate,
// WithEndDate, WithHydrate, WithFields.
func (s *ScheduleService) PostseasonSeries(ctx context.Context, season int, opts ...RequestOption) (*models.PostseasonSeriesResponse, error) {
	opts = append([]RequestOption{WithSeason(season)}, opts...)
	body, err := s.client.do(ctx, http.MethodGet, "v1/schedule/postseason/series", opts...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string `json:"copyright,omitempty"`
		models.PostseasonSeriesResponse
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling postseason series response: %w", err)
	}

	return &wrapper.PostseasonSeriesResponse, nil
}

// TiedGames returns games that ended in a tie for the given season.
// Tied games are rare in MLB — most seasons have zero.
// It wraps GET /api/v1/schedule/games/tied.
//
// Common options: WithSportID, WithGameTypes, WithFields.
func (s *ScheduleService) TiedGames(ctx context.Context, season int, opts ...RequestOption) (*models.ScheduleResponse, error) {
	opts = append([]RequestOption{WithSeason(season)}, opts...)
	body, err := s.client.do(ctx, http.MethodGet, "v1/schedule/games/tied", opts...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string `json:"copyright,omitempty"`
		models.ScheduleResponse
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling tied games response: %w", err)
	}

	return &wrapper.ScheduleResponse, nil
}
