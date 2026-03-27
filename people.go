package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// PeopleService provides methods for accessing people-related endpoints
// of the MLB Stats API.
type PeopleService struct {
	client *internalClient
}

// Get returns the person with the given personID.
// It wraps GET /api/v1/people/{personId}.
//
// Returns nil, nil if the API returns an empty people array for the given ID.
// Common options: WithHydrate, WithAccent, WithFields.
func (s *PeopleService) Get(ctx context.Context, personID int, opts ...RequestOption) (*models.Person, error) {
	body, err := s.client.do(ctx, http.MethodGet, fmt.Sprintf("v1/people/%d", personID), opts...)
	if err != nil {
		return nil, err
	}

	var resp models.PeopleResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling people response: %w", err)
	}

	if len(resp.People) == 0 {
		return nil, nil
	}

	return &resp.People[0], nil
}

// List returns biographical data for multiple people by their IDs.
// It wraps GET /api/v1/people?personIds=...
//
// Common options: WithHydrate, WithAccent, WithFields.
func (s *PeopleService) List(ctx context.Context, personIDs []int, opts ...RequestOption) ([]models.Person, error) {
	opts = append([]RequestOption{WithPersonIDs(personIDs...)}, opts...)
	body, err := s.client.do(ctx, http.MethodGet, "v1/people", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.PeopleResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling people response: %w", err)
	}

	return resp.People, nil
}
