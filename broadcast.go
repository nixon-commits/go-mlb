package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/pmurley/go-mlb/models"
)

// BroadcastService provides methods for accessing broadcaster-related endpoints
// of the MLB Stats API.
type BroadcastService struct {
	client *internalClient
}

// List returns all broadcasters matching the given request options.
// It wraps GET /api/v1/broadcasters.
//
// By default, only active broadcasters are returned. Use WithActiveStatus("b")
// to include both active and inactive, or WithActiveStatus("n") for inactive only.
// Common options: WithActiveStatus, WithFields.
func (s *BroadcastService) List(ctx context.Context, opts ...RequestOption) ([]models.Broadcaster, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/broadcasters", opts...)
	if err != nil {
		return nil, err
	}

	var broadcasters []models.Broadcaster
	if err := json.Unmarshal(body, &broadcasters); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling broadcasters response: %w", err)
	}

	return broadcasters, nil
}

// Get returns the broadcasters with the given IDs.
// It wraps GET /api/v1/broadcast?broadcasterIds=...
//
// At least one broadcaster ID must be provided. Returns both active and inactive
// broadcasters regardless of status. Non-existent IDs are silently omitted from
// the response (no error).
// Common options: WithFields.
func (s *BroadcastService) Get(ctx context.Context, broadcasterIDs []int, opts ...RequestOption) ([]models.Broadcaster, error) {
	strs := make([]string, len(broadcasterIDs))
	for i, id := range broadcasterIDs {
		strs[i] = strconv.Itoa(id)
	}
	body, err := s.client.do(ctx, http.MethodGet, "v1/broadcast",
		append(opts, setQueryParam("broadcasterIds", strings.Join(strs, ",")))...)
	if err != nil {
		return nil, err
	}

	var broadcasters []models.Broadcaster
	if err := json.Unmarshal(body, &broadcasters); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling broadcast response: %w", err)
	}

	return broadcasters, nil
}
