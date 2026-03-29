package mlb

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMetaService_GameTypes(t *testing.T) {
	fixture := loadFixture(t, "testdata/meta/gameTypes.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	types, err := client.Meta.GameTypes(context.Background())
	if err != nil {
		t.Fatalf("GameTypes() error = %v", err)
	}

	if capturedPath != "/api/v1/gameTypes" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/gameTypes")
	}

	if len(types) != 6 {
		t.Fatalf("GameTypes() returned %d items, want 6", len(types))
	}

	// Verify first item
	if types[0].ID != "S" {
		t.Errorf("types[0].ID = %q, want %q", types[0].ID, "S")
	}
	if types[0].Description != "Spring Training" {
		t.Errorf("types[0].Description = %q, want %q", types[0].Description, "Spring Training")
	}

	// Verify Regular Season is present
	if types[1].ID != "R" {
		t.Errorf("types[1].ID = %q, want %q", types[1].ID, "R")
	}
}

func TestMetaService_Positions(t *testing.T) {
	fixture := loadFixture(t, "testdata/meta/positions.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	positions, err := client.Meta.Positions(context.Background())
	if err != nil {
		t.Fatalf("Positions() error = %v", err)
	}

	if capturedPath != "/api/v1/positions" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/positions")
	}

	if len(positions) != 3 {
		t.Fatalf("Positions() returned %d items, want 3", len(positions))
	}

	pitcher := positions[0]
	if pitcher.Abbrev != "P" {
		t.Errorf("pitcher.Abbrev = %q, want %q", pitcher.Abbrev, "P")
	}
	if pitcher.FullName != "Pitcher" {
		t.Errorf("pitcher.FullName = %q, want %q", pitcher.FullName, "Pitcher")
	}
	if !pitcher.Pitcher {
		t.Error("pitcher.Pitcher = false, want true")
	}
	if !pitcher.GamePosition {
		t.Error("pitcher.GamePosition = false, want true")
	}
	if pitcher.Fielder {
		t.Error("pitcher.Fielder = true, want false")
	}

	catcher := positions[1]
	if catcher.Abbrev != "C" {
		t.Errorf("catcher.Abbrev = %q, want %q", catcher.Abbrev, "C")
	}
	if !catcher.Fielder {
		t.Error("catcher.Fielder = false, want true")
	}
}

// TestMetaService_PitchTypes tests a CodeDescription-returning method.
func TestMetaService_PitchTypes(t *testing.T) {
	fixture := loadFixture(t, "testdata/meta/pitchTypes.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	types, err := client.Meta.PitchTypes(context.Background())
	if err != nil {
		t.Fatalf("PitchTypes() error = %v", err)
	}

	if capturedPath != "/api/v1/pitchTypes" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/pitchTypes")
	}

	if len(types) != 3 {
		t.Fatalf("PitchTypes() returned %d items, want 3", len(types))
	}

	if types[0].Code != "FA" {
		t.Errorf("types[0].Code = %q, want %q", types[0].Code, "FA")
	}
	if types[0].Description != "Fastball" {
		t.Errorf("types[0].Description = %q, want %q", types[0].Description, "Fastball")
	}
}

// TestMetaService_ScheduleEventTypes tests a CodeName-returning method.
func TestMetaService_ScheduleEventTypes(t *testing.T) {
	fixture := loadFixture(t, "testdata/meta/scheduleEventTypes.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	types, err := client.Meta.ScheduleEventTypes(context.Background())
	if err != nil {
		t.Fatalf("ScheduleEventTypes() error = %v", err)
	}

	if capturedPath != "/api/v1/scheduleEventTypes" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/scheduleEventTypes")
	}

	if len(types) != 3 {
		t.Fatalf("ScheduleEventTypes() returned %d items, want 3", len(types))
	}

	if types[0].Code != "A" {
		t.Errorf("types[0].Code = %q, want %q", types[0].Code, "A")
	}
	if types[0].Name != "All-Star Weekend Event" {
		t.Errorf("types[0].Name = %q, want %q", types[0].Name, "All-Star Weekend Event")
	}
}

func TestMetaService_EmptyArray(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("[]"))
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	types, err := client.Meta.GameTypes(context.Background())
	if err != nil {
		t.Fatalf("GameTypes() error = %v", err)
	}

	if len(types) != 0 {
		t.Errorf("GameTypes() returned %d items, want 0", len(types))
	}
}
