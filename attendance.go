package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// AttendanceService provides methods for accessing the attendance endpoint
// of the MLB Stats API.
type AttendanceService struct {
	client *internalClient
}

// Get returns aggregate attendance statistics for teams, broken down by season
// and game type. At least one of WithTeamID, WithLeagueID, or WithLeagueListID
// must be provided. It wraps GET /api/v1/attendance.
//
// Common options: WithTeamID, WithLeagueID, WithLeagueListID, WithSeason,
// WithGameType, WithStartDate, WithEndDate, WithHydrate, WithFields.
func (s *AttendanceService) Get(ctx context.Context, opts ...RequestOption) (*models.AttendanceResponse, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/attendance", opts...)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Copyright *string `json:"copyright,omitempty"`
		models.AttendanceResponse
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling attendance response: %w", err)
	}

	return &wrapper.AttendanceResponse, nil
}
