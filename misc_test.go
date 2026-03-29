package mlb

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMiscService_PlayerStatusCodes(t *testing.T) {
	fixture := loadFixture(t, "testdata/misc/playerStatusCodes.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	codes, err := client.Misc.PlayerStatusCodes(context.Background())
	if err != nil {
		t.Fatalf("PlayerStatusCodes() error = %v", err)
	}

	if capturedPath != "/api/v1/playerStatusCodes" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/playerStatusCodes")
	}

	if len(codes) != 3 {
		t.Fatalf("PlayerStatusCodes() returned %d items, want 3", len(codes))
	}

	if codes[0].Code != "A" {
		t.Errorf("codes[0].Code = %q, want %q", codes[0].Code, "A")
	}
	if codes[0].Description != "Active" {
		t.Errorf("codes[0].Description = %q, want %q", codes[0].Description, "Active")
	}
}

func TestMiscService_RuleSettings(t *testing.T) {
	fixture := loadFixture(t, "testdata/misc/ruleSettings.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	settings, err := client.Misc.RuleSettings(context.Background())
	if err != nil {
		t.Fatalf("RuleSettings() error = %v", err)
	}

	if capturedPath != "/api/v1/ruleSettings" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/ruleSettings")
	}

	if len(settings) != 2 {
		t.Fatalf("RuleSettings() returned %d items, want 2", len(settings))
	}

	first := settings[0]
	if first.SettingID != 1 {
		t.Errorf("first.SettingID = %d, want 1", first.SettingID)
	}
	if first.SettingName != "strikeZoneTopFactor" {
		t.Errorf("first.SettingName = %q, want %q", first.SettingName, "strikeZoneTopFactor")
	}
	if first.ValueType != "percentage" {
		t.Errorf("first.ValueType = %q, want %q", first.ValueType, "percentage")
	}
}

func TestMiscService_CoachingVideoTypes(t *testing.T) {
	fixture := loadFixture(t, "testdata/misc/coachingVideoTypes.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	types, err := client.Misc.CoachingVideoTypes(context.Background())
	if err != nil {
		t.Fatalf("CoachingVideoTypes() error = %v", err)
	}

	if capturedPath != "/api/v1/coachingVideoTypes" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/coachingVideoTypes")
	}

	if len(types) != 3 {
		t.Fatalf("CoachingVideoTypes() returned %d items, want 3", len(types))
	}

	if types[0] != "BROADCAST" {
		t.Errorf("types[0] = %q, want %q", types[0], "BROADCAST")
	}
	if types[1] != "ALTERNATE_BROADCAST" {
		t.Errorf("types[1] = %q, want %q", types[1], "ALTERNATE_BROADCAST")
	}
}

func TestMiscService_TrackingVersions(t *testing.T) {
	fixture := loadFixture(t, "testdata/misc/trackingVersions.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	versions, err := client.Misc.TrackingVersions(context.Background())
	if err != nil {
		t.Fatalf("TrackingVersions() error = %v", err)
	}

	if capturedPath != "/api/v1/trackingVersions" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/trackingVersions")
	}

	if len(versions) != 2 {
		t.Fatalf("TrackingVersions() returned %d items, want 2", len(versions))
	}

	// First version (Pitch F/x) has only pitchVendor
	first := versions[0]
	if first.ID != 100 {
		t.Errorf("first.ID = %d, want 100", first.ID)
	}
	if first.Description != "Pitch F/x" {
		t.Errorf("first.Description = %q, want %q", first.Description, "Pitch F/x")
	}
	if first.PitchVendor == nil {
		t.Fatal("first.PitchVendor is nil")
	}
	if first.PitchVendor.Description != "Sportvision" {
		t.Errorf("first.PitchVendor.Description = %q, want %q", first.PitchVendor.Description, "Sportvision")
	}
	if first.HitVendor != nil {
		t.Errorf("first.HitVendor = %v, want nil (Pitch F/x had no hit tracking)", first.HitVendor)
	}

	// Second version (Statcast 2015) has all three vendors
	second := versions[1]
	if second.PitchVendor == nil || second.HitVendor == nil || second.PlayerVendor == nil {
		t.Error("second version should have all three vendors")
	}
	if second.HitVendor != nil && second.HitVendor.Description != "Trackman" {
		t.Errorf("second.HitVendor.Description = %q, want %q", second.HitVendor.Description, "Trackman")
	}
}
