package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHomeRunDerbyService_Get(t *testing.T) {
	fixture := loadFixture(t, "testdata/home_run_derby/bracket.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	derby, err := client.HomeRunDerby.Get(context.Background(), 773161)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if capturedPath != "/api/v1/homeRunDerby/773161" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/homeRunDerby/773161")
	}

	if derby == nil {
		t.Fatal("Get() returned nil")
	}

	// Verify info
	if derby.Info.ID != 773161 {
		t.Errorf("info.ID = %d, want 773161", derby.Info.ID)
	}
	if derby.Info.Name != "2024 MLB All-Star Workout Day: Home Run Derby" {
		t.Errorf("info.Name = %q", derby.Info.Name)
	}
	if derby.Info.Venue.ID != 5325 {
		t.Errorf("info.Venue.ID = %d, want 5325", derby.Info.Venue.ID)
	}
	if derby.Info.EventType.Code != "A" {
		t.Errorf("info.EventType.Code = %q, want %q", derby.Info.EventType.Code, "A")
	}

	// Verify status
	if derby.Status.State != "Final" {
		t.Errorf("status.State = %q, want %q", derby.Status.State, "Final")
	}
	if derby.Status.CurrentRound != 3 {
		t.Errorf("status.CurrentRound = %d, want 3", derby.Status.CurrentRound)
	}

	// Verify rounds
	if len(derby.Rounds) == 0 {
		t.Fatal("rounds is empty")
	}
	r1 := derby.Rounds[0]
	if r1.Round != 1 {
		t.Errorf("rounds[0].Round = %d, want 1", r1.Round)
	}
	if len(r1.Matchups) == 0 {
		t.Fatal("rounds[0].Matchups is empty (bracket view should have matchups)")
	}

	// Verify matchup structure
	m := r1.Matchups[0]
	if m.TopSeed.Player.ID == 0 {
		t.Error("topSeed.Player.ID is zero")
	}
	if m.TopSeed.Player.FullName == "" {
		t.Error("topSeed.Player.FullName is empty")
	}
	if m.BottomSeed.Player.ID == 0 {
		t.Error("bottomSeed.Player.ID is zero")
	}

	// Verify players
	if len(derby.Players) == 0 {
		t.Fatal("players is empty")
	}
	p := derby.Players[0]
	if p.ID == 0 {
		t.Error("players[0].ID is zero")
	}
	if p.FullName == "" {
		t.Error("players[0].FullName is empty")
	}
}

func TestHomeRunDerbyService_Bracket(t *testing.T) {
	fixture := loadFixture(t, "testdata/home_run_derby/bracket.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	derby, err := client.HomeRunDerby.Bracket(context.Background(), 773161)
	if err != nil {
		t.Fatalf("Bracket() error = %v", err)
	}

	if capturedPath != "/api/v1/homeRunDerby/773161/bracket" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/homeRunDerby/773161/bracket")
	}

	if derby == nil {
		t.Fatal("Bracket() returned nil")
	}

	// Bracket view should have matchups, not batters
	for i, r := range derby.Rounds {
		if len(r.Matchups) == 0 {
			t.Errorf("rounds[%d].Matchups is empty in bracket view", i)
		}
	}
}

func TestHomeRunDerbyService_Pool(t *testing.T) {
	fixture := loadFixture(t, "testdata/home_run_derby/pool.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	derby, err := client.HomeRunDerby.Pool(context.Background(), 773161)
	if err != nil {
		t.Fatalf("Pool() error = %v", err)
	}

	if capturedPath != "/api/v1/homeRunDerby/773161/pool" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/homeRunDerby/773161/pool")
	}

	if derby == nil {
		t.Fatal("Pool() returned nil")
	}

	// Pool view should have batters, not matchups
	for i, r := range derby.Rounds {
		if len(r.Batters) == 0 {
			t.Errorf("rounds[%d].Batters is empty in pool view", i)
		}
		if len(r.Matchups) != 0 {
			t.Errorf("rounds[%d].Matchups should be empty in pool view, got %d", i, len(r.Matchups))
		}
	}
}

func TestHomeRunDerbyService_Mixed(t *testing.T) {
	fixture := loadFixture(t, "testdata/home_run_derby/bracket.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.HomeRunDerby.Mixed(context.Background(), 773161)
	if err != nil {
		t.Fatalf("Mixed() error = %v", err)
	}

	if capturedPath != "/api/v1/homeRunDerby/773161/mixed" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/homeRunDerby/773161/mixed")
	}
}

