package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDraftService_Get(t *testing.T) {
	fixture := loadFixture(t, "testdata/draft/get.json")

	var capturedPath string
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	draft, err := client.Draft.Get(context.Background(), 2024, WithRound("1"))
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if capturedPath != "/api/v1/draft/2024" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/draft/2024")
	}

	if capturedQuery != "round=1" {
		t.Errorf("query = %q, want %q", capturedQuery, "round=1")
	}

	if draft.DraftYear != 2024 {
		t.Errorf("DraftYear = %d, want 2024", draft.DraftYear)
	}

	if len(draft.Rounds) != 1 {
		t.Fatalf("len(Rounds) = %d, want 1", len(draft.Rounds))
	}

	round := draft.Rounds[0]
	if round.Round != "1" {
		t.Errorf("round.Round = %q, want %q", round.Round, "1")
	}

	if len(round.Picks) != 2 {
		t.Fatalf("len(Picks) = %d, want 2", len(round.Picks))
	}

	first := round.Picks[0]
	if first.PickNumber != 1 {
		t.Errorf("first.PickNumber = %d, want 1", first.PickNumber)
	}
	if first.Person.FullName != "Travis Bazzana" {
		t.Errorf("first.Person.FullName = %q, want %q", first.Person.FullName, "Travis Bazzana")
	}
	if first.Team.ID != 114 {
		t.Errorf("first.Team.ID = %d, want 114", first.Team.ID)
	}
	if first.Rank == nil || *first.Rank != 1 {
		t.Errorf("first.Rank = %v, want 1", first.Rank)
	}
	if first.PickValue == nil || *first.PickValue != "10570600" {
		t.Errorf("first.PickValue = %v, want %q", first.PickValue, "10570600")
	}
	if first.Home.Country != "AUS" {
		t.Errorf("first.Home.Country = %q, want %q", first.Home.Country, "AUS")
	}
	// Australian player has no home state
	if first.Home.State != nil {
		t.Errorf("first.Home.State = %v, want nil (international player)", first.Home.State)
	}
	if first.DraftType.Code != "JR" {
		t.Errorf("first.DraftType.Code = %q, want %q", first.DraftType.Code, "JR")
	}
}

func TestDraftService_Get_EmptyRounds(t *testing.T) {
	emptyDraft, _ := json.Marshal(map[string]any{
		"copyright": "test",
		"drafts": map[string]any{
			"draftYear": 2030,
			"rounds":    []any{},
		},
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(emptyDraft)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	draft, err := client.Draft.Get(context.Background(), 2030)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if draft.DraftYear != 2030 {
		t.Errorf("DraftYear = %d, want 2030", draft.DraftYear)
	}

	if len(draft.Rounds) != 0 {
		t.Errorf("len(Rounds) = %d, want 0", len(draft.Rounds))
	}
}

func TestDraftService_Get_APIError(t *testing.T) {
	errorBody, _ := json.Marshal(map[string]any{
		"messageNumber": 11,
		"message":       "Invalid Request with value: abc",
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write(errorBody)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Draft.Get(context.Background(), 0)
	if err == nil {
		t.Fatal("Get() expected error for 400, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Get() error type = %T, want *APIError", err)
	}

	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("apiErr.StatusCode = %d, want %d", apiErr.StatusCode, http.StatusBadRequest)
	}
}

func TestDraftService_Prospects(t *testing.T) {
	fixture := loadFixture(t, "testdata/draft/prospects.json")

	var capturedPath string
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	resp, err := client.Draft.Prospects(context.Background(), 2024, WithTeamID(147), WithLimit(2))
	if err != nil {
		t.Fatalf("Prospects() error = %v", err)
	}

	if capturedPath != "/api/v1/draft/prospects/2024" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/draft/prospects/2024")
	}

	// Query params order may vary, check both are present
	if capturedQuery != "limit=2&teamId=147" && capturedQuery != "teamId=147&limit=2" {
		t.Errorf("query = %q, want teamId=147&limit=2", capturedQuery)
	}

	if resp.QueriedSize != 20 {
		t.Errorf("QueriedSize = %d, want 20", resp.QueriedSize)
	}

	if resp.ReturnedSize != 2 {
		t.Errorf("ReturnedSize = %d, want 2", resp.ReturnedSize)
	}

	if len(resp.Prospects) != 2 {
		t.Fatalf("len(Prospects) = %d, want 2", len(resp.Prospects))
	}

	first := resp.Prospects[0]
	if first.Person.FullName != "Dillon Lewis" {
		t.Errorf("first.Person.FullName = %q, want %q", first.Person.FullName, "Dillon Lewis")
	}
	if first.Team.ID != 147 {
		t.Errorf("first.Team.ID = %d, want 147", first.Team.ID)
	}
	// Prospects don't have displayPickNumber
	if first.DisplayPickNumber != nil {
		t.Errorf("first.DisplayPickNumber = %v, want nil (not present on prospects)", first.DisplayPickNumber)
	}
}

func TestDraftService_Latest(t *testing.T) {
	fixture := loadFixture(t, "testdata/draft/latest.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	latest, err := client.Draft.Latest(context.Background(), 2024)
	if err != nil {
		t.Fatalf("Latest() error = %v", err)
	}

	if capturedPath != "/api/v1/draft/2024/latest" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/draft/2024/latest")
	}

	if latest.Number != 615 {
		t.Errorf("Number = %d, want 615", latest.Number)
	}

	if latest.Pick == nil {
		t.Fatal("Pick is nil")
	}

	if latest.Pick.PickNumber != 615 {
		t.Errorf("Pick.PickNumber = %d, want 615", latest.Pick.PickNumber)
	}

	if latest.Pick.Person.FullName != "Mac Rose" {
		t.Errorf("Pick.Person.FullName = %q, want %q", latest.Pick.Person.FullName, "Mac Rose")
	}

	if latest.Pick.Team.ID != 140 {
		t.Errorf("Pick.Team.ID = %d, want 140", latest.Pick.Team.ID)
	}

	// Completed draft has empty nextUp
	if len(latest.NextUp) != 0 {
		t.Errorf("len(NextUp) = %d, want 0", len(latest.NextUp))
	}
}
