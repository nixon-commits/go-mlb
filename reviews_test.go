package mlb

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/pmurley/go-mlb/models"
)

func TestReviewService_Get(t *testing.T) {
	fixture := loadFixture(t, "testdata/reviews/get.json")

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
	resp, err := client.Reviews.Get(context.Background(), 1, 2024, models.GameTypeRegularSeason)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	// Verify URL path.
	if capturedPath != "/api/v1/review" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/review")
	}

	// Verify required query parameters are forwarded.
	if want := "gameType=R&season=2024&sportId=1"; capturedQuery != want {
		t.Errorf("query = %q, want %q", capturedQuery, want)
	}

	// Verify deserialization.
	if resp == nil {
		t.Fatal("Get() returned nil")
	}
	if len(resp.Splits) != 2 {
		t.Fatalf("len(Splits) = %d, want 2", len(resp.Splits))
	}

	// Verify first split (manager challenge, upheld).
	s := resp.Splits[0]
	if s.Season != "2024" {
		t.Errorf("Splits[0].Season = %q, want %q", s.Season, "2024")
	}
	if s.Date != "2024-06-04" {
		t.Errorf("Splits[0].Date = %q, want %q", s.Date, "2024-06-04")
	}
	if s.HomeTeam.ID != 112 {
		t.Errorf("Splits[0].HomeTeam.ID = %d, want 112", s.HomeTeam.ID)
	}
	if s.AwayTeam.ID != 145 {
		t.Errorf("Splits[0].AwayTeam.ID = %d, want 145", s.AwayTeam.ID)
	}
	if s.Pitcher.ID != 593576 {
		t.Errorf("Splits[0].Pitcher.ID = %d, want 593576", s.Pitcher.ID)
	}
	if s.Batter.ID != 667452 {
		t.Errorf("Splits[0].Batter.ID = %d, want 667452", s.Batter.ID)
	}
	if s.Game.GamePk != 746872 {
		t.Errorf("Splits[0].Game.GamePk = %d, want 746872", s.Game.GamePk)
	}
	if s.Game.GameNumber != 1 {
		t.Errorf("Splits[0].Game.GameNumber = %d, want 1", s.Game.GameNumber)
	}

	// Verify play details.
	play := s.Stat.Play
	if play.Details.Description == "" {
		t.Error("Splits[0].Stat.Play.Details.Description is empty")
	}
	if !play.Details.HasReview {
		t.Error("Splits[0].Stat.Play.Details.HasReview = false, want true")
	}
	if play.Count.Inning != 9 {
		t.Errorf("Splits[0].Stat.Play.Count.Inning = %d, want 9", play.Count.Inning)
	}
	if !play.Count.IsTopInning {
		t.Error("Splits[0].Stat.Play.Count.IsTopInning = false, want true")
	}
	if play.PitchNumber != 3 {
		t.Errorf("Splits[0].Stat.Play.PitchNumber = %d, want 3", play.PitchNumber)
	}
	if play.AtBatNumber != 71 {
		t.Errorf("Splits[0].Stat.Play.AtBatNumber = %d, want 71", play.AtBatNumber)
	}
	if play.PlayID == nil {
		t.Error("Splits[0].Stat.Play.PlayID is nil, want non-nil")
	}

	// Verify review details for manager challenge.
	rd := play.ReviewDetails
	if rd.IsOverturned {
		t.Error("Splits[0] ReviewDetails.IsOverturned = true, want false")
	}
	if rd.ReviewType != "MA" {
		t.Errorf("Splits[0] ReviewDetails.ReviewType = %q, want %q", rd.ReviewType, "MA")
	}
	if rd.ChallengeTeamID == nil || *rd.ChallengeTeamID != 145 {
		t.Errorf("Splits[0] ReviewDetails.ChallengeTeamID = %v, want 145", rd.ChallengeTeamID)
	}

	// Verify second split (umpire-initiated, overturned, no challengeTeamId).
	s2 := resp.Splits[1]
	rd2 := s2.Stat.Play.ReviewDetails
	if !rd2.IsOverturned {
		t.Error("Splits[1] ReviewDetails.IsOverturned = false, want true")
	}
	if rd2.ReviewType != "NH" {
		t.Errorf("Splits[1] ReviewDetails.ReviewType = %q, want %q", rd2.ReviewType, "NH")
	}
	if rd2.ChallengeTeamID != nil {
		t.Errorf("Splits[1] ReviewDetails.ChallengeTeamID = %v, want nil", rd2.ChallengeTeamID)
	}
	if s2.Stat.Play.PlayID != nil {
		t.Errorf("Splits[1] PlayID = %v, want nil", s2.Stat.Play.PlayID)
	}
}

func TestReviewService_Get_with_options(t *testing.T) {
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"copyright":"","exemptions":[],"splits":[]}`))
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	resp, err := client.Reviews.Get(context.Background(), 1, 2024, models.GameTypeRegularSeason,
		WithFields("splits,stat,play,reviewDetails"))
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	// Verify fields option is forwarded.
	if want := "fields=splits%2Cstat%2Cplay%2CreviewDetails&gameType=R&season=2024&sportId=1"; capturedQuery != want {
		t.Errorf("query = %q, want %q", capturedQuery, want)
	}

	if len(resp.Splits) != 0 {
		t.Errorf("len(Splits) = %d, want 0", len(resp.Splits))
	}
}

func TestReviewService_Get_api_error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"messageNumber":5,"message":"Required request parameter 'sportId' for method parameter type int is not present"}`))
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Reviews.Get(context.Background(), 1, 2024, models.GameTypeRegularSeason)
	if err == nil {
		t.Fatal("Get() error = nil, want error")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error type = %T, want *APIError", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusBadRequest)
	}
}