func TestHomeRunDerbyService_HitDeserialization(t *testing.T) {
	fixture := loadFixture(t, "testdata/home_run_derby/bracket.json")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	derby, err := client.HomeRunDerby.Get(context.Background(), 773161)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	// Find a round with matchups that have hits
	for _, r := range derby.Rounds {
		for _, m := range r.Matchups {
			if len(m.TopSeed.Hits) > 0 {
				hit := m.TopSeed.Hits[0]

				// Verify hit data fields
				if hit.HitData.LaunchSpeed == 0 {
					t.Error("hit.HitData.LaunchSpeed is zero")
				}
				if hit.HitData.TotalDistance == 0 {
					t.Error("hit.HitData.TotalDistance is zero")
				}
				if hit.PlayID == "" {
					t.Error("hit.PlayID is empty")
				}
				if hit.TimeRemaining == "" {
					t.Error("hit.TimeRemaining is empty")
				}

				// Verify coordinates
				if hit.HitData.Coordinates.LandingPosX == 0 && hit.HitData.Coordinates.LandingPosY == 0 {
					t.Error("hit coordinates are all zero")
				}

				// Verify trajectory data
				if hit.HitData.TrajectoryData == nil {
					t.Error("hit.HitData.TrajectoryData is nil")
				} else {
					if len(hit.HitData.TrajectoryData.TrajectoryPolynomialX) != 9 {
						t.Errorf("trajectoryPolynomialX length = %d, want 9",
							len(hit.HitData.TrajectoryData.TrajectoryPolynomialX))
					}
				}

				return // Found and verified a hit, done
			}
		}
	}
	t.Fatal("no hits found in any matchup to verify")
}

func TestHomeRunDerbyService_TopDerbyHitData(t *testing.T) {
	fixture := loadFixture(t, "testdata/home_run_derby/bracket.json")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	derby, err := client.HomeRunDerby.Get(context.Background(), 773161)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	for _, r := range derby.Rounds {
		for _, m := range r.Matchups {
			if m.TopSeed.TopDerbyHitData != nil {
				if m.TopSeed.TopDerbyHitData.LaunchSpeed == 0 {
					t.Error("topDerbyHitData.LaunchSpeed is zero")
				}
				if m.TopSeed.TopDerbyHitData.TotalDistance == 0 {
					t.Error("topDerbyHitData.TotalDistance is zero")
				}
				return
			}
		}
	}
	t.Fatal("no topDerbyHitData found")
}

func TestHomeRunDerbyService_StatusFields(t *testing.T) {
	fixture := loadFixture(t, "testdata/home_run_derby/bracket.json")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	derby, err := client.HomeRunDerby.Get(context.Background(), 773161)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	// 2024 data should have the newer status fields
	s := derby.Status
	if s.BonusDistanceNeededPerRound == nil {
		t.Error("status.BonusDistanceNeededPerRound is nil for 2024 data")
	}
	if s.PitchesInRound == nil {
		t.Error("status.PitchesInRound is nil for 2024 data")
	}
	if s.BonusTypeOuts == nil {
		t.Error("status.BonusTypeOuts is nil for 2024 data")
	}
}

func TestHomeRunDerbyService_RoundMetadata(t *testing.T) {
	fixture := loadFixture(t, "testdata/home_run_derby/bracket.json")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	derby, err := client.HomeRunDerby.Get(context.Background(), 773161)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	// 2024 rounds should have metadata fields
	r := derby.Rounds[0]
	if r.NumBatters == nil {
		t.Error("round.NumBatters is nil for 2024 data")
	} else if *r.NumBatters != 8 {
		t.Errorf("round.NumBatters = %d, want 8", *r.NumBatters)
	}
	if r.Type == nil {
		t.Error("round.Type is nil for 2024 data")
	}
	if r.RoundTime == nil {
		t.Error("round.RoundTime is nil for 2024 data")
	}
}

func TestHomeRunDerbyService_PlayerStats(t *testing.T) {
	fixture := loadFixture(t, "testdata/home_run_derby/bracket.json")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	derby, err := client.HomeRunDerby.Get(context.Background(), 773161)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if len(derby.Players) == 0 {
		t.Fatal("no players")
	}

	p := derby.Players[0]
	if len(p.Stats) == 0 {
		t.Fatal("player has no stats")
	}

	// Should have metricAverages and season stat types
	foundMetric := false
	foundSeason := false
	for _, s := range p.Stats {
		if s.Type.DisplayName == "metricAverages" {
			foundMetric = true
		}
		if s.Type.DisplayName == "season" {
			foundSeason = true
		}
	}
	if !foundMetric {
		t.Error("metricAverages stat type not found")
	}
	if !foundSeason {
		t.Error("season stat type not found")
	}
}

func TestHomeRunDerbyService_QueryParams(t *testing.T) {
	fixture := loadFixture(t, "testdata/home_run_derby/bracket.json")

	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.HomeRunDerby.Get(context.Background(), 773161,
		WithFields("info", "info,id,name", "status", "status,state"),
	)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if !containsParam(capturedQuery, "fields=info%2Cinfo%2Cid%2Cname%2Cstatus%2Cstatus%2Cstate") {
		t.Errorf("query = %q, expected fields parameter", capturedQuery)
	}
}

func TestHomeRunDerbyService_APIError(t *testing.T) {
	errBody, _ := json.Marshal(map[string]any{
		"messageNumber": 2,
		"message":       "Game data couldn't be found",
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write(errBody)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	derby, err := client.HomeRunDerby.Get(context.Background(), 99999)

	if err == nil {
		t.Fatal("Get() expected error for 404, got nil")
	}

	if derby != nil {
		t.Errorf("Get() expected nil on error, got %+v", derby)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Get() error type = %T, want *APIError", err)
	}
	if apiErr.StatusCode != 404 {
		t.Errorf("apiErr.StatusCode = %d, want 404", apiErr.StatusCode)
	}
}
