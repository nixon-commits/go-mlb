package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// JobsService provides methods for accessing the Jobs endpoints of the MLB
// Stats API. These endpoints return non-player personnel such as umpires,
// official scorers, datacasters, managers, and coaches.
type JobsService struct {
	client *internalClient
}

// List returns personnel for the given job type code (e.g., "UMPR", "MNGR",
// "SCOR", "MSTR"). The full list of job type codes is available from the
// Meta endpoint (/api/v1/jobTypes).
// It wraps GET /api/v1/jobs.
//
// Common options: WithSportID, WithDate, WithHydrate, WithFields.
func (s *JobsService) List(ctx context.Context, jobType string, opts ...RequestOption) ([]models.JobEntry, error) {
	opts = append([]RequestOption{setQueryParam("jobType", jobType)}, opts...)
	body, err := s.client.do(ctx, http.MethodGet, "v1/jobs", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.JobsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling jobs response: %w", err)
	}

	return resp.Roster, nil
}

// Umpires returns the current umpire roster.
// It wraps GET /api/v1/jobs/umpires.
//
// Unlike the generic List method, this endpoint supports the season parameter.
// Common options: WithSeason, WithSportID, WithDate, WithFields.
func (s *JobsService) Umpires(ctx context.Context, opts ...RequestOption) ([]models.JobEntry, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/jobs/umpires", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.JobsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling umpires response: %w", err)
	}

	return resp.Roster, nil
}

// OfficialScorers returns the current official scorer roster.
// It wraps GET /api/v1/jobs/officialScorers.
//
// Common options: WithSportID, WithDate, WithFields.
func (s *JobsService) OfficialScorers(ctx context.Context, opts ...RequestOption) ([]models.JobEntry, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/jobs/officialScorers", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.JobsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling official scorers response: %w", err)
	}

	return resp.Roster, nil
}

// Datacasters returns the current datacaster/stringer roster.
// It wraps GET /api/v1/jobs/datacasters.
//
// Common options: WithSportID, WithDate, WithFields.
func (s *JobsService) Datacasters(ctx context.Context, opts ...RequestOption) ([]models.JobEntry, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/jobs/datacasters", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.JobsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling datacasters response: %w", err)
	}

	return resp.Roster, nil
}
