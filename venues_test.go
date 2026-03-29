package mlb

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVenuesService_List(t *testing.T) {
	fixture := loadFixture(t, "testdata/venues/list.json")

	var capturedPath string
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	venues, err := client.Venues.List(context.Background(), WithSportID(1))
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	// Verify URL path.
	if capturedPath != "/api/v1/venues" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/venues")
	}

	// Verify query parameter.
	if want := "sportId=1"; capturedQuery != want {
		t.Errorf("query = %q, want %q", capturedQuery, want)
	}

	// Verify deserialization.
	if len(venues) != 2 {
		t.Fatalf("len(venues) = %d, want 2", len(venues))
	}
	if venues[0].ID != 1 {
		t.Errorf("venues[0].ID = %d, want 1", venues[0].ID)
	}
	if venues[0].Name != "Angel Stadium" {
		t.Errorf("venues[0].Name = %q, want %q", venues[0].Name, "Angel Stadium")
	}
	if venues[0].Active == nil || !*venues[0].Active {
		t.Errorf("venues[0].Active = %v, want true", venues[0].Active)
	}
	if venues[1].ID != 15 {
		t.Errorf("venues[1].ID = %d, want 15", venues[1].ID)
	}
}

func TestVenuesService_List_with_options(t *testing.T) {
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"copyright":"","venues":[]}`))
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Venues.List(context.Background(),
		WithSportID(1),
		WithSeason(2025),
		WithIncludeEvents(true),
	)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	for _, want := range []string{
		"sportId=1",
		"season=2025",
		"includeEvents=true",
	} {
		if !containsQueryParam(capturedQuery, want) {
			t.Errorf("query %q missing expected param %q", capturedQuery, want)
		}
	}
}

func TestVenuesService_Get(t *testing.T) {
	fixture := loadFixture(t, "testdata/venues/get.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	venue, err := client.Venues.Get(context.Background(), 15,
		WithHydrate("location,fieldInfo,timezone"))
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	// Verify URL path.
	if capturedPath != "/api/v1/venues/15" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/venues/15")
	}

	// Verify deserialization.
	if venue == nil {
		t.Fatal("Get() returned nil")
	}
	if venue.ID != 15 {
		t.Errorf("ID = %d, want 15", venue.ID)
	}
	if venue.Name != "Chase Field" {
		t.Errorf("Name = %q, want %q", venue.Name, "Chase Field")
	}

	// Verify location hydration.
	if venue.Location == nil {
		t.Fatal("Location is nil")
	}
	if venue.Location.City != "Phoenix" {
		t.Errorf("Location.City = %q, want %q", venue.Location.City, "Phoenix")
	}
	if venue.Location.Country != "USA" {
		t.Errorf("Location.Country = %q, want %q", venue.Location.Country, "USA")
	}
	if venue.Location.DefaultCoordinates == nil {
		t.Fatal("Location.DefaultCoordinates is nil")
	}
	if venue.Location.DefaultCoordinates.Latitude != 33.445302 {
		t.Errorf("Latitude = %f, want 33.445302", venue.Location.DefaultCoordinates.Latitude)
	}
	if venue.Location.Elevation == nil || *venue.Location.Elevation != 1086 {
		t.Errorf("Elevation = %v, want 1086", venue.Location.Elevation)
	}

	// Verify timezone hydration.
	if venue.TimeZone == nil {
		t.Fatal("TimeZone is nil")
	}
	if venue.TimeZone.ID != "America/Phoenix" {
		t.Errorf("TimeZone.ID = %q, want %q", venue.TimeZone.ID, "America/Phoenix")
	}
	if venue.TimeZone.Offset != -7 {
		t.Errorf("TimeZone.Offset = %d, want -7", venue.TimeZone.Offset)
	}

	// Verify fieldInfo hydration.
	if venue.FieldInfo == nil {
		t.Fatal("FieldInfo is nil")
	}
	if venue.FieldInfo.Capacity != 48359 {
		t.Errorf("FieldInfo.Capacity = %d, want 48359", venue.FieldInfo.Capacity)
	}
	if venue.FieldInfo.TurfType != "Artificial Turf" {
		t.Errorf("FieldInfo.TurfType = %q, want %q", venue.FieldInfo.TurfType, "Artificial Turf")
	}
	if venue.FieldInfo.RoofType != "Retractable" {
		t.Errorf("FieldInfo.RoofType = %q, want %q", venue.FieldInfo.RoofType, "Retractable")
	}
	if venue.FieldInfo.Center == nil || *venue.FieldInfo.Center != 407 {
		t.Errorf("FieldInfo.Center = %v, want 407", venue.FieldInfo.Center)
	}
}

func TestVenuesService_Get_not_found(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"copyright":"","venues":[]}`))
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	venue, err := client.Venues.Get(context.Background(), 99999)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if venue != nil {
		t.Errorf("Get() = %v, want nil", venue)
	}
}

func TestVenuesService_Get_api_error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"messageNumber":10,"message":"Object not found"}`))
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Venues.Get(context.Background(), 99999)
	if err == nil {
		t.Fatal("Get() error = nil, want error")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error type = %T, want *APIError", err)
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusNotFound)
	}
}
