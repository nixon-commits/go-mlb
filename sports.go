package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// SportsService provides methods for accessing sports-related endpoints
// of the MLB Stats API.
type SportsService struct {
	client *internalClient
}

// List returns all sports/league levels tracked by the API.
// It wraps GET /api/v1/sports.
//
// Common options: WithSeason, WithActiveStatus, WithFields.
func (s *SportsService) List(ctx context.Context, opts ...RequestOption) ([]models.Sport, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/sports", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.SportsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling sports response: %w", err)
	}

	return resp.Sports, nil
}

// Get returns the sport with the given sportID.
// It wraps GET /api/v1/sports/{sportId}.
//
// Returns nil, nil if the API returns an empty sports array for the given ID.
// Common options: WithSeason, WithFields.
func (s *SportsService) Get(ctx context.Context, sportID int, opts ...RequestOption) (*models.Sport, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/sports/%d", sportID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.SportsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling sports response: %w", err)
	}

	if len(resp.Sports) == 0 {
		return nil, nil
	}

	return &resp.Sports[0], nil
}

// Players returns all players for the given sport level.
// It wraps GET /api/v1/sports/{sportId}/players.
//
// Common options: WithSeason, WithAccent, WithFields.
func (s *SportsService) Players(ctx context.Context, sportID int, opts ...RequestOption) ([]models.Person, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/sports/%d/players", sportID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.PeopleResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling sports players response: %w", err)
	}

	return resp.People, nil
}

// AllStarBallot returns the All-Star ballot players for the given sport and season.
// It wraps GET /api/v1/sports/{sportId}/allSportBallot.
//
// Common options: WithAccent, WithFields.
func (s *SportsService) AllStarBallot(ctx context.Context, sportID int, season int, opts ...RequestOption) ([]models.Person, error) {
	opts = append([]RequestOption{WithSeason(season)}, opts...)
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/sports/%d/allSportBallot", sportID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.PeopleResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling all-star ballot response: %w", err)
	}

	return resp.People, nil
}
